package ledger

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// book writes entries as sign does, with timestamps the test chooses: the
// token is the time and the imprint.
type book struct {
	t     *testing.T
	files fstest.MapFS
	day   int
}

func newBook(t *testing.T) *book { return &book{t: t, files: fstest.MapFS{}} }

func at(day int) time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC).AddDate(0, 0, day) }

func check(token, imprint []byte) (time.Time, error) {
	s, ok := bytes.CutSuffix(token, imprint)
	if !ok {
		return time.Time{}, errors.New("it is of something else")
	}
	return time.Parse(time.RFC3339, string(s))
}

func secret(name string) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte(name))
	return ed25519.NewKeyFromSeed(seed[:])
}

func public(name string) string {
	return PublicKey(secret(name).Public().(ed25519.PublicKey))
}

func (b *book) read() *Ledger {
	b.t.Helper()
	l, err := Read(b.files, "TEST", check)
	if err != nil {
		b.t.Fatal(err)
	}
	return l
}

// add seals e with the named key on the next day, following the heads
// unless e says what it follows, and returns its hash.
func (b *book) add(key string, e Entry) string {
	b.t.Helper()
	b.day++
	return b.on(b.day, key, e)
}

func (b *book) on(day int, key string, e Entry) string {
	b.t.Helper()
	e.Component, e.Commit = "TEST", strings.Repeat("a", 40)
	if e.Prev == nil {
		e.Prev = b.read().Heads()
	}
	if e.Signer.Identity == "" {
		who, _, _ := strings.Cut(key, "/")
		e.Signer = Signer{Identity: who, ID: "PER-" + who, Name: who}
	}
	name, data, err := Seal(e, secret(key), func(imprint []byte) ([]byte, error) {
		return append([]byte(at(day).Format(time.RFC3339)), imprint...), nil
	})
	if err != nil {
		b.t.Fatal(err)
	}
	b.files[Dir+"/"+name] = &fstest.MapFile{Data: data}
	return strings.TrimSuffix(name, ".json")
}

func signer(who string, roles []string, keys ...Key) Item {
	if len(keys) == 0 {
		keys = []Key{{Key: public(who)}}
	}
	return Item{Identity: who, ID: "PER-" + who, Type: "Person", Fingerprint: "sha256:" + who,
		Signer: &SignerKeys{ApprovalKeys: keys, CommitKeys: []Key{{Key: "ssh " + who}}, Roles: roles}}
}

func item(id, fp string) Item { return Item{Identity: id, ID: id, Type: "Req", Fingerprint: fp} }

var policy = &Policy{ApprovedBy: RoleMeaning{"quality", "approved"}, ConfigurationApprovedBy: RoleMeaning{"config", "approved"}}

func approve(role string, items ...Item) Entry {
	return Entry{Role: role, Meaning: "approved", Items: items}
}

// founded is a ledger Ada founded, holding quality and config, who then
// approved Bob, holding qa.
func founded(t *testing.T) *book {
	b := newBook(t)
	e := approve("quality", signer("ada", []string{"quality", "config"}))
	e.Policy = policy
	b.add("ada", e)
	b.add("ada", approve("quality", signer("bob", []string{"qa"})))
	return b
}

func (b *book) record(hash string) *Record {
	b.t.Helper()
	for _, r := range b.read().Records {
		if r.Hash == hash {
			return r
		}
	}
	b.t.Fatalf("no record %s", hash)
	return nil
}

func (b *book) wants(hash, invalid, discounted string) {
	b.t.Helper()
	r := b.record(hash)
	match := func(got, want string) bool { return (want == "") == (got == "") && strings.Contains(got, want) }
	if !match(r.Invalid, invalid) || !match(r.Discounted, discounted) {
		b.t.Errorf("invalid %q, discounted %q; want %q, %q", r.Invalid, r.Discounted, invalid, discounted)
	}
}

func (b *book) signed(id, fp string) string {
	b.t.Helper()
	var out []string
	for _, s := range b.read().Signatures(id, fp) {
		out = append(out, s.Record.Entry.Signer.Identity+"/"+s.Record.Entry.Role)
	}
	return strings.Join(out, " ")
}

