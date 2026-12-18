package history

import (
	"errors"
	"path"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Blame is, for each line of the file p (relative to the component root)
// at commit, the commit that wrote it, following merges into the side
// that made each change (DES-0008).
func (h *Repo) Blame(commit, p string) ([]string, error) {
	c, err := h.r.CommitObject(plumbing.NewHash(commit))
	if err != nil {
		return nil, err
	}
	if h.prefix != "" {
		p = path.Join(h.prefix, p)
	}
	res, err := git.Blame(c, p)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(res.Lines))
	for i, l := range res.Lines {
		out[i] = l.Hash.String()
	}
	return out, nil
}

// IsAncestor reports whether a is b or one of its ancestors.
func (h *Repo) IsAncestor(a, b string) (bool, error) {
	if a == b {
		return true, nil
	}
	ca, err := h.r.CommitObject(plumbing.NewHash(a))
	if err != nil {
		return false, err
	}
	cb, err := h.r.CommitObject(plumbing.NewHash(b))
	if err != nil {
		return false, err
	}
	return ca.IsAncestor(cb)
}

// Parents are commit's parents, first first.
func (h *Repo) Parents(commit string) ([]string, error) {
	c, err := h.r.CommitObject(plumbing.NewHash(commit))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range c.ParentHashes {
		out = append(out, p.String())
	}
	return out, nil
}

// FirstParents is the first-parent history from HEAD, newest first, at
// most n commits.
func (h *Repo) FirstParents(n int) ([]string, error) {
	var out []string
	for c := h.head; c != nil && len(out) < n; {
		out = append(out, c.Hash.String())
		if c.NumParents() == 0 {
			break
		}
		p, err := c.Parent(0)
		if errors.Is(err, plumbing.ErrObjectNotFound) {
			return out, nil // a shallow clone's edge
		}
		if err != nil {
			return nil, err
		}
		c = p
	}
	return out, nil
}

// Missing reports whether err is a commit or object git doesn't have,
// such as a parent beyond a shallow clone's edge.
func Missing(err error) bool { return errors.Is(err, plumbing.ErrObjectNotFound) }
