package signing_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
	"github.com/dynamatt/provenance/internal/export/website"
	"github.com/dynamatt/provenance/internal/signing"
	"github.com/dynamatt/provenance/starters"
)

// rules are the rules p's violations break, sorted, each once.
func (p *project) rules() []string {
	p.t.Helper()
	var out []string
	for _, v := range p.problems() {
		rule, _, _ := strings.Cut(v, " ")
		out = append(out, rule)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (p *project) wantRules(want ...string) {
	p.t.Helper()
	if got := p.rules(); !slices.Equal(got, want) {
		p.t.Errorf("rules broken: %q, want %q", got, want)
	}
}

// The starter's rules hold a project to signing, from its first signature
// to a history rewritten after one; and its site shows who signed.
func TestStarter(t *testing.T) {
	p := newProject(t)
	stamp := p.tree[".component"][strings.Index(p.tree[".component"], "timestamp:"):]
	p.tree = files{}
	fs, err := starters.Files(starters.Default, starters.Values{Code: "TEST", Name: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		p.tree[f.Path] = string(f.Data)
	}
	p.head = ""
	p.commit("starter")
	p.clean()

	req, per := "REQ/94ecbf050a9c.md", "PER/922f774a096e.md"
	p.edit(files{".component": p.tree[".component"] + stamp, per: strings.TrimSuffix(p.tree[per], "---\n") + "approval_keys:\n  - key: " + public("ann") + "\ncommit_keys:\n  - key: " + commitsigtest.SSH(t, "ann").Public + "\n---\n"})
	p.sign("ann", approve("quality", "PER-0001"))
	p.with = commitsigtest.SSH(t, "ann")
	p.edit(files{".component": p.tree[".component"] + "signed_history_after: [" + p.head + "]\n"})
	p.wantRules("signature/configuration-unapproved")
	p.sign("ann", signing.Request{Configuration: true})
	p.clean()

	// Approved is signed, and an edit needs signing again.
	p.edit(files{req: strings.Replace(p.tree[req], "status: draft", "status: approved", 1)})
	p.wantRules("approval-signed")
	p.sign("ann", approve("quality", "REQ-0001"))
	p.clean()
	site := p.site()
	page := site["entities/REQ-0001.html"]
	for _, want := range []string{"<h2>Signatures</h2>", "<td>Example: Alex Lee</td><td>approved</td><td>quality</td><td>2026-01-0", " UTC</td>", "signatures founded by Example: Alex Lee (PER-0001) in entry <code>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %q", want)
		}
	}
	if !strings.Contains(page, "last changed in <code>"+p.head[:7]) {
		t.Errorf("signing REQ-0001 at %s is not the last change to its page:\n%s", p.head, page[strings.Index(page, "<details"):])
	}
	if strings.Contains(site["entities/DES-0001.html"], "<h2>Signatures</h2>") || !strings.Contains(site["index.html"], "signatures founded by") {
		t.Error("an unsigned entity's page shows signatures, or the index doesn't name the founding entry")
	}
	p.refused("ann", approve("quality", "REQ-0001"), "it needs no signature as approved in the role quality now")
	was := p.tree[req]
	p.edit(files{req: was + "\nMore.\n"})
	p.wantRules("approval-signed")
	p.edit(files{req: was})
	p.clean()

	// A commit nobody signed.
	p.with = commitsigtest.Signer{}
	good := p.head
	p.commit("unsigned")
	p.wantRules("commit-signed")
	p.head, p.with = good, commitsigtest.SSH(t, "ann")

	// A squash after signing, the content the same.
	p.edit(files{"DES/4cee2daa36db.md": strings.Replace(p.tree["DES/4cee2daa36db.md"], "status: draft", "status: approved", 1)})
	p.sign("ann", approve("quality", "DES-0001"))
	p.clean()
	p.commit("squashed", good)
	p.wantRules("signed-commit-in-history")
	p.sign("ann", approve("quality", "DES-0001"))
	p.clean()

	// A signed record removed.
	p.edit(files{"DES/4cee2daa36db.md": ""})
	if got := p.rules(); !slices.Contains(got, "removal-signed") {
		t.Errorf("rules broken: %q", got)
	}
	p.sign("ann", signing.Request{Removed: []string{"DES-0001"}, Meaning: "approved", Role: "quality"})
	if got := p.rules(); slices.Contains(got, "removal-signed") {
		t.Errorf("rules broken: %q", got)
	}
}

// site is the exported website, by path.
func (p *project) site() map[string]string {
	p.t.Helper()
	res := p.load()
	in := res.Input()
	var err error
	if in.Git, err = res.Git(); err != nil {
		p.t.Fatal(err)
	}
	fs, err := website.New().Export(in)
	if err != nil {
		p.t.Fatal(err)
	}
	out := map[string]string{}
	for f, b := range fs {
		out[f] = string(b)
	}
	return out
}
