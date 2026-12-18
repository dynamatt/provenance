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
