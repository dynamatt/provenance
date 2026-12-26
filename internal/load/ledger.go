package load

import (
	"crypto/x509"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dynamatt/provenance/internal/commitsig"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/fingerprint"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
	"github.com/dynamatt/provenance/internal/timestamp"
)

// StampChecker checks a ledger's timestamps against the authority
// .component trusts.
func StampChecker(c repo.Component) ledger.StampChecker {
	var roots *x509.CertPool
	err := errors.New("give timestamp: with the authority's root certificates")
	if c.Timestamp.Roots != "" {
		roots, err = timestamp.Roots(c.Timestamp.Roots)
	}
	return func(token, imprint []byte) (time.Time, error) {
		if err != nil {
			return time.Time{}, fmt.Errorf("%s trusts no timestamp authority: %w", repo.ComponentFile, err)
		}
		return timestamp.Check(token, imprint, roots)
	}
}

// signed types the entities and builds their graph with the signatures
// that count (DES-0040).
//
// What an entity shows can depend on signatures: a document listing the
// approved requirements changes when one is approved. So the graph is
// built with no signature at all, then with those that count of what it
// shows, and again until nothing changes. An entity that never settles,
// because its own signatures change what it shows, has none that count.
func (r *Result) signed(known []*entity.Entity) error {
	var err error
	if r.Ledger, err = ledger.Read(r.Repo.Files(), r.Repo.Component.Code, StampChecker(r.Repo.Component)); err != nil {
		return err
	}
	return r.settle(known)
}

// WithLedger is r's entities and graph with l in place of its ledger: what
// sign checks before it writes an entry.
func (r *Result) WithLedger(l *ledger.Ledger) (*Result, error) {
	n := *r
	n.Ledger, n.Unsettled = l, nil
	var known []*entity.Entity
	for _, e := range n.Parsed {
		if n.Schema.Types[e.Type] != nil {
			known = append(known, e)
		}
	}
	return &n, n.settle(known)
}

func (r *Result) settle(known []*entity.Entity) error {
	src := query.Sources{History: r.changes, InHistory: r.inHistory, Commits: r.commits}
	build := func() (err error) {
		if r.Entities, err = model.Build(r.Schema, known); err != nil {
			return err
		}
		r.Graph, err = query.NewGraphWith(r.Schema, r.Entities, src)
		return err
	}
	covered := r.Ledger.Entities()
	src.Removed = r.removed(covered)
	if err := build(); err != nil {
		return err
	}
	unsettled := map[string]bool{}
	var states []map[string]string // each round's rows, by ID, since the last entity found unsettled
	last := map[string]string{}
	for len(covered) > 0 {
		r.fingerprints = map[string]string{}
		rows, state := map[string][]query.Signature{}, map[string]string{}
		for _, e := range r.Entities {
			if _, ok := covered[e.Identity()]; !ok {
				continue
			}
			fp, err := fingerprint.Of(r.Graph, r.Repo.Files(), e)
			var fe *fingerprint.Error
			if errors.As(err, &fe) {
				continue // reported under its own check, and unsigned
			}
			if err != nil {
				return err
			}
			r.fingerprints[e.ID] = fp
			if unsettled[e.ID] {
				continue
			}
			if ss := r.rows(r.Ledger.Signatures(e.Identity(), fp)); len(ss) > 0 {
				rows[e.ID] = ss
				for _, s := range ss {
					state[e.ID] += s.Entry + " "
				}
			}
		}
		if equal(state, last) {
			break
		}
		if i := slices.IndexFunc(states, func(s map[string]string) bool { return equal(s, state) }); i >= 0 {
			// Going round: those that changed on the way never settle.
			for _, s := range append(states[i:], state) {
				for _, e := range r.Entities {
					if s[e.ID] != state[e.ID] {
						unsettled[e.ID] = true
					}
				}
			}
			states = nil
			for id := range unsettled {
				delete(rows, id)
				delete(state, id)
			}
		}
		states = append(states, state)
		last = state
		src.Signatures = rows
		if err := build(); err != nil {
			return err
		}
	}
	for _, e := range r.Entities {
		if unsettled[e.ID] {
			r.Unsettled = append(r.Unsettled, e.ID)
		}
	}
	return nil
}

