// Package signing makes a signature entry (DES-0041): what it covers, read
// from HEAD, the checks a signer must pass before being asked for the
// passphrase, and that the entry made counts before it is written.
package signing

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/dynamatt/provenance/internal/commitsig"
	"github.com/dynamatt/provenance/internal/configuration"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
)

// Refusal is something sign won't sign: exit 1, where a failure of the
// tool or how it is run is 2.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

func refuse(format string, args ...any) error { return &Refusal{fmt.Sprintf(format, args...)} }

// Request is what to sign: the entities named, by ID or identity, those
// changed since a commit, removals, the configuration, or a
// withdrawal of an entry.
type Request struct {
	Entities      []string
	ChangedSince  string // a full commit hash
	Removed       []string
	Configuration bool
	Withdraw      string // an entry's hash, or its start
	Meaning, Role string
}

// Withdrawn is what a withdrawal means when the request gives no meaning.
const Withdrawn = "withdrawn"

// Project is a repository as sign reads it: HEAD's content with the
// working tree's ledger, whose newest entries may not be committed yet.
type Project struct {
	Head, Work *load.Result
	Commit     string
	// Skipped are the entities changed since the commit asked for that the
	// schema's signs: leaves out of the entry prepared, each with why.
	Skipped []string
	repo    *repo.Repo
	h       *history.Repo
}

// Open loads rp for signing.
func Open(rp *repo.Repo, h *history.Repo) (*Project, error) {
	head, err := load.At(rp, h, h.HEAD())
	if errors.Is(err, history.ErrNotInCommit) {
		return nil, refuse("nothing here is committed yet: commit it, then sign")
	}
	if err != nil {
		return nil, err
	}
	work, err := load.Load(rp)
	if err != nil {
		return nil, err
	}
	for _, r := range []*load.Result{head, work} {
		if err := r.Err(); err != nil {
			return nil, refuse("%v: put it right before signing", err)
		}
	}
	if head, err = head.WithLedger(work.Ledger); err != nil {
		return nil, err
	}
	return &Project{Head: head, Work: work, Commit: h.HEAD(), repo: rp, h: h}, nil
}

// find is the entity named by ID or identity.
func find(r *load.Result, name string) *model.Entity {
	for _, e := range r.Entities {
		if e.ID == name || e.Identity() == name {
			return e
		}
	}
	return nil
}

// Owner is the signer whose entity has the approval key public, and what
// the entity holds; nil when none has.
func (p *Project) Owner(public string) *model.Entity {
	for _, e := range p.Head.Entities {
		if k := p.keys(e); k != nil && slices.ContainsFunc(k.ApprovalKeys, func(k ledger.Key) bool { return k.Key == public }) {
			return e
		}
	}
	return nil
}

// keys are what a signer's entity holds, nil for any other entity.
func (p *Project) keys(e *model.Entity) *ledger.SignerKeys {
	sg := p.Head.Schema.Signer
	if sg == nil || !e.Schema.IsA(sg.Type.Name) {
		return nil
	}
	list := func(l schema.KeyList) []ledger.Key {
		out := []ledger.Key{}
		v := e.Field(l.Field)
		if v == nil || !v.Present || v.Invalid {
			return out
		}
		for _, row := range v.Rows {
			var k ledger.Key
			for _, cell := range row {
				if !cell.Present {
					continue
				}
				switch cell.Field.Name {
				case l.Key:
					k.Key = strings.TrimSpace(cell.Str)
				case l.Revoked:
					k.Revoked = cell.Str
				}
			}
			if k.Key != "" {
				out = append(out, k)
			}
		}
		return out
	}
	sk := &ledger.SignerKeys{ApprovalKeys: list(sg.ApprovalKeys), CommitKeys: list(sg.CommitKeys), Roles: []string{}}
	if v := e.Field(sg.Roles); v != nil && v.Present && !v.Invalid {
		for _, item := range v.Items {
			if item.Present {
				sk.Roles = append(sk.Roles, item.Str)
			}
		}
	}
	return sk
}