func TestCounts(t *testing.T) {
	b := founded(t)
	ok := b.add("bob", approve("qa", item("r1", "x"), item("r2", "y")))
	b.wants(ok, "", "")
	if got := b.signed("r1", "x"); got != "bob/qa" {
		t.Errorf("r1 signed by %q", got)
	}
	if got := b.signed("r1", "changed"); got != "" {
		t.Errorf("changed content signed by %q", got)
	}
	if got := b.signed("r2", "x"); got != "" {
		t.Errorf("moved to another entity: signed by %q", got)
	}
	b.wants(b.add("bob", approve("quality", item("r1", "x"))), "", "did not hold the role quality")
	b.wants(b.add("eve", approve("qa", item("r1", "x"))), "", "was not an approved signer")
	e := approve("qa", item("r1", "x"))
	e.Signer = Signer{Identity: "bob", ID: "PER-bob"}
	b.wants(b.add("eve", e), "", "not an approved key")
	// Someone without the approving role can't approve a signer, and a
	// signature on one in another role approves nothing.
	b.wants(b.add("bob", approve("qa", signer("eve", []string{"quality"}))), "", "")
	b.wants(b.add("eve", approve("quality", item("r1", "x"))), "", "was not an approved signer")
	// Signing again replaces the row.
	b.add("bob", approve("qa", item("r1", "x")))
	if got := b.signed("r1", "x"); got != "bob/qa" {
		t.Errorf("signed twice: %q", got)
	}
}

func TestTampering(t *testing.T) {
	b := founded(t)
	mid := b.add("bob", approve("qa", item("r1", "x")))
	last := b.add("bob", approve("qa", item("r2", "x")))
	path := Dir + "/" + mid + ".json"
	was := b.files[path].Data

	b.files[path] = &fstest.MapFile{Data: bytes.ReplaceAll(was, []byte("r1"), []byte("r9"))}
	b.wants(mid, "not the hash of its content", "")
	b.wants(last, "which is not valid", "")

	// Renamed to match, it is still unsigned.
	edited := bytes.ReplaceAll(was, []byte("r1"), []byte("r9"))
	delete(b.files, path)
	b.files[Dir+"/"+Name(edited)] = &fstest.MapFile{Data: edited}
	b.wants(strings.TrimSuffix(Name(edited), ".json"), "its signature does not match", "")
	b.wants(last, "missing: an entry was deleted", "")
	delete(b.files, Dir+"/"+Name(edited))

	// A space changes nothing it says, and is refused.
	spaced := bytes.Replace(was, []byte(`{"entry":`), []byte(`{"entry": `), 1)
	b.files[Dir+"/"+Name(spaced)] = &fstest.MapFile{Data: spaced}
	b.wants(strings.TrimSuffix(Name(spaced), ".json"), "not in canonical form", "")
	delete(b.files, Dir+"/"+Name(spaced))

	b.files[path] = &fstest.MapFile{Data: bytes.ReplaceAll(was, []byte("\n"), []byte("\r\n"))}
	b.wants(mid, "", "")
	b.wants(last, "", "")

	// Deleting the newest isn't reported (S9): its approval is gone.
	delete(b.files, Dir+"/"+last+".json")
	if got := b.signed("r2", "x"); got != "" || b.record(mid).Invalid != "" {
		t.Errorf("after deleting the newest: signed by %q, %q", got, b.record(mid).Invalid)
	}
	l, err := Read(b.files, "OTHER", check)
	if err != nil || l.Records[0].Invalid == "" {
		t.Error("another project's ledger was accepted")
	}
}