func equal(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// idOf is the ID of the entity with identity now, or was when there is
// none.
func (r *Result) idOf(identity, was string) string {
	for _, e := range r.Parsed {
		if e.Identity() == identity {
			return e.ID
		}
	}
	return was
}

func (r *Result) rows(ss []ledger.Signature) []query.Signature {
	var out []query.Signature
	for _, s := range ss {
		e := s.Record.Entry
		out = append(out, query.Signature{Entry: s.Record.Hash, Path: s.Record.Path(), Signer: r.idOf(e.Signer.Identity, e.Signer.ID), Name: e.Signer.Name,
			Date: s.Record.Time.Format(schema.DateLayout), Time: s.Record.Time.Format("15:04:05"), Meaning: e.Meaning, Role: e.Role, Commit: e.Commit})
	}
	return out
}

// removed are the entities covered that no file holds now, by ID.
func (r *Result) removed(covered map[string]ledger.Item) []query.RemovedEntity {
	here := map[string]bool{}
	for _, e := range append(slices.Clone(r.Parsed), r.Duplicates...) {
		here[e.Identity()] = true
	}
	var out []query.RemovedEntity
	for identity, it := range covered {
		if here[identity] {
			continue
		}
		re := query.RemovedEntity{Identity: identity, ID: it.ID, Type: it.Type, Signatures: r.rows(r.Ledger.Signatures(identity, ledger.Removed))}
		if n := r.Ledger.Newest(identity); n != nil {
			re.Path = n.Record.Path()
		} else {
			continue // every signature of it was withdrawn
		}
		out = append(out, re)
	}
	slices.SortFunc(out, func(a, b query.RemovedEntity) int {
		return strings.Compare(a.ID+" "+a.Identity, b.ID+" "+b.Identity)
	})
	return out
}

// Fingerprint is e's content fingerprint (DES-0060).
func (r *Result) Fingerprint(e *model.Entity) (string, error) {
	if fp := r.fingerprints[e.ID]; fp != "" {
		return fp, nil
	}
	return fingerprint.Of(r.Graph, r.Repo.Files(), e)
}

// ancestry reads the history of rev, "" for the version loaded; nil
// outside a git repository.
func (r *Result) ancestry(rev string) (*history.Ancestry, *history.Repo, error) {
	h, err := history.Open(r.Repo.Root)
	if errors.Is(err, history.ErrNotRepository) || errors.Is(err, history.ErrNoCommits) {
		return nil, nil, query.ErrNoHistory
	}
	if err != nil {
		return nil, nil, err
	}
	if rev == "" {
		rev = r.Commit
	}
	a, err := h.Ancestry(rev)
	if err != nil {
		h.Close()
		return nil, nil, err
	}
	return a, h, nil
}

// inHistory is query.Sources' InHistory.
func (r *Result) inHistory() (func(string) bool, error) {
	a, h, err := r.ancestry("")
	if err != nil {
		return nil, err
	}
	h.Close()
	return a.Has, nil
}

// commits is query.Sources' Commits: those the start commits don't reach,
// each with the signer whose key made its signature.
func (r *Result) commits() ([]query.Commit, error) {
	starts := r.Repo.Component.SignedHistoryAfter
	if len(starts) == 0 {
		return nil, nil
	}
	a, h, err := r.ancestry(r.commitsFrom)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	facts, err := a.After(starts)
	if err != nil {
		return nil, err
	}
	keys := r.Ledger.CommitKeys()
	// before are the commits shown to exist before a day: those recorded
	// by an entry that counts and was timestamped before it, and what
	// they follow.
	before := map[string]map[string]bool{}
	existed := func(commit, day string) bool {
		if before[day] == nil {
			var recorded []string
			for _, rec := range r.Ledger.Records {
				if rec.Counts() && rec.Time.Format(schema.DateLayout) < day {
					recorded = append(recorded, rec.Entry.Commit)
				}
			}
			before[day] = a.Reach(recorded...)
		}
		return before[day][commit]
	}
	out := make([]query.Commit, len(facts))
	for i, f := range facts {
		out[i].CommitFacts = f
		k := commitsig.Signer(f.Signature, f.Signed, keys)
		if k == nil {
			continue
		}
		signer, revoked := r.Ledger.CommitKey(k.ID)
		if revoked == "" || existed(f.Hash, revoked) {
			out[i].Signer = r.idOf(signer, signer)
		}
	}
	return out, nil
}