// Prepare is the entry req asks for, signed by the holder of the key
// public, with everything checked but the passphrase and the timestamp.
func (p *Project) Prepare(req Request, public string) (*ledger.Entry, error) {
	sg, l := p.Head.Schema.Signer, p.Head.Ledger
	if sg == nil {
		return nil, refuse("no type in schema/ is marked signer:, so nobody can sign; provenance init's starter shows how")
	}
	for _, r := range l.Records {
		if r.Invalid != "" {
			return nil, refuse("%s: %s: an entry can't follow a ledger that isn't valid", r.Path(), r.Invalid)
		}
	}
	owner := p.Owner(public)
	if owner == nil {
		return nil, refuse("no committed %s has the approval key %s: add it to %s of yours, commit it, and have it approved", sg.Type.Name, public, sg.ApprovalKeys.Field)
	}
	policy := l.Policy
	if l.Empty() {
		policy = ledger.Policy{ApprovedBy: ledger.RoleMeaning(sg.ApprovedBy), ConfigurationApprovedBy: ledger.RoleMeaning(sg.ConfigurationApprovedBy)}
	}
	e := &ledger.Entry{Component: p.repo.Component.Code, Commit: p.Commit, Key: public, Meaning: req.Meaning, Role: req.Role,
		Prev: l.Heads(), Signer: ledger.Signer{Identity: owner.Identity(), ID: owner.ID, Name: owner.Title()}}
	if e.Signer.Name == "" {
		e.Signer.Name = owner.ID
	}

	var err error
	switch {
	case req.Withdraw != "":
		err = p.withdrawal(e, req)
	case req.Configuration:
		err = p.configuration(e, policy, sg)
	default:
		err = p.entities(e, req)
	}
	if err != nil {
		return nil, err
	}
	if e.Role == "" || e.Meaning == "" {
		return nil, errors.New("give --meaning and --role: what the signature means, and the role it is made in")
	}
	if en := p.Head.Schema.Enums[sg.Meanings]; req.Withdraw == "" && !slices.Contains(en.Values, e.Meaning) {
		return nil, fmt.Errorf("--meaning %s is not a value of %s (values: %s)", e.Meaning, en.Name, strings.Join(en.Values, ", "))
	}

	var held *ledger.SignerKeys
	if l.Empty() {
		// The founding entry approves its own signer.
		if e.Role != policy.ApprovedBy.Role || e.Meaning != policy.ApprovedBy.Meaning ||
			!slices.ContainsFunc(e.Items, func(it ledger.Item) bool { return it.Identity == owner.Identity() }) {
			return nil, refuse("the first signature approves its own signer: provenance sign %s --meaning %s --role %s", owner.ID, policy.ApprovedBy.Meaning, policy.ApprovedBy.Role)
		}
		e.Policy = &policy
		held = p.keys(owner)
	} else if held = l.SignerNow(owner.Identity()); held == nil {
		return nil, refuse("%s is not an approved signer yet: someone in the role %s approves them with provenance sign %s --meaning %s --role %s", owner.ID,
			policy.ApprovedBy.Role, owner.ID, policy.ApprovedBy.Meaning, policy.ApprovedBy.Role)
	}
	i := slices.IndexFunc(held.ApprovalKeys, func(k ledger.Key) bool { return k.Key == public })
	switch {
	case i < 0:
		return nil, refuse("the key is on %s, which hasn't been approved since it was added: someone in the role %s signs %s", owner.ID, policy.ApprovedBy.Role, owner.ID)
	case held.ApprovalKeys[i].Revoked != "" && held.ApprovalKeys[i].Revoked <= time.Now().UTC().Format(time.DateOnly):
		return nil, refuse("the key is revoked from %s", held.ApprovalKeys[i].Revoked)
	case !slices.Contains(held.Roles, e.Role):
		return nil, refuse("%s does not hold the role %s (approved for: %s)", owner.ID, e.Role, strings.Join(held.Roles, ", "))
	}
	if req.Withdraw != "" || req.Configuration {
		return e, nil
	}
	return e, p.allowed(e, req)
}

// allowed holds e to the schema's signs: (DES-0039), what its role may sign
// with its meaning. An entity the request names is refused; one it found by
// what changed is left out.
func (p *Project) allowed(e *ledger.Entry, req Request) error {
	sg := p.Head.Schema.Signer
	if sg.Signs == nil {
		return nil
	}
	rows, err := query.ParseSigns(p.Head.Schema)
	if err != nil {
		return refuse("%s: %v: put it right before signing", sg.Type.File, err)
	}
	named := func(it ledger.Item) bool {
		is := func(name string) bool { return name == it.ID || name == it.Identity }
		return slices.ContainsFunc(req.Entities, is) || slices.ContainsFunc(req.Removed, is)
	}
	p.Skipped = nil
	var kept []ledger.Item
	for _, it := range e.Items {
		why, err := p.barred(rows, it, schema.RoleMeaning{Role: e.Role, Meaning: e.Meaning})
		switch {
		case err != nil:
			return err
		case why == "":
			kept = append(kept, it)
		case named(it):
			return refuse("%s: %s", it.ID, why)
		default:
			p.Skipped = append(p.Skipped, it.ID+": "+why)
		}
	}
	if len(kept) == 0 {
		return refuse("nothing to sign: %s", strings.Join(p.Skipped, "; "))
	}
	e.Items = kept
	return nil
}

