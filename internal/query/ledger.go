package query

import (
	"errors"
	"fmt"

	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query/datalog"
	"github.com/dynamatt/provenance/internal/schema"
)

// Sources are what a graph reads besides the entities' files. Those that
// read git are called the first time a condition or formula names what
// they give, so a project that never does never reads its history.
type Sources struct {
	History History
	// Signatures are each entity's counting signatures of its content, by
	// ID (DES-0040), and Removed the entities signed that are gone.
	Signatures map[string][]Signature
	Removed    []RemovedEntity
	// InHistory tells which commits are HEAD or an ancestor of it, by any
	// parent.
	InHistory func() (func(commit string) bool, error)
	// Commits are what from: commits selects (DES-0061).
	Commits func() ([]Commit, error)
}

// Signature is a row of an entity's signatures.
type Signature struct {
	// Entry is the ledger entry's hash, and Path its file.
	Entry, Path string
	// Signer is the ID of the signer's entity, and Name its title as
	// signed.
	Signer, Name string
	Date, Time   string
	Meaning      string
	Role         string
	Commit       string
}

// RemovedEntity is an entity that was signed and is gone, as the newest
// entry covering it, at Path, names it. Signatures approve its removal.
type RemovedEntity struct {
	Identity, ID, Type, Path string
	Signatures               []Signature
}

// Commit is a commit a rule reads. Signer is the ID of the signer whose
// key signed it, "" when none that counts did.
type Commit struct {
	*history.CommitFacts
	Signer string
}

// needs are what a condition or formula reads that the graph adds to its
// facts only when named.
type needs struct{ history, inHistory, commits bool }

func (n *needs) add(o needs) {
	n.history = n.history || o.history
	n.inHistory = n.inHistory || o.inHistory
	n.commits = n.commits || o.commits
}

// readsField notes reading field name of a row of list.
func (n *needs) readsField(list *schema.Field, name string) {
	if list != nil && list.Name == schema.SignaturesName && name == schema.CommitInHistory {
		n.inHistory = true
	}
}

// use adds to the facts what n names.
func (g *Graph) use(n needs) error {
	if n.history {
		if err := g.useHistory(); err != nil {
			return err
		}
	}
	if n.inHistory {
		if err := g.useInHistory(); err != nil {
			return err
		}
	}
	if n.commits {
		return g.useCommits()
	}
	return nil
}

// Signatures are e's counting signatures, newest first.
func (g *Graph) Signatures(e *model.Entity) []Signature { return g.src.Signatures[e.ID] }

// removedNode names a removed entity's node; an ID has no space.
func removedNode(identity string) string { return schema.RemovedName + " " + identity }

// addSignatures adds the signatures' rows, all but commit_in_history, and
// the removed entities.
func (g *Graph) addSignatures() {
	str, db := datalog.String, g.facts
	g.eachSignature(func(node string, i int, s Signature) {
		row := RowNode(node, schema.SignaturesName, i)
		db.MustAdd(RelRow, str(node), str(schema.SignaturesName), row)
		db.MustAdd(RelLink, row, str("signer"), str(s.Signer))
		for _, f := range [][2]string{{"date", s.Date}, {"time", s.Time}, {"meaning", s.Meaning}, {"role", s.Role}, {"commit", s.Commit}} {
			db.MustAdd(RelField, row, str(f[0]), str(f[1]))
		}
	})
	for _, r := range g.src.Removed {
		node := str(removedNode(r.Identity))
		db.MustAdd(RelEntity, node, str(schema.RemovedName))
		for _, f := range [][2]string{{"identity", r.Identity}, {"id", r.ID}, {"type", r.Type}} {
			db.MustAdd(RelField, node, str(f[0]), str(f[1]))
		}
	}
}

func (g *Graph) eachSignature(do func(node string, i int, s Signature)) {
	for _, e := range g.Entities {
		for i, s := range g.src.Signatures[e.ID] {
			do(e.ID, i, s)
		}
	}
	for _, r := range g.src.Removed {
		for i, s := range r.Signatures {
			do(removedNode(r.Identity), i, s)
		}
	}
}

// useInHistory adds each signature's commit_in_history, once.
func (g *Graph) useInHistory() error {
	if g.inHistoryRead {
		return g.inHistoryErr
	}
	g.inHistoryRead = true
	any := false
	g.eachSignature(func(string, int, Signature) { any = true })
	if !any {
		return nil
	}
	if g.src.InHistory == nil {
		g.inHistoryErr = ErrNoHistory
		return g.inHistoryErr
	}
	in, err := g.src.InHistory()
	if err != nil {
		g.inHistoryErr = err
		return err
	}
	g.eachSignature(func(node string, i int, s Signature) {
		g.facts.MustAdd(RelField, RowNode(node, schema.SignaturesName, i), datalog.String(schema.CommitInHistory), datalog.Boolean(in(s.Commit)))
	})
	return nil
}

// useCommits adds the commits, once.
func (g *Graph) useCommits() error {
	if g.commitsRead {
		return g.commitsErr
	}
	g.commitsRead = true
	if g.src.Commits == nil {
		g.commitsErr = errors.New("from: commits reads the repository's git history, and there is none here")
		return g.commitsErr
	}
	cs, err := g.src.Commits()
	if err != nil {
		g.commitsErr = err
		return err
	}
	str := datalog.String
	g.commits = cs
	for i := range cs {
		c := &cs[i]
		node := str(schema.CommitsName + " " + c.Hash)
		g.facts.MustAdd(RelEntity, node, str(schema.CommitsName))
		for _, f := range [][2]string{{"commit", c.Hash}, {"date", c.Date}, {"author", c.Author}, {"author_email", c.AuthorEmail},
			{"committer", c.Committer}, {"committer_email", c.CommitterEmail}, {"subject", c.Subject}, {"message", c.Message}} {
			if f[1] != "" {
				g.facts.MustAdd(RelField, node, str(f[0]), str(f[1]))
			}
		}
		g.facts.MustAdd(RelField, node, str("parents"), datalog.Number(float64(c.Parents)))
		if c.Signer != "" {
			g.facts.MustAdd(RelLink, node, str("signer"), str(c.Signer))
		}
	}
	return nil
}

// Derived is what a query on commits or removed matched: one of the two.
type Derived struct {
	Commit  *Commit
	Removed *RemovedEntity
}

// Derived returns what b, whose from: is commits or removed, matches: the
// commits newest first, as history lists them, the removed entities by
// ID.
func (g *Graph) Derived(b *Block) ([]Derived, error) {
	if len(b.From) != 1 || !b.From[0].Derived {
		return nil, fmt.Errorf("not a query on %s or %s", schema.CommitsName, schema.RemovedName)
	}
	cp, err := compile(g.Schema, b.From, b.Where, "q_")
	if err != nil {
		return nil, err
	}
	if err := g.use(cp.needs); err != nil {
		return nil, err
	}
	out, err := datalog.Eval(cp.prog, g.facts)
	if err != nil {
		return nil, err
	}
	matched := map[string]bool{}
	for _, t := range out.Relation(cp.match).Tuples() {
		matched[t[0].S] = true
	}
	var ds []Derived
	if b.From[0].Name == schema.CommitsName {
		for i := range g.commits {
			if c := &g.commits[i]; matched[schema.CommitsName+" "+c.Hash] {
				ds = append(ds, Derived{Commit: c})
			}
		}
		return ds, nil
	}
	for i := range g.src.Removed {
		if r := &g.src.Removed[i]; matched[removedNode(r.Identity)] {
			ds = append(ds, Derived{Removed: r})
		}
	}
	return ds, nil
}