func TestRevocation(t *testing.T) {
	b := founded(t)                                               // days 1, 2
	early := b.add("bob", approve("qa", item("r1", "x")))         // 3
	stolen := b.add("bob", approve("qa", item("r2", "x")))        // 4
	b.add("ada", approve("quality", signer("bob", []string{"qa"}, // 5
		Key{Key: public("bob"), Revoked: at(4).Format(time.DateOnly)}, Key{Key: public("bob/2")})))
	b.wants(early, "", "")
	b.wants(stolen, "", "revoked from 2026-12-05")
	b.wants(b.add("bob/2", approve("qa", item("r2", "x"))), "", "")
	// A key taken off without a date: what it signed still counts.
	b.add("ada", approve("quality", signer("bob", []string{"qa"}, Key{Key: public("bob/3")})))
	b.wants(b.add("bob/2", approve("qa", item("r3", "x"))), "", "not an approved key")
	if got := b.signed("r2", "x"); got != "bob/qa" {
		t.Errorf("r2 signed by %q", got)
	}
	l := b.read()
	if who, from := l.CommitKey("ssh bob"); who != "bob" || from != "" {
		t.Errorf("commit key of %q from %q", who, from)
	}
	gone := signer("bob", []string{"qa"}, Key{Key: public("bob/3")})
	gone.Signer.CommitKeys = []Key{}
	b.add("ada", approve("quality", gone))
	if who, from := b.read().CommitKey("ssh bob"); who != "bob" || from != at(b.day).Format(time.DateOnly) {
		t.Errorf("dropped commit key of %q from %q", who, from)
	}
}

// Two signers revoking each other settle on one answer, whatever order
// the files are read in.
func TestMutualRevocation(t *testing.T) {
	b := founded(t)
	b.add("ada", approve("quality", signer("cy", []string{"quality"})))
	heads := b.read().Heads()
	day := at(4).Format(time.DateOnly)
	x := approve("quality", signer("cy", []string{"quality"}, Key{Key: public("cy"), Revoked: day}))
	y := approve("quality", signer("ada", []string{"quality"}, Key{Key: public("ada"), Revoked: day}))
	x.Prev, y.Prev = heads, heads
	hx, hy := b.on(5, "ada", x), b.on(5, "cy", y)
	b.wants(hx, "", "revoked")
	b.wants(hy, "", "revoked")
}

func TestKeyBelongsToOne(t *testing.T) {
	b := founded(t)
	b.wants(b.add("ada", approve("quality", signer("cy", []string{"qa"}, Key{Key: public("bob")}))), "", "one signer and one use")
	both := signer("cy", []string{"qa"})
	both.Signer.CommitKeys = []Key{{Key: public("cy")}}
	b.wants(b.add("ada", approve("quality", both)), "", "one signer and one use")
	b.wants(b.add("ada", approve("quality", signer("cy", []string{"qa"}), signer("di", []string{"qa"}, Key{Key: public("cy")}))), "", "one signer and one use")
	b.wants(b.add("ada", approve("quality", signer("bob", []string{"qa", "lab"}))), "", "")
}

func TestWithdrawal(t *testing.T) {
	b := founded(t)
	two := b.add("bob", approve("qa", item("r1", "x"), item("r2", "x")))
	heads := b.read().Heads()
	w := Entry{Role: "qa", Meaning: "approved", Withdraws: two, Items: []Item{item("r1", "x")}}
	// B7: withdrawn on one branch, approved again on the other.
	w.Prev = heads
	b.on(5, "bob", w)
	if got := b.signed("r1", "x"); got != "" {
		t.Errorf("withdrawn, signed by %q", got)
	}
	if got := b.signed("r2", "x"); got != "bob/qa" {
		t.Errorf("r2 signed by %q", got)
	}
	again := approve("qa", item("r1", "x"))
	again.Prev = heads
	b.on(4, "bob", again)
	if got := b.signed("r1", "x"); got != "bob/qa" {
		t.Errorf("approved again, signed by %q", got)
	}
	b.day = 6
	b.add("ada", approve("quality", signer("cy", []string{"qa"})))
	w.Prev, w.Items = nil, []Item{item("r2", "x")}
	b.wants(b.add("cy", w), "", "only its signer")
	w.Role = "quality"
	b.wants(b.add("ada", w), "", "")
	w.Items = []Item{item("r7", "x")}
	b.wants(b.add("ada", w), "", "doesn't cover")
}

