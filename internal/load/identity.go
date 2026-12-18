package load

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/problem"
)

// duplicateIdentities reports every entity whose identity another entity
// shares (DES-0059), naming the others: a file copied into another
// folder with its name, or, once in five million, two new files' names
// alike. History and stamps would follow both as one entity. It doesn't
// stop an export, which renders each.
func duplicateIdentities(parsed []*entity.Entity) []problem.Problem {
	by := map[string][]*entity.Entity{}
	for _, e := range parsed {
		by[e.Identity()] = append(by[e.Identity()], e)
	}
	var out []problem.Problem
	for _, e := range parsed {
		same := by[e.Identity()]
		if len(same) < 2 {
			continue
		}
		var others []string
		for _, o := range same {
			if o != e {
				others = append(others, o.Path+" ("+o.ID+")")
			}
		}
		out = append(out, problem.Problem{Check: "content/duplicate-identity", Path: e.Path, Line: e.IDLine(), Entity: e.ID,
			Msg: fmt.Sprintf("identity %s is also that of %s: rename the copy, or delete its name and run fmt, which names a new file by its contents", e.Identity(), strings.Join(others, ", "))})
	}
	slices.SortStableFunc(out, func(a, b problem.Problem) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// IdentityChanged reports, as content/identity-changed warnings, each
// entity whose file was renamed since HEAD by hand (DES-0059): its ID was
// in a committed file whose identity the working tree no longer has, and
// is now in a file of another identity, so its history would start again.
// A file renamed to its own identity's digits, as fmt does, keeps it.
// None outside a git repository, or when nothing differs from HEAD.
func (r *Result) IdentityChanged() ([]problem.Problem, error) {
	h, err := r.History()
	if err != nil || h == nil || !h.Dirty.Any() {
		return nil, err
	}
	dirty := map[string]bool{}
	for _, p := range h.Dirty.Paths {
		dirty[p] = true
	}
	now := map[string]bool{}
	for _, e := range r.Parsed {
		now[e.Identity()] = true
	}
	repo, err := history.Open(r.Repo.Root)
	if err != nil {
		return nil, err
	}
	defer repo.Close()
	head, err := repo.Tree(h.SHA)
	if errors.Is(err, history.ErrNotInCommit) {
		return nil, nil // nothing committed, so nothing renamed
	}
	if err != nil {
		return nil, err
	}
	committed, err := markdown{}.Load(head, r.Repo.Component.Ignore)
	if err != nil {
		return nil, err
	}
	was := map[string]*entity.Entity{}
	before := map[string]bool{}
	for _, e := range committed.Entities {
		was[e.ID] = e
		before[e.Identity()] = true
	}
	var out []problem.Problem
	for _, e := range r.Parsed {
		c := was[e.ID]
		if !dirty[e.Path] || before[e.Identity()] || c == nil || now[c.Identity()] {
			continue
		}
		out = append(out, problem.Problem{Check: "content/identity-changed", Path: e.Path, Line: e.IDLine(), Entity: e.ID, Warning: true,
			Msg: fmt.Sprintf("%s was in %s, identity %s; renamed, its file gives it identity %s, so its history starts again: keep the file's name, or let fmt rename it to %s.md, which keeps its identity", e.ID, c.Path, c.Identity(), e.Identity(), c.Identity())})
	}
	return out, nil
}

// MergedDuplicates explains, when HEAD is a merge and the working tree
// holds what it committed, each content/duplicate-id problem whose ID
// the merge joined from its two sides (DES-0008): each side's file and
// identity, and the command that renames the merged branch's entity,
// the second parent's. It changes the problems' messages in place, and
// none when git doesn't have the parents, beyond a shallow clone's edge.
func (r *Result) MergedDuplicates() error {
	h, err := r.History()
	if err != nil || h == nil || h.Dirty.Any() {
		return err
	}
	repo, err := history.Open(r.Repo.Root)
	if err != nil {
		return err
	}
	defer repo.Close()
	parents, err := repo.Parents(h.SHA)
	if err != nil || len(parents) != 2 {
		return err
	}
	var sides [2]map[string][]string
	for i, p := range parents {
		t, err := repo.Tree(p)
		if errors.Is(err, history.ErrNotInCommit) || history.Missing(err) {
			return nil // nothing to explain, or a shallow clone's edge
		}
		if err != nil {
			return err
		}
		sides[i] = holders(t, r.Repo.Component.Ignore)
	}
	for i, p := range r.Problems {
		if p.Check != "content/duplicate-id" {
			continue
		}
		first, second := sides[0][p.Entity], sides[1][p.Entity]
		if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
			continue
		}
		var paths [2]string
		for _, e := range append(slices.Clone(r.Parsed), r.Duplicates...) {
			switch e.Identity() {
			case first[0]:
				paths[0] = e.Path
			case second[0]:
				paths[1] = e.Path
			}
		}
		if paths[0] == "" || paths[1] == "" {
			continue
		}
		r.Problems[i].Msg = fmt.Sprintf("duplicate entity ID %s, merged from both sides: %s (identity %s) from %s, %s (identity %s) from the merged branch %s; rename the branch's: provenance rename %s --next",
			p.Entity, paths[0], first[0], short(parents[0]), paths[1], second[0], short(parents[1]), second[0])
	}
	return nil
}

func short(sha string) string { return sha[:min(len(sha), 7)] }
