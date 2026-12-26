package ledger

import (
	"cmp"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/dynamatt/provenance/internal/commitsig"
)

// Ledger is a project's entries, read and judged.
type Ledger struct {
	// Records are every file of the folder, in the order they were made:
	// an entry after those it follows, then by time and hash. A file that
	// isn't a valid entry comes last.
	Records []*Record
	// Founding is the entry that started the ledger, nil when it has none.
	Founding *Record
	// Policy is what now says who approves signers and the configuration.
	Policy Policy

	signers  map[string]*version // now, by identity
	commit   map[string]commitKey
	approved *Record // the newest counting approval of a configuration
}

// Record is one file of the ledger.
type Record struct {
	// Hash names the file: the SHA-256 of its bytes.
	Hash  string
	Entry *Entry
	// Time is its timestamp's, in UTC.
	Time time.Time
	// Invalid says why the file is no valid entry, "" when it is one.
	Invalid string
	// Discounted says why a valid entry doesn't count, "" when it does.
	Discounted string

	withdrawn map[string]*Record // by item key
	order     int
}

// Path is the record's file, from the repository root.
func (r *Record) Path() string { return Dir + "/" + r.Hash + ".json" }

// Counts reports a valid entry whose signer could make it.
func (r *Record) Counts() bool { return r.Invalid == "" && r.Discounted == "" }

// Withdrawn is the entry that withdrew the item of identity, or nil.
func (r *Record) Withdrawn(identity string) *Record { return r.withdrawn[identity] }

// configurationKey is the configuration's key in withdrawn.
const configurationKey = "configuration"

func (it Item) key() string {
	if it.Configuration != "" {
		return configurationKey
	}
	return it.Identity
}

// version is a signer as an entry approved them.
type version struct {
	SignerKeys
	by *Record
}

type commitKey struct {
	signer  string
	revoked string
}

// Read reads the ledger of the project component in files, checking each
// entry's timestamp with check. A repository without the folder has an
// empty ledger.
func Read(files fs.FS, component string, check StampChecker) (*Ledger, error) {
	entries, err := fs.ReadDir(files, Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return &Ledger{}, nil
	}
	if err != nil {
		return nil, err
	}
	var all []*Record
	for _, d := range entries {
		name, ok := strings.CutSuffix(d.Name(), ".json")
		if d.IsDir() || !ok {
			continue
		}
		data, err := fs.ReadFile(files, Dir+"/"+d.Name())
		if err != nil {
			return nil, err
		}
		// An entry is JSON on one line: a checkout that writes CRLF
		// changes only its end.
		if n := len(data); n > 1 && data[n-2] == '\r' && data[n-1] == '\n' {
			data = append(data[:n-2:n-2], '\n')
		}
		r := &Record{Hash: name, withdrawn: map[string]*Record{}}
		if err := r.read(data, component, check); err != nil {
			r.Invalid = err.Error()
		}
		all = append(all, r)
	}
	return judge(all), nil
}

// read parses and checks one file, all but what it follows.
func (r *Record) read(data []byte, component string, check StampChecker) error {
	if Name(data) != r.Hash+".json" {
		return errors.New("its name is not the hash of its content: it was edited or renamed")
	}
	var f File
	if err := decodeCanonical(data, &f); err != nil {
		return err
	}
	e := &f.Entry
	r.Entry = e
	if err := e.check(); err != nil {
		return err
	}
	if e.Component != component {
		return fmt.Errorf("it was signed for the component %s, not %s", e.Component, component)
	}
	key, err := ParsePublicKey(e.Key)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.Strict().DecodeString(f.Signature)
	if err != nil {
		return errors.New("its signature is not base64")
	}
	signed, err := e.SignedBytes()
	if err != nil {
		return err
	}
	if len(sig) != ed25519.SignatureSize || !ed25519.Verify(key, signed, sig) {
		return errors.New("its signature does not match its content")
	}
	token, err := base64.StdEncoding.Strict().DecodeString(f.Timestamp)
	if err != nil {
		return errors.New("its timestamp is not base64")
	}
	t, err := check(token, imprint(signed, sig))
	if err != nil {
		return fmt.Errorf("its timestamp: %w", err)
	}
	r.Time = t.UTC()
	return nil
}