func TestConfiguration(t *testing.T) {
	b := founded(t)
	conf := func(fp string, p *Policy) Entry {
		e := approve("config", Item{Configuration: fp, Files: []ConfigFile{{Path: ".component", SHA256: "00"}}})
		e.Policy = p
		return e
	}
	if b.read().Configuration() != nil {
		t.Error("approved before it was")
	}
	first := b.add("ada", conf("c1", policy))
	if r := b.read().Configuration(); r == nil || r.Hash != first {
		t.Error("not approved")
	}
	// Bob can't name his own role and approve that.
	mine := &Policy{ApprovedBy: RoleMeaning{"qa", "approved"}, ConfigurationApprovedBy: RoleMeaning{"qa", "approved"}}
	e := conf("c2", mine)
	e.Role = "qa"
	b.wants(b.add("bob", e), "", "approved in the role config")
	if p := b.read().Policy; p != *policy {
		t.Errorf("policy %v", p)
	}
	// An approved change counts for what follows, and its withdrawal
	// brings the earlier back.
	moved := b.add("ada", conf("c3", mine))
	b.wants(b.add("bob", e), "", "")
	b.wants(b.add("ada", conf("c4", policy)), "", "approved in the role qa")
	w := conf("c3", nil)
	w.Withdraws = moved
	b.wants(b.add("ada", w), "", "")
	if r := b.read(); r.Policy != *mine { // Bob's own approval, made while it stood
		t.Errorf("policy %v", r.Policy)
	}
}

// The parallel-branch cases that are the ledger's (PLAN.md, B1–B14).
func TestParallelBranches(t *testing.T) {
	b := founded(t)
	heads := b.read().Heads()
	from := func(e Entry) Entry { e.Prev = heads; return e }
	x := b.on(3, "bob", from(approve("qa", item("r1", "x"))))
	y := b.on(3, "bob", from(approve("qa", item("r2", "x"))))
	b.wants(x, "", "")
	b.wants(y, "", "")
	if got := b.read().Heads(); !slices.Equal(got, slices.Sorted(slices.Values([]string{x, y}))) { // B6
		t.Errorf("heads %v", got)
	}

	// B9: approved on one branch, signing on the other.
	early, late := b.on(3, "cy", from(approve("qa", item("r3", "x")))), b.on(5, "cy", from(approve("qa", item("r3", "y"))))
	b.wants(late, "", "was not an approved signer")
	b.on(4, "ada", from(approve("quality", signer("cy", []string{"qa"}))))
	b.wants(early, "", "was not an approved signer")
	b.wants(late, "", "")

	// B10: a role taken on one branch, used afterwards on the other.
	b.on(6, "ada", from(approve("quality", signer("cy", []string{}))))
	b.wants(late, "", "")
	b.wants(b.on(7, "cy", from(approve("qa", item("r4", "x")))), "", "did not hold the role")
}

func TestFounding(t *testing.T) {
	b := newBook(t)
	b.wants(b.add("ada", approve("quality", item("r1", "x"))), "", "a founding entry records its policy")
	b = founded(t)
	e := approve("quality", signer("eve", []string{"quality", "config"}))
	e.Policy, e.Prev = policy, []string{}
	b.wants(b.add("eve", e), "starts a second ledger", "")
	b.wants(b.add("bob", approve("qa", item("r1", "x"))), "", "")
	// Removing a signer takes everything they hold.
	b.add("ada", approve("quality", Item{Identity: "bob", ID: "PER-bob", Type: "Person", Fingerprint: Removed}))
	b.wants(b.add("bob", approve("qa", item("r1", "x"))), "", "not an approved key")
}

func TestKeyFile(t *testing.T) {
	file, pub, err := NewKey([]byte("correct horse"))
	if err != nil {
		t.Fatal(err)
	}
	k, err := OpenKey(file, []byte("correct horse"))
	if err != nil || PublicKey(k.Public().(ed25519.PublicKey)) != pub {
		t.Fatalf("opened %v, %v", k, err)
	}
	if _, err := OpenKey(file, []byte("wrong")); !errors.Is(err, ErrPassphrase) {
		t.Errorf("wrong passphrase: %v", err)
	}
	if bytes.Contains(file, k.Seed()) {
		t.Error("the file holds the seed")
	}
}

func TestCanonical(t *testing.T) {
	got, err := canonical(map[string]any{"b": []any{1, true}, "a": "é<\"\\\n"})
	if want := `{"a":"é<\"\\\u000a","b":[1,true]}`; err != nil || string(got) != want {
		t.Errorf("got %s, %v; want %s", got, err, want)
	}
}
