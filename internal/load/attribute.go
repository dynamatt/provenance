package load

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/compare"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/refs"
)

// Attribute splits the references to an ID two entities share between
// the one with identity ident and the other (DES-0008): each reference
// meant, on the side of the merge that wrote it, that side's entity. The
// merge is the commit on HEAD's first-parent history that made the ID
// shared, or the working tree when no commit has. A line's side is the
// merge's parent its writer (blame through the merge) is reachable from;
// a line already at the merge base means what the ID meant there, and is
// neither's when the ID named no entity then. A reference written in the
// merge, after it, or not yet committed is ambiguous, as is one whose
// side had both entities. An entity's own id: is its own.
func (r *Result) Attribute(id, ident string, found []refs.Ref) (mine, ambiguous []refs.Ref, err error) {
	var own string
	for _, e := range append(slices.Clone(r.Parsed), r.Duplicates...) {
		if e.Identity() == ident {
			own = e.Path
		}
	}
	repo, err := history.Open(r.Repo.Root)
	if errors.Is(err, history.ErrNotRepository) || errors.Is(err, history.ErrNoCommits) {
		for _, f := range found {
			switch {
			case f.Kind == refs.ID && f.Path == own:
				mine = append(mine, f)
			case f.Kind != refs.ID:
				ambiguous = append(ambiguous, f)
			}
		}
		return mine, ambiguous, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer repo.Close()
	head := repo.HEAD()
	a := &attribution{repo: repo, id: id, ident: ident, skip: r.Repo.Component.Ignore, holders: map[string]map[string][]string{}}
	if err := a.findMerge(head); err != nil {
		return nil, nil, err
	}
	for _, f := range found {
		if f.Kind == refs.ID {
			if f.Path == own {
				mine = append(mine, f)
			}
			continue
		}
		meant, err := a.meant(r.Repo.Files(), head, f)
		if err != nil {
			return nil, nil, err
		}
		switch meant {
		case ident:
			mine = append(mine, f)
		case "":
			ambiguous = append(ambiguous, f)
		}
	}
	return mine, ambiguous, nil
}

type attribution struct {
	repo      *history.Repo
	id, ident string
	skip      []string
	// merge is the commit that made the ID shared, "" for the working
	// tree; parents are its parents (HEAD for the working tree), base
	// their merge base when there are two.
	merge   string
	parents []string
	base    string
	holders map[string]map[string][]string
	blames  map[string][]string
}

// findMerge walks back from HEAD while both entities hold the ID.
func (a *attribution) findMerge(head string) error {
	chain, err := a.repo.FirstParents(1 << 20)
	if err != nil {
		return err
	}
	a.parents = []string{head}
	for _, c := range chain {
		hs, err := a.holdersAt(c)
		if err != nil {
			return err
		}
		if len(hs[a.id]) < 2 {
			break
		}
		a.merge = c
		if a.parents, err = a.repo.Parents(c); err != nil {
			return err
		}
	}
	if len(a.parents) == 2 {
		base, err := a.repo.MergeBase(a.parents[0], a.parents[1])
		if err != nil {
			return err
		}
		a.base = base
	}
	return nil
}

// holdersAt are the identities of the entities each ID names at commit.
func (a *attribution) holdersAt(commit string) (map[string][]string, error) {
	if hs, ok := a.holders[commit]; ok {
		return hs, nil
	}
	t, err := a.repo.Tree(commit)
	if errors.Is(err, history.ErrNotInCommit) {
		a.holders[commit] = map[string][]string{}
		return a.holders[commit], nil
	}
	if err != nil {
		return nil, err
	}
	hs := holders(t, a.skip)
	a.holders[commit] = hs
	return hs, nil
}

// none is what a reference meant when the ID named no entity: neither's.
const none = "-"

// meaning is the identity the ID named at commit: none when it named no
// entity, "" when it named more than one.
func (a *attribution) meaning(commit string) (string, error) {
	hs, err := a.holdersAt(commit)
	if err != nil {
		return "", err
	}
	switch len(hs[a.id]) {
	case 0:
		return none, nil
	case 1:
		return hs[a.id][0], nil
	}
	return "", nil
}

// meant is the identity the reference f meant, "" when that is
// ambiguous, none when it meant no entity.
func (a *attribution) meant(work fs.FS, head string, f refs.Ref) (string, error) {
	t, err := a.repo.Tree(head)
	if err != nil && !errors.Is(err, history.ErrNotInCommit) {
		return "", err
	}
	var committed []byte
	if t != nil {
		committed, _ = fs.ReadFile(t, f.Path)
	}
	now, err := fs.ReadFile(work, f.Path)
	if err != nil {
		return "", err
	}
	line, ok := headLine(committed, now, f.Line)
	if !ok {
		return "", nil // not yet committed
	}
	if a.merge == "" {
		return a.meaning(head)
	}
	if a.blames == nil {
		a.blames = map[string][]string{}
	}
	blame, ok := a.blames[f.Path]
	if !ok {
		if blame, err = a.repo.Blame(head, f.Path); err != nil {
			return "", err
		}
		a.blames[f.Path] = blame
	}
	if line > len(blame) {
		return "", nil
	}
	writer := blame[line-1]
	if later, err := a.repo.IsAncestor(a.merge, writer); err != nil || later {
		return "", err // written in the merge or after it
	}
	var sides []string
	for _, p := range a.parents {
		if ok, err := a.repo.IsAncestor(writer, p); err != nil {
			return "", err
		} else if ok {
			sides = append(sides, p)
		}
	}
	switch {
	case len(sides) == 1:
		return a.meaning(sides[0])
	case len(sides) > 1 && a.base != "":
		return a.meaning(a.base)
	}
	return "", nil
}

// headLine is the line of committed that line of now is, unchanged; ok is
// false for a line changed or added since.
func headLine(committed, now []byte, line int) (int, bool) {
	if committed == nil {
		return 0, false
	}
	split := func(b []byte) []string { return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") }
	for _, e := range compare.Script(split(committed), split(now)) {
		if e.Kept() && e.B == line-1 {
			return e.A + 1, true
		}
	}
	return 0, false
}

// holders are the identities of the Markdown entities each ID names in
// fsys, walking as the Markdown source does.
func holders(fsys fs.FS, skip []string) map[string][]string {
	out := map[string][]string{}
	skipped := map[string]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	for _, d := range entity.ConfigDirs {
		skipped[d] = true
	}
	_ = fs.WalkDir(fsys, ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel != "." && (d.Name() == ".git" || skipped[rel] || checkout(fsys, rel)) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(path.Ext(rel), ".md") {
			return nil
		}
		b, err := fs.ReadFile(fsys, rel)
		if err != nil {
			return nil
		}
		if e, _ := entity.Parse(rel, b); e != nil {
			out[e.ID] = append(out[e.ID], e.Identity())
		}
		return nil
	})
	return out
}