// barred is why rows don't let it be signed so, "" when one does. A removed
// entity has no values left for a where: to read, so its type decides.
func (p *Project) barred(rows []query.Signs, it ledger.Item, by schema.RoleMeaning) (string, error) {
	m := find(p.Head, it.Identity)
	var line int
	for _, row := range rows {
		if row.RoleMeaning != by || !row.Takes(it.Type) {
			continue
		}
		if it.Fingerprint == ledger.Removed {
			return "", nil
		}
		ok, err := p.Head.Graph.Allows(row, m)
		if ok || err != nil {
			return "", err
		}
		line = row.Line
	}
	at := p.Head.Schema.Signer.Type.File
	if line == 0 {
		return fmt.Sprintf("the role %s doesn't sign %s as %s (signs: in %s; provenance sign roles lists what each role signs)", by.Role, it.Type, by.Meaning, at), nil
	}
	for _, s := range p.Head.Ledger.Signatures(it.Identity, it.Fingerprint) {
		if e := s.Record.Entry; e.Role == by.Role && e.Meaning == by.Meaning {
			return fmt.Sprintf("it needs no signature as %s in the role %s now: %s (%s:%d)", by.Meaning, by.Role, signedOn(s.Record), at, line), nil
		}
	}
	return fmt.Sprintf("the role %s can't sign it as %s now: it doesn't meet the where: at %s:%d", by.Role, by.Meaning, at, line), nil
}

func (p *Project) configuration(e *ledger.Entry, policy ledger.Policy, sg *schema.Signer) error {
	by := policy.ConfigurationApprovedBy
	if (e.Role != "" && e.Role != by.Role) || (e.Meaning != "" && e.Meaning != by.Meaning) {
		return refuse("the configuration is approved in the role %s with the meaning %s", by.Role, by.Meaning)
	}
	e.Role, e.Meaning = by.Role, by.Meaning
	fp, files, err := configuration.Of(p.Head.Repo.Files())
	if err != nil {
		return refuse("%v", err)
	}
	now, nowFiles, err := configuration.Of(p.Work.Repo.Files())
	if err != nil {
		return refuse("%v", err)
	}
	if fp != now {
		var paths []string
		for _, d := range configuration.Differences(files, nowFiles) {
			paths = append(paths, d.Path)
		}
		return refuse("the configuration has uncommitted changes (%s): commit them, then sign", strings.Join(paths, ", "))
	}
	e.Items = []ledger.Item{{Configuration: fp, Files: files}}
	// Who approves from here on is what the schema approved says.
	e.Policy = &ledger.Policy{ApprovedBy: ledger.RoleMeaning(sg.ApprovedBy), ConfigurationApprovedBy: ledger.RoleMeaning(sg.ConfigurationApprovedBy)}
	return nil
}