// judge orders the records, checks what each follows, and decides which
// count.
func judge(all []*Record) *Ledger {
	byHash := map[string]*Record{}
	for _, r := range all {
		byHash[r.Hash] = r
	}
	slices.SortFunc(all, func(a, b *Record) int { return strings.Compare(a.Hash, b.Hash) })
	// follows checks r's chain once: 1 while in progress, 2 when done. A
	// loop can't be made, since a name is a hash of what it follows.
	done := map[*Record]bool{}
	var follows func(r *Record)
	follows = func(r *Record) {
		if done[r] || r.Invalid != "" {
			return
		}
		done[r] = true
		for _, h := range r.Entry.Prev {
			p := byHash[h]
			if p == nil {
				r.Invalid = fmt.Sprintf("it follows %s, which is missing: an entry was deleted", short(h))
				return
			}
			follows(p)
			switch {
			case p.Invalid != "":
				r.Invalid = fmt.Sprintf("it follows %s, which is not valid", short(h))
				return
			case p.Time.After(r.Time):
				r.Invalid = fmt.Sprintf("its timestamp is before that of %s, which it follows", short(h))
				return
			}
			r.order = max(r.order, p.order+1)
		}
	}
	for _, r := range all {
		follows(r)
	}
	compare := func(a, b *Record) int {
		return cmp.Or(a.Time.Compare(b.Time), cmp.Compare(a.order, b.order), strings.Compare(a.Hash, b.Hash))
	}
	// One entry founds the ledger, the earliest; another, and what
	// follows only it, is no part of this one.
	l := &Ledger{}
	for _, r := range all {
		if r.Invalid == "" && len(r.Entry.Prev) == 0 && (l.Founding == nil || compare(r, l.Founding) < 0) {
			l.Founding = r
		}
	}
	valid := slices.DeleteFunc(slices.Clone(all), func(r *Record) bool { return r.Invalid != "" })
	slices.SortFunc(valid, compare)
	for _, r := range valid {
		if len(r.Entry.Prev) == 0 && r != l.Founding {
			r.Invalid = fmt.Sprintf("it starts a second ledger beside %s", short(l.Founding.Hash))
		}
		for _, h := range r.Entry.Prev {
			if byHash[h].Invalid != "" {
				r.Invalid = fmt.Sprintf("it follows %s, which is not valid", short(h))
			}
		}
	}
	valid = slices.DeleteFunc(valid, func(r *Record) bool { return r.Invalid != "" })
	l.Records = slices.Clone(valid)
	for _, r := range all {
		if r.Invalid != "" {
			l.Records = append(l.Records, r)
		}
	}
	// A later entry can revoke a key from an earlier day, so which
	// entries count, and so which revocations do, is found by passes until
	// none changes. Two signers revoking each other's keys could go round
	// for ever: both revocations then stand.
	revoked := map[string]string{}
	for i := 0; ; i++ {
		next := l.pass(valid, byHash, revoked)
		if i > len(valid) {
			for k, d := range revoked {
				if next[k] == "" || d < next[k] {
					next[k] = d
				}
			}
		}
		if same(next, revoked) {
			return l
		}
		revoked = next
	}
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// pass decides, in order, which of the valid entries count, given the keys
// revoked, each from its day, and returns those the counting ones revoke.
func (l *Ledger) pass(valid []*Record, byHash map[string]*Record, revoked map[string]string) map[string]string {
	l.signers, l.commit, l.approved = map[string]*version{}, map[string]commitKey{}, nil
	history := map[string][]*version{} // every approval of a signer, in order
	owners := map[string]string{}      // key and its use → signer
	out := map[string]string{}
	for _, r := range valid {
		r.Discounted, r.withdrawn = "", map[string]*Record{}
	}
	// The policy is the newest approved configuration's, or else the
	// founding entry's.
	var policies []*Record
	policy := func() {
		for _, r := range slices.Backward(policies) {
			if r.withdrawn[configurationKey] == nil {
				l.Policy = *r.Entry.Policy
				return
			}
		}
	}
	current := func(identity string) *version {
		vs := history[identity]
		for i := len(vs) - 1; i >= 0; i-- {
			if vs[i].by.withdrawn[identity] == nil {
				return vs[i]
			}
		}
		return nil
	}
	for _, r := range valid {
		e := r.Entry
		if r == l.Founding {
			r.Discounted = foundingProblem(e)
			if r.Discounted == "" {
				policies = append(policies, r)
				policy()
			}
		} else {
			r.Discounted = l.holds(e, current(e.Signer.Identity))
		}
		if from := revoked[e.Key]; r.Discounted == "" && from != "" && r.Time.Format(time.DateOnly) >= from {
			r.Discounted = "its key is revoked from " + from
		}
		if r.Discounted == "" && e.Items[0].Configuration != "" && e.Withdraws == "" && !e.in(l.Policy.ConfigurationApprovedBy) {
			p := l.Policy.ConfigurationApprovedBy
			r.Discounted = fmt.Sprintf("a configuration is approved in the role %s with the meaning %s", p.Role, p.Meaning)
		}
		if r.Discounted == "" && e.Withdraws != "" {
			r.Discounted = l.withdraw(r, byHash[e.Withdraws])
			policy()
		}
		if r.Discounted == "" && e.Withdraws == "" && e.in(l.Policy.ApprovedBy) {
			r.Discounted = claimed(e, owners)
		}
		if r.Discounted != "" || e.Withdraws != "" {
			continue
		}
		if e.Items[0].Configuration != "" {
			policies = append(policies, r)
			policy()
			continue
		}
		if !e.in(l.Policy.ApprovedBy) {
			continue
		}
		for _, it := range e.Items {
			if it.Fingerprint == Removed {
				// A signer removed holds nothing from here on.
				if len(history[it.Identity]) > 0 {
					l.drop(current(it.Identity), nil, it.Identity, r)
					history[it.Identity] = append(history[it.Identity], &version{by: r})
				}
				continue
			}
			if it.Signer == nil {
				continue
			}
			if was := current(it.Identity); was != nil {
				l.drop(was, it.Signer.CommitKeys, it.Identity, r)
			}
			history[it.Identity] = append(history[it.Identity], &version{SignerKeys: *it.Signer, by: r})
			for _, k := range it.Signer.ApprovalKeys {
				if k.Revoked != "" {
					out[k.Key] = k.Revoked
				}
			}
			for _, k := range it.Signer.CommitKeys {
				owners[commitID(k.Key)] = it.Identity + " commit"
				l.commit[commitID(k.Key)] = commitKey{signer: it.Identity, revoked: k.Revoked}
			}
			for _, k := range it.Signer.ApprovalKeys {
				owners[k.Key] = it.Identity + " approval"
			}
		}
	}
	for id := range history {
		if v := current(id); v != nil {
			l.signers[id] = v
		}
	}
	for _, r := range valid {
		if r.Counts() && r.Entry.Withdraws == "" && r.Entry.Items[0].Configuration != "" && r.withdrawn[configurationKey] == nil {
			l.approved = r
		}
	}
	return out
}

// drop revokes the commit keys was has and keep doesn't, those without a
// date from the day r dropped them: the commits they made before count.
func (l *Ledger) drop(was *version, keep []Key, signer string, r *Record) {
	if was == nil {
		return
	}
	for _, k := range was.CommitKeys {
		if k.Revoked == "" && !slices.ContainsFunc(keep, func(n Key) bool { return commitID(n.Key) == commitID(k.Key) }) {
			l.commit[commitID(k.Key)] = commitKey{signer: signer, revoked: r.Time.Format(time.DateOnly)}
		}
	}
}

// foundingProblem says why e can't found a ledger: it approves its own
// signer, with the key and role it is signed with.
func foundingProblem(e *Entry) string {
	if e.Policy == nil || !e.in(e.Policy.ApprovedBy) {
		return "a founding entry records its policy, and is signed in the role and meaning that approve signers"
	}
	for _, it := range e.Items {
		if it.Identity == e.Signer.Identity && it.Signer != nil && has(it.Signer, e) == "" {
			return ""
		}
	}
	return "a founding entry approves its own signer, with the key and role it is signed with"
}

// holds says why the signer of e, approved as v, couldn't make it.
func (l *Ledger) holds(e *Entry, v *version) string {
	if v == nil {
		return fmt.Sprintf("%s was not an approved signer", e.Signer.ID)
	}
	return has(&v.SignerKeys, e)
}

func has(k *SignerKeys, e *Entry) string {
	if !slices.ContainsFunc(k.ApprovalKeys, func(k Key) bool { return k.Key == e.Key }) {
		return fmt.Sprintf("its key was not an approved key of %s", e.Signer.ID)
	}
	if !slices.Contains(k.Roles, e.Role) {
		return fmt.Sprintf("%s did not hold the role %s", e.Signer.ID, e.Role)
	}
	return ""
}

// withdraw applies the withdrawal w of the entry r.
func (l *Ledger) withdraw(w, r *Record) string {
	if r == nil || !slices.Contains(l.Records, r) || r.Invalid != "" || r.Entry.Withdraws != "" {
		return fmt.Sprintf("it withdraws %s, which is no approval of this ledger", short(w.Entry.Withdraws))
	}
	if w.Entry.Signer.Identity != r.Entry.Signer.Identity && w.Entry.Role != l.Policy.ApprovedBy.Role {
		return fmt.Sprintf("only its signer, or someone in the role %s, can withdraw an entry", l.Policy.ApprovedBy.Role)
	}
	for _, it := range w.Entry.Items {
		if !slices.ContainsFunc(r.Entry.Items, func(o Item) bool { return o.key() == it.key() }) {
			return fmt.Sprintf("it withdraws %s, which %s doesn't cover", it.ID, short(r.Hash))
		}
	}
	for _, it := range w.Entry.Items {
		if r.withdrawn[it.key()] == nil {
			r.withdrawn[it.key()] = w
		}
	}
	return ""
}

// claimed says which key e approves that another signer, or the other use,
// already has: a key belongs to one signer and one use, ever.
func claimed(e *Entry, owners map[string]string) string {
	mine := map[string]string{}
	for _, it := range e.Items {
		if it.Signer == nil {
			continue
		}
		for use, keys := range map[string][]Key{"approval": it.Signer.ApprovalKeys, "commit": it.Signer.CommitKeys} {
			for _, k := range keys {
				want, id := it.Identity+" "+use, k.Key
				if use == "commit" {
					id = commitID(k.Key)
				}
				if o := cmp.Or(owners[id], mine[id]); o != "" && o != want {
					return fmt.Sprintf("it gives %s a key already recorded for another signer or use: a key belongs to one signer and one use, ever", it.ID)
				}
				mine[id] = want
			}
		}
	}
	return ""
}

// Empty reports a project with no ledger.
func (l *Ledger) Empty() bool { return len(l.Records) == 0 }

// Heads are the valid entries no other valid one follows, sorted: what the
// next entry's Prev names.
func (l *Ledger) Heads() []string {
	followed := map[string]bool{}
	out := []string{}
	for _, r := range l.Records {
		if r.Invalid == "" {
			for _, h := range r.Entry.Prev {
				followed[h] = true
			}
		}
	}
	for _, r := range l.Records {
		if r.Invalid == "" && !followed[r.Hash] {
			out = append(out, r.Hash)
		}
	}
	slices.Sort(out)
	return out
}

// Signature is a counting signature of one entity.
type Signature struct {
	Record *Record
	Item   Item
}

// Signatures are the counting signatures of the entity's content
// fingerprint, or of its removal, newest first: of one signer's in one
// role and meaning, the newest.
func (l *Ledger) Signatures(identity, fingerprint string) []Signature {
	var out []Signature
	type by struct{ signer, role, meaning string }
	seen := map[by]bool{}
	for _, r := range slices.Backward(l.Records) {
		if !r.Counts() || r.Entry.Withdraws != "" || r.withdrawn[identity] != nil {
			continue
		}
		for _, it := range r.Entry.Items {
			k := by{r.Entry.Signer.Identity, r.Entry.Role, r.Entry.Meaning}
			if it.Identity == identity && it.Fingerprint == fingerprint && !seen[k] {
				seen[k] = true
				out = append(out, Signature{Record: r, Item: it})
			}
		}
	}
	return out
}

// Newest is the newest counting, unwithdrawn signature of the entity,
// whatever content it is of, or nil.
func (l *Ledger) Newest(identity string) *Signature {
	for _, r := range slices.Backward(l.Records) {
		if !r.Counts() || r.Entry.Withdraws != "" || r.withdrawn[identity] != nil {
			continue
		}
		for _, it := range r.Entry.Items {
			if it.Identity == identity {
				return &Signature{Record: r, Item: it}
			}
		}
	}
	return nil
}

// Files are the files of the entries covering each entity, by identity, in
// the order made: withdrawals, and those that count no more, included.
func (l *Ledger) Files() map[string][]string {
	out := map[string][]string{}
	for _, r := range l.Records {
		if r.Entry == nil {
			continue
		}
		for _, it := range r.Entry.Items {
			if it.Identity != "" {
				out[it.Identity] = append(out[it.Identity], r.Path())
			}
		}
	}
	return out
}

// Entities are every entity a counting entry covers, by identity, as the
// newest names it.
func (l *Ledger) Entities() map[string]Item {
	out := map[string]Item{}
	for _, r := range l.Records {
		if !r.Counts() || r.Entry.Withdraws != "" {
			continue
		}
		for _, it := range r.Entry.Items {
			if it.Identity != "" {
				out[it.Identity] = it
			}
		}
	}
	return out
}

// SignerNow is what identity's signer holds now, or nil when they are no
// approved signer.
func (l *Ledger) SignerNow(identity string) *SignerKeys {
	if v := l.signers[identity]; v != nil {
		return &v.SignerKeys
	}
	return nil
}

// Configuration is the entry approving the configuration now, or nil.
func (l *Ledger) Configuration() *Record { return l.approved }

// commitID is a commit key however it is written, so a comment doesn't
// make another key of it.
func commitID(key string) string {
	if k, err := commitsig.ParseKey(key); err == nil {
		return k.ID
	}
	return key
}

// CommitKey is the signer whose commit key has the ID id, and the day it
// is revoked from, "" when it isn't.
func (l *Ledger) CommitKey(id string) (signer, revoked string) {
	k := l.commit[id]
	return k.signer, k.revoked
}

// CommitKeys are the commit keys an approval recorded, by ID; one that
// can't be read is left out.
func (l *Ledger) CommitKeys() []*commitsig.Key {
	seen := map[string]bool{}
	var out []*commitsig.Key
	for _, r := range l.Records {
		if !r.Counts() {
			continue
		}
		for _, it := range r.Entry.Items {
			if it.Signer == nil {
				continue
			}
			for _, k := range it.Signer.CommitKeys {
				p, err := commitsig.ParseKey(k.Key)
				if err != nil || seen[p.ID] || l.commit[p.ID].signer == "" {
					continue
				}
				seen[p.ID] = true
				out = append(out, p)
			}
		}
	}
	slices.SortFunc(out, func(a, b *commitsig.Key) int { return strings.Compare(a.ID, b.ID) })
	return out
}

func short(hash string) string { return hash[:min(12, len(hash))] }
