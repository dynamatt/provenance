package signing_test

import (
	"cmp"
	"crypto/ed25519"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/export"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/signing"
	"github.com/dynamatt/provenance/internal/timestamp/timestamptest"
	"github.com/dynamatt/provenance/internal/validate"
)

type files = map[string]string

// project is a repository whose commits and signatures a test makes, each
// at a time it chooses.
type project struct {
	t    *testing.T
	r    *historytest.Repo
	tsa  *timestamptest.Authority
	head string
	tree files
	day  time.Time
	// with signs the commits; author, when set, wrote them.
	with   commitsigtest.Signer
	author string
	// left are what the last signature left out.
	left []string
	// skipped are those the schema's signs: left out of it.
	skipped []string
}

func key(name string) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed([]byte((name + strings.Repeat(".", 32))[:32]))
}

func public(name string) string {
	return ledger.PublicKey(key(name).Public().(ed25519.PublicKey))
}

func person(t *testing.T, id, name string, roles string, extra ...string) string {
	return fmt.Sprintf("---\nid: %s\ntype: Person\nname: %s\nroles: [%s]\napproval_keys:\n  - key: %s\ncommit_keys:\n  - key: %s\n%s---\n",
		id, name, roles, public(name), commitsigtest.SSH(t, name).Public, strings.Join(extra, ""))
}

const statusFormula = `IF(COUNTUNIQUE(signatures[meaning = "approved", role = "engineering"].signer) >= 1, "approved", "draft")`

func newProject(t *testing.T) *project {
	t.Helper()
	tsa, err := timestamptest.New()
	if err != nil {
		t.Fatal(err)
	}
	p := &project{t: t, r: historytest.New(t), tsa: tsa, day: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	p.tree = files{
		".component":                 "code: TEST\nname: Test\ntimestamp:\n  url: http://127.0.0.1/\n  roots: |\n    " + strings.ReplaceAll(strings.TrimSpace(tsa.PEM), "\n", "\n    ") + "\n",
		"schema/enums/Role.yaml":     "enum: Role\nvalues: [quality, configuration, engineering, none]\n",
		"schema/enums/Meaning.yaml":  "enum: Meaning\nvalues: [approved, reviewed]\n",
		"schema/records/KeyRow.yaml": "record: KeyRow\nfields:\n  - {name: key, type: text, required: true}\n  - {name: revoked_from, type: date}\n",
		"schema/Person.yaml": `type: Person
id_prefix: PER
signer:
  approval_keys: {field: approval_keys, key: key, revoked: revoked_from}
  commit_keys: {field: commit_keys, key: key, revoked: revoked_from}
  roles: roles
  meanings: Meaning
  approved_by: {role: quality, meaning: approved}
  configuration_approved_by: {role: configuration, meaning: approved}
fields:
  - {name: name, type: string, title: true}
  - {name: roles, type: list, of: Role}
  - {name: approval_keys, type: list, of: KeyRow}
  - {name: commit_keys, type: list, of: KeyRow}
`,
		"schema/Requirement.yaml": "type: Requirement\nid_prefix: REQ\nfields:\n  - {name: title, type: string, title: true}\n  - {name: note, type: string}\n  - {name: status, type: calculated, formula: '" + statusFormula + "'}\n",
		"schema/Document.yaml":    "type: Document\nid_prefix: DOC\nfields:\n  - {name: title, type: string, title: true}\n  - {name: status, type: calculated, formula: '" + statusFormula + "'}\n",
		"PER/pa.md":               person(t, "PER-0001", "ann", "quality, configuration, engineering"),
		"PER/pb.md":               person(t, "PER-0002", "bob", "engineering"),
		"REQ/ra.md":               "---\nid: REQ-0001\ntype: Requirement\ntitle: One\nnote: first\n---\n",
		"REQ/rb.md":               "---\nid: REQ-0002\ntype: Requirement\ntitle: Two\n---\n",
	}
	p.commit("start")
	return p
}

func (p *project) sig(name string) historytest.Signature {
	return historytest.Signature{Name: name, When: p.day}
}

// commit commits p.tree on p.head.
func (p *project) commit(msg string, parents ...string) string {
	p.t.Helper()
	p.day = p.day.Add(time.Hour)
	if parents == nil && p.head != "" {
		parents = []string{p.head}
	}
	p.head = p.r.Commit(historytest.Commit{Message: msg, Author: p.sig(cmp.Or(p.author, "ann")), Parents: parents, Files: p.tree, Sign: p.with.Sign})
	return p.head
}

func (p *project) edit(more files) string {
	p.t.Helper()
	for f, s := range more {
		if s == "" {
			delete(p.tree, f)
		} else {
			p.tree[f] = s
		}
	}
	return p.commit("edit")
}

func (p *project) repo() *repo.Repo {
	p.t.Helper()
	rp, err := repo.Open(p.r.Dir)
	if err != nil {
		p.t.Fatal(err)
	}
	return rp
}

func (p *project) load() *load.Result {
	p.t.Helper()
	res, err := load.Load(p.repo())
	if err != nil {
		p.t.Fatal(err)
	}
	return res
}

func (p *project) try(who string, req signing.Request) (path, review string, err error) {
	p.t.Helper()
	h, err := history.Open(p.r.Dir)
	if err != nil {
		p.t.Fatal(err)
	}
	defer h.Close()
	sp, err := signing.Open(p.repo(), h)
	if err != nil {
		return "", "", err
	}
	e, err := sp.Prepare(req, public(who))
	if err != nil {
		return "", "", err
	}
	p.skipped = sp.Skipped
	var b strings.Builder
	if err := sp.Review(&b, e); err != nil {
		p.t.Fatal(err)
	}
	p.day = p.day.Add(time.Hour)
	path, data, left, err := sp.Seal(e, key(who), func(imprint []byte) ([]byte, error) { return p.tsa.Token(imprint, p.day, nil) }, req.ChangedSince != "")
	p.left = left
	if err != nil {
		return "", b.String(), err
	}
	p.tree[path] = string(data)
	p.commit("sign")
	return path, b.String(), nil
}

// sign signs and commits the entry, returning its hash.
func (p *project) sign(who string, req signing.Request) string {
	p.t.Helper()
	path, _, err := p.try(who, req)
	if err != nil {
		p.t.Fatal(err)
	}
	return strings.TrimSuffix(strings.TrimPrefix(path, ledger.Dir+"/"), ".json")
}

func approve(role string, ids ...string) signing.Request {
	return signing.Request{Entities: ids, Meaning: "approved", Role: role}
}

// start founds the ledger, approves the configuration and bob.
func start(t *testing.T) *project {
	t.Helper()
	p := newProject(t)
	p.sign("ann", approve("quality", "PER-0001"))
	p.sign("ann", signing.Request{Configuration: true})
	p.sign("ann", approve("quality", "PER-0002"))
	return p
}

func (p *project) status(id, want string) {
	p.t.Helper()
	v := p.load().Graph.Entity(id).Field("status")
	if v.Str != want {
		p.t.Errorf("%s is %q %s, want %s", id, v.Str, v.Problem, want)
	}
}

// problems are validate's violations, each "rule path message".
func (p *project) problems() []string {
	p.t.Helper()
	r, err := validate.Run(p.repo(), export.NewRegistry())
	if err != nil {
		p.t.Fatal(err)
	}
	var out []string
	for _, v := range r.Violations {
		if v.Rule != "schema/unused-type" && v.Rule != "content/format" {
			out = append(out, strings.TrimSpace(v.Rule+" "+v.Path+v.Commit+" "+v.Message))
		}
	}
	return out
}

func (p *project) clean() {
	p.t.Helper()
	if got := p.problems(); len(got) > 0 {
		p.t.Errorf("not clean: %s", strings.Join(got, "\n"))
	}
}

func (p *project) refused(who string, req signing.Request, want string) {
	p.t.Helper()
	_, _, err := p.try(who, req)
	var r *signing.Refusal
	if !errors.As(err, &r) || !strings.Contains(err.Error(), want) {
		p.t.Errorf("err = %v, want a refusal with %q", err, want)
	}
}

func TestSignAndEdit(t *testing.T) {
	p := newProject(t)
	p.clean()
	p.refused("ann", approve("engineering", "REQ-0001"), "the first signature approves its own signer: provenance sign PER-0001 --meaning approved --role quality")
	p.refused("bob", approve("quality", "PER-0002"), "does not hold the role quality")
	p.sign("ann", approve("quality", "PER-0001"))
	if got := p.problems(); len(got) != 1 || !strings.Contains(got[0], "signature/configuration-unapproved .component") {
		t.Errorf("got %q", got)
	}
	p.refused("bob", approve("engineering", "REQ-0001"), "is not an approved signer yet")
	p.sign("ann", signing.Request{Configuration: true})
	p.clean()
	p.sign("ann", approve("quality", "PER-0002"))
	p.status("REQ-0001", "draft")
	p.sign("bob", approve("engineering", "REQ-0001"))
	p.status("REQ-0001", "approved")
	p.status("REQ-0002", "draft")
	p.refused("bob", approve("quality", "PER-0002"), "does not hold the role quality")

	// A rename and a reformat leave it signed, an edit doesn't.
	p.edit(files{"REQ/ra.md": "---\nid: REQ-0009\ntype: Requirement\nnote: 'first'\ntitle: One\n---\n"})
	p.status("REQ-0009", "approved")
	p.edit(files{"REQ/ra.md": "---\nid: REQ-0009\ntype: Requirement\ntitle: One\nnote: second\n---\n"})
	p.status("REQ-0009", "draft")
	_, review, err := p.try("bob", approve("engineering", "REQ-0009"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"bob (PER-0002) signs 1 item", "changed since bob signed it as approved on 2026-01-0", "note: first → second"} {
		if !strings.Contains(review, want) {
			t.Errorf("review has no %q:\n%s", want, review)
		}
	}
	p.clean()
}

func TestSignRefusals(t *testing.T) {
	p := start(t)
	p.refused("eve", approve("engineering", "REQ-0001"), "no committed Person has the approval key")
	p.refused("ann", approve("engineering", "REQ-0099"), "no entity REQ-0099")
	work := maps.Clone(p.tree)
	work["REQ/ra.md"] = strings.Replace(work["REQ/ra.md"], "One", "Uno", 1)
	p.r.Write(work)
	p.refused("ann", approve("engineering", "REQ-0001"), "uncommitted changes")
	work = maps.Clone(p.tree)
	work["rules/x.yaml"] = "severity: error\nmessage: x\nfrom: Requirement\nwhere: {field: title, operator: missing}\n"
	p.r.Write(work)
	p.refused("ann", signing.Request{Configuration: true}, "uncommitted changes (rules/x.yaml)")
	// Another entity's edit is in nobody's way.
	work = maps.Clone(p.tree)
	work["REQ/rb.md"] = strings.Replace(work["REQ/rb.md"], "Two", "Due", 1)
	p.r.Write(work)
	p.sign("ann", approve("engineering", "REQ-0001"))
}

func TestConfiguration(t *testing.T) {
	p := start(t)
	p.clean()
	// Loosening the formula makes REQ-0001 look approved: it is reported.
	loose := strings.Replace(p.tree["schema/Requirement.yaml"], ">= 1", ">= 0", 1)
	p.edit(files{"schema/Requirement.yaml": loose, "rules/new.yaml": "severity: error\nmessage: m\nfrom: Requirement\nwhere: {field: title, operator: missing}\n"})
	p.status("REQ-0001", "approved")
	got := strings.Join(p.problems(), "\n")
	for _, want := range []string{"signature/configuration-unapproved rules/new.yaml added since", "signature/configuration-unapproved schema/Requirement.yaml changed since the configuration was approved on 2026-01-01 by ann"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	// Naming one's own role in the schema approves nothing: the ledger
	// says who approves.
	p.edit(files{"schema/Person.yaml": strings.Replace(p.tree["schema/Person.yaml"], "configuration_approved_by: {role: configuration", "configuration_approved_by: {role: engineering", 1)})
	p.refused("bob", signing.Request{Configuration: true, Role: "engineering", Meaning: "approved"}, "in the role configuration")
	p.refused("bob", signing.Request{Configuration: true}, "does not hold the role configuration")
	_, review, err := p.try("ann", signing.Request{Configuration: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rules/new.yaml  added", "+   configuration_approved_by: {role: engineering", "-   configuration_approved_by: {role: configuration"} {
		if !strings.Contains(review, want) {
			t.Errorf("review has no %q:\n%s", want, review)
		}
	}
	p.clean()
	// Once approved, the new role approves the next.
	p.edit(files{"rules/new.yaml": ""})
	p.sign("bob", signing.Request{Configuration: true})
	p.clean()
}

func TestManyRemovalsAndWithdrawal(t *testing.T) {
	p := start(t)
	from := p.head
	p.sign("bob", approve("engineering", "PER-0001", "PER-0002", "REQ-0001", "REQ-0002"))
	p.status("REQ-0001", "approved")
	p.status("REQ-0002", "approved")
	p.edit(files{"REQ/ra.md": strings.Replace(p.tree["REQ/ra.md"], "One", "Uno", 1), "REQ/rb.md": ""})
	p.status("REQ-0001", "draft")

	rule := files{"rules/removal-signed.yaml": "severity: error\nmessage: removed without approval\nfrom: removed\nwhere: {field: signatures, where: {field: role, operator: equals, value: quality}, aggregation: {type: count}, operator: less_than, value: 1}\n"}
	p.edit(rule)
	p.sign("ann", signing.Request{Configuration: true})
	if got := strings.Join(p.problems(), "\n"); !strings.Contains(got, "removal-signed .signatures/") {
		t.Errorf("the removal isn't reported: %s", got)
	}
	h := p.sign("ann", signing.Request{ChangedSince: from, Meaning: "approved", Role: "quality"})
	res := p.load()
	for _, r := range res.Ledger.Records {
		if r.Hash == h {
			if n := len(r.Entry.Items); n != 2 || r.Entry.Items[1].Fingerprint != ledger.Removed {
				t.Errorf("items = %+v", r.Entry.Items)
			}
		}
	}
	p.clean()

	h = p.sign("bob", approve("engineering", "REQ-0001"))
	p.status("REQ-0001", "approved")
	p.refused("bob", signing.Request{Withdraw: h[:10], Entities: []string{"PER-0001"}}, "doesn't cover PER-0001")
	p.sign("bob", signing.Request{Withdraw: h[:10]})
	p.status("REQ-0001", "draft")
	p.clean()
}

// A document whose query finds approved requirements changes as they are
// approved; one that finds itself can't be signed.
func TestQueriesOverStatus(t *testing.T) {
	p := start(t)
	from := p.head
	doc := func(id, from string) string {
		return "---\nid: " + id + "\ntype: Document\ntitle: Approved\n---\n```query\nfrom: " + from + "\nwhere: {field: status, operator: equals, value: approved}\nrender: id\n```\n"
	}
	p.edit(files{"DOC/da.md": doc("DOC-0001", "Requirement"), "DOC/db.md": doc("DOC-0002", "Document")})
	p.sign("bob", approve("engineering", "DOC-0001"))
	p.status("DOC-0001", "approved")
	p.sign("bob", approve("engineering", "REQ-0001"))
	p.status("REQ-0001", "approved")
	p.status("DOC-0001", "draft")
	p.sign("bob", approve("engineering", "DOC-0001"))
	p.status("DOC-0001", "approved")
	p.refused("bob", approve("engineering", "DOC-0002"), "signing DOC-0002 changes what it shows")

	// Signing both a requirement and the document listing it changes the
	// document: named, it is refused; in a set, it is left for afterwards.
	p.refused("bob", approve("engineering", "REQ-0002", "DOC-0001"), "signing the rest changes what DOC-0001 shows")
	p.sign("bob", signing.Request{Entities: []string{"REQ-0002"}, ChangedSince: from, Meaning: "approved", Role: "engineering"})
	if !slices.Equal(p.left, []string{"DOC-0001", "DOC-0002"}) {
		t.Errorf("left out %q", p.left)
	}
	p.status("REQ-0002", "approved")
	p.status("DOC-0001", "draft")
	p.sign("bob", approve("engineering", "DOC-0001"))
	p.status("DOC-0001", "approved")
}

// signs: in the schema holds a role to what it signs, and its where: to what
// still needs a signature (DES-0039).
func TestSigns(t *testing.T) {
	p := start(t)
	person := p.tree["schema/Person.yaml"]
	with := func(rows string) files {
		return files{"schema/Person.yaml": strings.Replace(person, "fields:\n", "  signs:\n"+rows+"fields:\n", 1)}
	}
	quality := "    - {role: quality, meaning: approved, from: any}\n"
	unsigned := `    - role: engineering
      meaning: approved
      from: Requirement
      where:
        field: signatures
        where:
          - {field: role, operator: equals, value: engineering}
          - {field: commit_in_history, operator: equals, value: true}
        aggregation: {type: count}
        operator: less_than
        value: 1
`
	from := p.head
	p.edit(with(quality + unsigned))
	p.sign("ann", signing.Request{Configuration: true})
	p.clean()
	p.edit(files{"DOC/da.md": "---\nid: DOC-0001\ntype: Document\ntitle: D\n---\n"})
	p.refused("bob", approve("engineering", "DOC-0001"), "DOC-0001: the role engineering doesn't sign Document as approved")
	p.refused("bob", signing.Request{Entities: []string{"REQ-0001"}, Meaning: "reviewed", Role: "engineering"}, "doesn't sign Requirement as reviewed")
	before := p.head
	signed := p.sign("bob", approve("engineering", "REQ-0001"))
	p.refused("bob", approve("engineering", "REQ-0001"), "REQ-0001: it needs no signature as approved in the role engineering now: bob signed it as approved on 2026-01-0")
	p.sign("ann", approve("quality", "REQ-0001")) // another role

	// What changed is signed, and what it may not sign is left out.
	p.edit(files{"REQ/rb.md": strings.Replace(p.tree["REQ/rb.md"], "Two", "Due", 1), "REQ/ra.md": strings.Replace(p.tree["REQ/ra.md"], "One", "Uno", 1)})
	p.sign("bob", approve("engineering", "REQ-0001"))
	h := p.sign("bob", signing.Request{ChangedSince: from, Meaning: "approved", Role: "engineering"})
	for _, r := range p.load().Ledger.Records {
		if r.Hash == h && (len(r.Entry.Items) != 1 || r.Entry.Items[0].ID != "REQ-0002") {
			t.Errorf("signed %+v", r.Entry.Items)
		}
	}
	if got := strings.Join(p.skipped, "\n"); !strings.Contains(got, "DOC-0001: the role engineering doesn't sign") || !strings.Contains(got, "REQ-0001: it needs no signature") {
		t.Errorf("left out %q", got)
	}
	p.refused("bob", signing.Request{ChangedSince: from, Meaning: "approved", Role: "engineering"}, "nothing to sign: ")

	// Withdrawn, or made on a commit that is gone, it can be signed again.
	p.sign("bob", signing.Request{Withdraw: h})
	p.sign("bob", approve("engineering", "REQ-0002"))
	_ = signed
	p.commit("squashed", before)
	p.sign("bob", approve("engineering", "REQ-0002"))

	// A removal is judged by its type.
	p.edit(files{"REQ/rb.md": "", "DOC/da.md": ""})
	p.sign("bob", signing.Request{Removed: []string{"REQ-0002"}, Meaning: "approved", Role: "engineering"})

	// A query that can't run is reported, and nothing is signed.
	for rows, want := range map[string]string{
		quality + "    - {role: engineering, meaning: approved, from: Nothing}\n":                                                `unknown type "Nothing"`,
		quality + "    - {role: engineering, meaning: approved, from: Document, where: {field: nope, operator: missing}}\n":      "nope",
		"    - {role: engineering, meaning: approved, from: any}\n    - {role: quality, meaning: approved, from: Requirement}\n": "no row lets the role quality sign Person as approved",
	} {
		p.edit(with(rows))
		if got := strings.Join(p.problems(), "\n"); !strings.Contains(got, "schema/signs schema/Person.yaml") || !strings.Contains(got, want) {
			t.Errorf("no schema/signs with %q in %s", want, got)
		}
		p.refused("ann", approve("engineering", "REQ-0001"), want)
	}
}

func TestTampering(t *testing.T) {
	p := start(t)
	first := p.sign("bob", approve("engineering", "REQ-0001"))
	p.sign("bob", approve("engineering", "REQ-0002"))
	path := ledger.Dir + "/" + first + ".json"
	was := p.tree[path]
	p.edit(files{path: ""})
	if got := strings.Join(p.problems(), "\n"); !strings.Contains(got, "is missing: an entry was deleted") {
		t.Errorf("a deleted entry isn't reported: %s", got)
	}
	p.status("REQ-0002", "draft")
	p.edit(files{path: strings.Replace(was, "engineering", "configuration", 1)})
	if got := strings.Join(p.problems(), "\n"); !strings.Contains(got, "its name is not the hash of its content") {
		t.Errorf("an edited entry isn't reported: %s", got)
	}
}

// The parallel-branch cases of the plan, B1 to B14, each merged by hand
// as git merges them.
func TestParallelBranches(t *testing.T) {
	req := func(id, title, note string) string {
		return fmt.Sprintf("---\nid: %s\ntype: Requirement\ntitle: %s\nnote: %s\n---\n", id, title, note)
	}
	// both runs left and right from one commit and merges their trees; on
	// a file both changed, conflict's.
	both := func(t *testing.T, p *project, left, right func(), conflict files) {
		t.Helper()
		base, from := maps.Clone(p.tree), p.head
		left()
		l, lt := p.head, maps.Clone(p.tree)
		p.tree, p.head = maps.Clone(base), from
		p.r.Head(from)
		right()
		r, rt := p.head, p.tree
		merged := files{}
		for _, side := range []files{lt, rt} {
			for f := range side {
				a, b, o := lt[f], rt[f], base[f]
				switch {
				case a == b || b == o:
					merged[f] = a
				case a == o:
					merged[f] = b
				default:
					c, ok := conflict[f]
					if !ok {
						t.Fatalf("%s conflicts", f)
					}
					merged[f] = c
				}
				if merged[f] == "" {
					delete(merged, f)
				}
			}
		}
		p.tree = merged
		p.commit("merge", l, r)
	}
	eng := func(p *project, who string, ids ...string) func() {
		return func() { p.sign(who, approve("engineering", ids...)) }
	}
	seq := func(fs ...func()) func() {
		return func() {
			for _, f := range fs {
				f()
			}
		}
	}
	edit := func(p *project, f files) func() { return func() { p.edit(f) } }

	t.Run("B1", func(t *testing.T) {
		p := start(t)
		both(t, p, seq(edit(p, files{"REQ/ra.md": req("REQ-0001", "Uno", "x")}), eng(p, "bob", "REQ-0001")),
			seq(edit(p, files{"REQ/rb.md": req("REQ-0002", "Due", "x")}), eng(p, "ann", "REQ-0002")), nil)
		p.status("REQ-0001", "approved")
		p.status("REQ-0002", "approved")
	})
	t.Run("B2", func(t *testing.T) {
		p := start(t)
		both(t, p, eng(p, "bob", "REQ-0001"), eng(p, "ann", "REQ-0001"), nil)
		if n := len(p.load().Graph.Signatures(p.load().Graph.Entity("REQ-0001"))); n != 2 {
			t.Errorf("%d signatures", n)
		}
		both(t, p, eng(p, "bob", "REQ-0002"), eng(p, "bob", "REQ-0002"), nil)
		if n := len(p.load().Graph.Signatures(p.load().Graph.Entity("REQ-0002"))); n != 1 {
			t.Errorf("one signer twice gives %d signatures", n)
		}
	})
	t.Run("B3", func(t *testing.T) {
		p := start(t)
		both(t, p, eng(p, "bob", "REQ-0001"), edit(p, files{"REQ/ra.md": req("REQ-0001", "Uno", "first")}), nil)
		p.status("REQ-0001", "draft")
	})
	t.Run("B4 and B5", func(t *testing.T) {
		p := start(t)
		one, two := req("REQ-0001", "Uno", "first"), req("REQ-0001", "One", "second")
		sides := func(merged string) *project {
			both(t, p, seq(edit(p, files{"REQ/ra.md": one}), eng(p, "bob", "REQ-0001")),
				seq(edit(p, files{"REQ/ra.md": two}), eng(p, "ann", "REQ-0001")), files{"REQ/ra.md": merged})
			return p
		}
		sides(req("REQ-0001", "Uno", "second")).status("REQ-0001", "draft")
		p = start(t)
		sides(two).status("REQ-0001", "approved")
	})
	t.Run("B6", func(t *testing.T) {
		p := start(t)
		both(t, p, eng(p, "bob", "REQ-0001"), eng(p, "ann", "REQ-0002"), nil)
		h := p.sign("ann", approve("engineering", "REQ-0001"))
		for _, r := range p.load().Ledger.Records {
			if r.Hash == h && len(r.Entry.Prev) != 2 {
				t.Errorf("prev = %q", r.Entry.Prev)
			}
		}
		p.clean()
	})
	t.Run("B7", func(t *testing.T) {
		p := start(t)
		h := p.sign("bob", approve("engineering", "REQ-0001"))
		both(t, p, func() { p.sign("bob", signing.Request{Withdraw: h}) }, eng(p, "bob", "REQ-0001"), nil)
		p.status("REQ-0001", "approved")
	})
	t.Run("B8", func(t *testing.T) {
		p := start(t)
		p.edit(files{"DOC/da.md": "---\nid: DOC-0001\ntype: Document\ntitle: All\n---\n```query\nfrom: Requirement\nrender: id\n```\n"})
		both(t, p, eng(p, "bob", "DOC-0001"), edit(p, files{"REQ/rc.md": req("REQ-0003", "Three", "x")}), nil)
		p.status("DOC-0001", "draft")
	})
	t.Run("B9", func(t *testing.T) {
		p := start(t)
		p.edit(files{"PER/pc.md": person(t, "PER-0003", "cat", "engineering")})
		// cat signs on a branch where nobody approved them: sign refuses,
		// and an entry made regardless isn't counted there.
		both(t, p, func() { p.sign("ann", approve("quality", "PER-0003")) }, func() {
			p.refused("cat", approve("engineering", "REQ-0001"), "not an approved signer yet")
			p.force("cat", "engineering", "REQ-0001")
			p.status("REQ-0001", "draft")
		}, nil)
		p.status("REQ-0001", "approved")
	})
	t.Run("B10", func(t *testing.T) {
		p := start(t)
		both(t, p, seq(edit(p, files{"PER/pb.md": person(t, "PER-0002", "bob", "none")}), func() { p.sign("ann", approve("quality", "PER-0002")) }),
			eng(p, "bob", "REQ-0001"), nil)
		p.status("REQ-0001", "draft")
	})
	t.Run("B11 and B12", func(t *testing.T) {
		p := start(t)
		rule := func(n string) files {
			return files{"rules/" + n + ".yaml": "severity: warning\nmessage: m\nfrom: Requirement\nwhere: {field: title, operator: missing}\n"}
		}
		config := func() { p.sign("ann", signing.Request{Configuration: true}) }
		both(t, p, seq(edit(p, rule("a")), config), eng(p, "bob", "REQ-0001"), nil)
		p.status("REQ-0001", "approved")
		p.clean()
		both(t, p, seq(edit(p, rule("b")), config), seq(edit(p, rule("c")), config), nil)
		if got := p.problems(); len(got) != 1 || !strings.Contains(got[0], "configuration-unapproved") {
			t.Errorf("got %q", got)
		}
		config()
		p.clean()
	})
	t.Run("B13", func(t *testing.T) {
		for _, kept := range []string{"", req("REQ-0001", "Uno", "x")} {
			p := start(t)
			p.sign("bob", approve("engineering", "REQ-0001"))
			both(t, p, seq(edit(p, files{"REQ/ra.md": ""}), func() {
				p.sign("ann", signing.Request{Removed: []string{"REQ-0001"}, Meaning: "approved", Role: "quality"})
			}), edit(p, files{"REQ/ra.md": req("REQ-0001", "Uno", "x")}), files{"REQ/ra.md": kept})
			if kept != "" {
				p.status("REQ-0001", "draft")
			}
			ds := p.load().Ledger.Signatures(entity.Identity("REQ/ra.md", "REQ-0001"), ledger.Removed)
			if len(ds) != 1 {
				t.Errorf("%d removals", len(ds))
			}
		}
	})
	t.Run("B14", func(t *testing.T) {
		p := start(t)
		both(t, p, eng(p, "bob", "REQ-0001", "REQ-0002"), edit(p, files{"REQ/ra.md": req("REQ-0001", "Uno", "x")}), nil)
		p.status("REQ-0001", "draft")
		p.status("REQ-0002", "approved")
	})
}

// force makes an entry sign would refuse.
func (p *project) force(who, role, id string) {
	p.t.Helper()
	res := p.load()
	e, s := res.Graph.Entity(id), res.Graph.Entity(map[string]string{"cat": "PER-0003"}[who])
	fp, err := res.Fingerprint(e)
	if err != nil {
		p.t.Fatal(err)
	}
	p.day = p.day.Add(time.Hour)
	name, data, err := ledger.Seal(ledger.Entry{Component: "TEST", Commit: p.head, Meaning: "approved", Role: role, Prev: res.Ledger.Heads(),
		Signer: ledger.Signer{Identity: s.Identity(), ID: s.ID, Name: s.Title()},
		Items:  []ledger.Item{{Identity: e.Identity(), ID: e.ID, Type: e.Type, Fingerprint: fp}}}, key(who),
		func(imprint []byte) ([]byte, error) { return p.tsa.Token(imprint, p.day, nil) })
	if err != nil {
		p.t.Fatal(err)
	}
	p.tree[ledger.Dir+"/"+name] = string(data)
	p.commit("force")
}