func (p *Project) withdrawal(e *ledger.Entry, req Request) error {
	l := p.Head.Ledger
	var found []*ledger.Record
	for _, r := range l.Records {
		if strings.HasPrefix(r.Hash, strings.TrimSuffix(req.Withdraw, ".json")) {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		return refuse("%d entries of the ledger start with %s", len(found), req.Withdraw)
	}
	was := found[0]
	if was.Entry.Withdraws != "" {
		return refuse("%s is itself a withdrawal; sign what it withdrew again", req.Withdraw)
	}
	e.Withdraws = was.Hash
	if e.Meaning == "" {
		e.Meaning = Withdrawn
	}
	if e.Role == "" {
		e.Role = l.Policy.ApprovedBy.Role
		if was.Entry.Signer.Identity == e.Signer.Identity {
			e.Role = was.Entry.Role
		}
	}
	left := map[string]bool{}
	for _, name := range req.Entities {
		left[name] = true
	}
	for _, it := range was.Entry.Items {
		id := it.ID
		if cur := find(p.Head, it.Identity); cur != nil {
			id = cur.ID
		}
		if len(req.Entities) > 0 && !left[it.Identity] && !left[it.ID] && !left[id] {
			continue
		}
		delete(left, it.Identity)
		delete(left, it.ID)
		delete(left, id)
		it.Signer = nil
		e.Items = append(e.Items, it)
	}
	for _, name := range req.Entities {
		if left[name] {
			return refuse("entry %s doesn't cover %s", req.Withdraw, name)
		}
	}
	return nil
}

func (p *Project) entities(e *ledger.Entry, req Request) error {
	covered := p.Head.Ledger.Entities()
	seen := map[string]bool{}
	add := func(m *model.Entity) error {
		if seen[m.Identity()] {
			return nil
		}
		seen[m.Identity()] = true
		it, err := p.item(m)
		if err == nil {
			e.Items = append(e.Items, *it)
		}
		return err
	}
	remove := func(identity string, was ledger.Item) {
		if !seen[identity] {
			seen[identity] = true
			e.Items = append(e.Items, ledger.Item{Identity: identity, ID: was.ID, Type: was.Type, Fingerprint: ledger.Removed})
		}
	}
	for _, name := range req.Entities {
		m := find(p.Head, name)
		if m == nil {
			if find(p.Work, name) != nil {
				return refuse("%s is not committed yet: commit it, then sign", name)
			}
			return refuse("no entity %s; to approve a removal, use --removed", name)
		}
		if err := add(m); err != nil {
			return err
		}
	}
	if req.ChangedSince != "" {
		old, err := load.At(p.repo, p.h, req.ChangedSince)
		if err != nil {
			return err
		}
		if err := old.Err(); err != nil {
			return fmt.Errorf("at %s: %w", history.Short(req.ChangedSince), err)
		}
		for _, m := range p.Head.Entities {
			fp, err := p.Head.Fingerprint(m)
			if err != nil {
				return refuse("%v", err)
			}
			if was := find(old, m.Identity()); was != nil {
				if ofp, err := old.Fingerprint(was); err == nil && ofp == fp {
					continue
				}
			}
			if err := add(m); err != nil {
				return err
			}
		}
		for _, m := range old.Entities {
			if find(p.Head, m.Identity()) == nil && find(p.Work, m.Identity()) == nil {
				remove(m.Identity(), ledger.Item{ID: m.ID, Type: m.Type})
			}
		}
	}
	for _, name := range req.Removed {
		if m := find(p.Head, name); m != nil {
			return refuse("%s is still in the repository (%s); commit its removal, then sign it", name, m.Path)
		}
		found := ""
		for identity, it := range covered {
			if identity == name || it.ID == name {
				if found != "" {
					return refuse("%s was the ID of more than one entity; name the one removed by its identity", name)
				}
				found = identity
			}
		}
		if found == "" {
			return refuse("no signature covers %s, so its removal needs none", name)
		}
		remove(found, covered[found])
	}
	if len(e.Items) == 0 {
		return refuse("nothing to sign")
	}
	slices.SortFunc(e.Items, func(a, b ledger.Item) int { return strings.Compare(a.ID+" "+a.Identity, b.ID+" "+b.Identity) })
	return nil
}

// item is what is signed of m, which must read the same in the working
// tree.
func (p *Project) item(m *model.Entity) (*ledger.Item, error) {
	fp, err := p.Head.Fingerprint(m)
	if err != nil {
		return nil, refuse("%v", err)
	}
	w := find(p.Work, m.Identity())
	if w == nil {
		return nil, refuse("%s is deleted and the deletion isn't committed: commit it, then sign", m.ID)
	}
	if now, err := p.Work.Fingerprint(w); err != nil || now != fp {
		return nil, refuse("%s (%s), or something it shows, has uncommitted changes: commit them, then sign", m.ID, m.Path)
	}
	if slices.Contains(p.Head.Unsettled, m.ID) {
		return nil, refuse("%s shows something that depends on its own signatures, so none would count", m.ID)
	}
	it := &ledger.Item{Identity: m.Identity(), ID: m.ID, Type: m.Type, Fingerprint: fp, Signer: p.keys(m)}
	if it.Signer != nil {
		for _, k := range it.Signer.ApprovalKeys {
			if _, err := ledger.ParsePublicKey(k.Key); err != nil {
				return nil, refuse("%s: %v", m.ID, err)
			}
		}
		for _, k := range it.Signer.CommitKeys {
			if _, err := commitsig.ParseKey(k.Key); err != nil {
				return nil, refuse("%s: %v", m.ID, err)
			}
		}
	}
	return it, nil
}

// Seal signs e with key, timestamps it, and checks that it counts and that
// each entity it covers then has its signature. It returns the file to
// write, as a repository path.
//
// An entity can show what another's approval decides, such as a document
// listing what is approved, and signing both changes it, so its signature
// wouldn't hold. With partial, for a set the signer didn't name one by one,
// such entities are left out, named in left, for a signature of their own
// afterwards; without it they refuse the whole.
func (p *Project) Seal(e *ledger.Entry, key ed25519.PrivateKey, stamp ledger.Stamper, partial bool) (path string, data []byte, left []string, err error) {
	for {
		path, data, changed, own, err := p.seal(e, key, stamp)
		if err != nil || len(changed) == 0 {
			return path, data, left, err
		}
		if len(own) > 0 && !partial {
			return "", nil, nil, refuse("signing %s changes what it shows, so the signature would not count, and wasn't written: have its queries read no value that depends on its signatures", own[0])
		}
		var ids []string
		rest := *e
		rest.Items = nil
		for _, it := range e.Items {
			if changed[it.Identity] {
				ids = append(ids, it.ID)
			} else {
				rest.Items = append(rest.Items, it)
			}
		}
		if !partial || len(rest.Items) == 0 {
			return "", nil, nil, refuse("signing the rest changes what %s shows, so the signature would not count, and wasn't written: sign it by itself afterwards", strings.Join(ids, ", "))
		}
		left = append(left, ids...)
		e = &rest
	}
}

// seal is Seal of exactly e: changed are the entities, by identity, the
// signature leaves without it, and own the IDs of those that read their own
// signatures, which none can hold on.
func (p *Project) seal(e *ledger.Entry, key ed25519.PrivateKey, stamp ledger.Stamper) (path string, data []byte, changed map[string]bool, own []string, err error) {
	fail := func(err error) (string, []byte, map[string]bool, []string, error) { return "", nil, nil, nil, err }
	name, data, err := ledger.Seal(*e, key, stamp)
	if err != nil {
		return fail(err)
	}
	path = ledger.Dir + "/" + name
	l, err := ledger.Read(with{p.Work.Repo.Files(), path, data}, p.repo.Component.Code, load.StampChecker(p.repo.Component))
	if err != nil {
		return fail(err)
	}
	var rec *ledger.Record
	for _, r := range l.Records {
		if r.Hash+".json" == name {
			rec = r
		}
	}
	switch {
	case rec.Invalid != "":
		return fail(refuse("the entry made is not valid, and wasn't written: %s", rec.Invalid))
	case rec.Discounted != "":
		return fail(refuse("the entry made would not count, and wasn't written: %s", rec.Discounted))
	}
	if e.Withdraws != "" || e.Items[0].Configuration != "" {
		return path, data, nil, nil, nil
	}
	after, err := p.Head.WithLedger(l)
	if err != nil {
		return fail(err)
	}
	changed = map[string]bool{}
	for _, it := range e.Items {
		if it.Fingerprint == ledger.Removed {
			continue
		}
		m := find(after, it.Identity)
		if !slices.ContainsFunc(after.Graph.Signatures(m), func(s query.Signature) bool { return s.Entry == rec.Hash }) {
			changed[it.Identity] = true
			if slices.Contains(after.Unsettled, m.ID) {
				own = append(own, it.ID)
			}
		}
	}
	return path, data, changed, own, nil
}

// with is files with one more: the entry not yet written.
type with struct {
	fs.FS
	path string
	data []byte
}

func (w with) ReadFile(name string) ([]byte, error) {
	if name == w.path {
		return slices.Clone(w.data), nil
	}
	return fs.ReadFile(w.FS, name)
}

func (w with) ReadDir(name string) ([]fs.DirEntry, error) {
	es, err := fs.ReadDir(w.FS, name)
	if name != ledger.Dir {
		return es, err
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return append(slices.Clone(es), added(strings.TrimPrefix(w.path, ledger.Dir+"/"))), nil
}

// added is the directory entry of the file added.
type added string

func (a added) Name() string             { return string(a) }
func (added) IsDir() bool                { return false }
func (added) Type() fs.FileMode          { return 0 }
func (added) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }
