package history

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// CommitFacts are what one commit says of itself (DES-0061). Its author,
// committer and dates are claims: whoever made it wrote them.
type CommitFacts struct {
	Hash string
	// Date is the author date, YYYY-MM-DD in the author's time zone, as a
	// Change's is.
	Date                      string
	Author, AuthorEmail       string
	Committer, CommitterEmail string
	Subject, Message          string
	Parents                   int
	// Signature is the commit's signature as written, "" when it has none,
	// and Signed the bytes it is over.
	Signature string
	Signed    []byte
}

// Ancestry is a commit's whole history, by every parent.
type Ancestry struct {
	h *Repo
	// order holds the commits, the head first and each before those only
	// it leads to.
	order   []plumbing.Hash
	parents map[plumbing.Hash][]plumbing.Hash
}

// Ancestry reads the history of rev, or of HEAD when rev is "", by every
// parent. It needs every commit: a shallow clone that cut some off is a
// *ShallowError.
func (h *Repo) Ancestry(rev string) (*Ancestry, error) {
	head := h.head.Hash
	if rev != "" {
		full, err := h.Resolve(rev)
		if err != nil {
			return nil, err
		}
		head = plumbing.NewHash(full)
	}
	shallow, err := h.st.Shallow()
	if err != nil {
		return nil, err
	}
	a := &Ancestry{h: h, parents: map[plumbing.Hash][]plumbing.Hash{}}
	queue := []plumbing.Hash{head}
	seen := map[plumbing.Hash]bool{head: true}
	for len(queue) > 0 {
		hash := queue[0]
		queue = queue[1:]
		c, err := h.r.CommitObject(hash)
		if err != nil {
			return nil, fmt.Errorf("reading commit %s: %w", Short(hash.String()), err)
		}
		if len(c.ParentHashes) > 0 && slices.Contains(shallow, hash) {
			return nil, &ShallowError{Commit: hash.String()}
		}
		a.order = append(a.order, hash)
		a.parents[hash] = c.ParentHashes
		for _, p := range c.ParentHashes {
			if !seen[p] {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}
	return a, nil
}

// Has reports whether commit, a full hash, is in the history. That git
// holds the commit isn't enough.
func (a *Ancestry) Has(commit string) bool {
	_, ok := a.parents[plumbing.NewHash(commit)]
	return ok && len(commit) == len(plumbing.ZeroHash.String())
}

// Reach are the commits in the history that commits lead to, themselves
// included, by any parent.
func (a *Ancestry) Reach(commits ...string) map[string]bool {
	out := map[string]bool{}
	var queue []plumbing.Hash
	for _, c := range commits {
		if a.Has(c) {
			queue = append(queue, plumbing.NewHash(c))
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if out[c.String()] {
			continue
		}
		out[c.String()] = true
		queue = append(queue, a.parents[c]...)
	}
	return out
}

// After are the commits of the history that starts don't reach, each a
// full hash that must be in it. What is reached is by ancestry, never by
// date.
func (a *Ancestry) After(starts []string) ([]*CommitFacts, error) {
	for _, s := range starts {
		if !a.Has(s) {
			return nil, fmt.Errorf("commit %s, which .component names in signed_history_after, is not in the history of %s: the history was rewritten, or the commit is of another branch", Short(s), Short(a.order[0].String()))
		}
	}
	reached := a.Reach(starts...)
	var out []*CommitFacts
	for _, hash := range a.order {
		if reached[hash.String()] {
			continue
		}
		f, err := a.h.facts(hash)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// facts reads a commit from its object's own bytes, which a signature is
// over, checked against its hash.
func (h *Repo) facts(hash plumbing.Hash) (*CommitFacts, error) {
	c, err := h.r.CommitObject(hash)
	if err != nil {
		return nil, err
	}
	obj, err := h.r.Storer.EncodedObject(plumbing.CommitObject, hash)
	if err != nil {
		return nil, err
	}
	rd, err := obj.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	raw, err := io.ReadAll(rd)
	if err != nil {
		return nil, err
	}
	if plumbing.ComputeHash(plumbing.CommitObject, raw) != hash {
		return nil, fmt.Errorf("commit %s is damaged: its content is not its hash's", Short(hash.String()))
	}
	f := commitFacts(c)
	f.Signature, f.Signed = SplitSignature(raw)
	return f, nil
}

func commitFacts(c *object.Commit) *CommitFacts {
	f := &CommitFacts{Hash: c.Hash.String(), Date: c.Author.When.Format("2006-01-02"), Author: c.Author.Name, AuthorEmail: c.Author.Email,
		Committer: c.Committer.Name, CommitterEmail: c.Committer.Email, Message: strings.TrimSpace(c.Message), Parents: c.NumParents()}
	f.Subject, _, _ = strings.Cut(f.Message, "\n")
	return f
}

// SplitSignature parts a commit object into its signature and the bytes
// that is over: the object without the header. A commit with two is left
// unsigned, since git and others may read a different one.
func SplitSignature(raw []byte) (sig string, signed []byte) {
	header, _, _ := bytes.Cut(raw, []byte("\n\n"))
	rest := raw[len(header):]
	var kept, found []byte
	n, in := 0, ""
	for line := range bytes.SplitAfterSeq(header, []byte("\n")) {
		if len(line) > 0 && line[0] != ' ' {
			name, _, _ := bytes.Cut(line, []byte(" "))
			in = string(name)
			if in == "gpgsig" {
				n++
				line = line[len("gpgsig"):]
			}
		}
		switch in {
		case "gpgsig":
			found = append(found, bytes.TrimSuffix(line[1:], []byte("\n"))...)
			found = append(found, '\n')
		case "gpgsig-sha256":
		default:
			kept = append(kept, line...)
		}
	}
	if n != 1 {
		return "", nil
	}
	// The header's last line has no newline of its own here.
	return string(found), append(bytes.TrimSuffix(kept, []byte("\n")), rest...)
}
