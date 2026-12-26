package signing_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
	"github.com/dynamatt/provenance/internal/export"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/signing"
	"github.com/dynamatt/provenance/internal/validate"
)

const commitSigned = "severity: error\nmessage: not signed with an approved signer's commit key\nfrom: commits\nwhere: {field: signer, operator: missing}\n"

// signedHistory is a project whose rule wants every commit after its
// start signed, the start being where it got its signers.
func signedHistory(t *testing.T) *project {
	t.Helper()
	p := start(t)
	p.with = commitsigtest.SSH(t, "ann")
	p.edit(files{
		"rules/commit-signed.yaml": commitSigned,
		".component":               p.tree[".component"] + "signed_history_after:\n  - " + p.head + "\n",
	})
	p.sign("ann", signing.Request{Configuration: true})
	p.clean()
	return p
}

// unsigned are the commits commit-signed reports.
func (p *project) unsigned(rev string) []string {
	p.t.Helper()
	r, err := validate.RunCommitsFrom(p.repo(), export.NewRegistry(), rev)
	if err != nil {
		p.t.Fatal(err)
	}
	var out []string
	for _, v := range r.Violations {
		if v.Rule == "commit-signed" {
			out = append(out, v.Commit)
		}
	}
	return out
}

func (p *project) wantUnsigned(rev string, want ...string) {
	p.t.Helper()
	got := p.unsigned(rev)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		p.t.Errorf("reported %q, want %q", got, want)
	}
}

// Each way of bringing in commits nobody approved signed (K3): what the
// starts don't reach is checked, whatever its date and whichever parent
// leads to it.
func TestFalseHistory(t *testing.T) {
	t.Run("an unsigned commit, or one by a key nobody approved", func(t *testing.T) {
		p := signedHistory(t)
		p.with = commitsigtest.Signer{}
		a := p.edit(files{"REQ/rc.md": "---\nid: REQ-0003\ntype: Requirement\ntitle: Three\n---\n"})
		p.with = commitsigtest.SSH(t, "eve")
		b := p.edit(files{"REQ/rc.md": ""})
		p.with = commitsigtest.SSH(t, "bob")
		p.edit(files{"REQ/rc.md": "---\nid: REQ-0003\ntype: Requirement\ntitle: Three\n---\n"})
		p.wantUnsigned("", a, b)
	})
	for _, second := range []bool{false, true} {
		t.Run(fmt.Sprintf("a history of its own, merged as second parent %v", second), func(t *testing.T) {
			p := signedHistory(t)
			good, ann, day := p.head, p.with, p.day
			// Dated before the project began, with a first commit of its own.
			p.with, p.day = commitsigtest.Signer{}, day.AddDate(-5, 0, 0)
			a := p.r.Commit(commitOf(p, "false start"))
			b := p.commit("false next", a)
			p.with, p.day = ann, day
			parents := []string{b, good}
			if second {
				parents = []string{good, b}
			}
			p.commit("merge", parents...)
			p.wantUnsigned("", a, b)
		})
	}
	t.Run("forked before the start", func(t *testing.T) {
		p := newProject(t)
		root := p.head
		p.sign("ann", approve("quality", "PER-0001"))
		p.with = commitsigtest.SSH(t, "ann")
		p.edit(files{"rules/commit-signed.yaml": commitSigned, ".component": p.tree[".component"] + "signed_history_after: [" + p.head + "]\n"})
		good := p.sign("ann", signing.Request{Configuration: true})
		good = p.head
		p.with = commitsigtest.Signer{}
		a := p.commit("forked", root)
		p.with = commitsigtest.SSH(t, "ann")
		p.commit("merge", good, a)
		p.wantUnsigned("", a)
	})
	t.Run("several starts, for an import", func(t *testing.T) {
		p := signedHistory(t)
		good, ann := p.head, p.with
		p.with = commitsigtest.Signer{}
		a := p.r.Commit(commitOf(p, "imported"))
		b := p.commit("imported too", a)
		p.with = ann
		p.commit("merge", good, b)
		p.wantUnsigned("", a, b)
		p.edit(files{".component": p.tree[".component"] + "  - " + b + "\n"})
		p.wantUnsigned("")
	})
	t.Run("a start that isn't in the history", func(t *testing.T) {
		p := signedHistory(t)
		p.head = p.r.Commit(commitOf(p, "rewritten"))
		_, err := validate.Run(p.repo(), export.NewRegistry())
		if err == nil || !strings.Contains(err.Error(), "signed_history_after, is not in the history of") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestGPGCommit(t *testing.T) {
	p := start(t)
	pgp := commitsigtest.PGP(t)
	p.edit(files{"PER/pb.md": strings.Replace(p.tree["PER/pb.md"], "commit_keys:\n", "commit_keys:\n  - key: |-\n      "+strings.ReplaceAll(strings.TrimSpace(pgp.Public), "\n", "\n      ")+"\n", 1)})
	p.sign("ann", approve("quality", "PER-0002"))
	p.with = pgp
	p.edit(files{"rules/commit-signed.yaml": commitSigned, ".component": p.tree[".component"] + "signed_history_after: [" + p.head + "]\n"})
	p.wantUnsigned("")
}

// CI checks out a commit of the host's own, merging the branch into main:
// the commits read are the branch's.
func TestCommitsFrom(t *testing.T) {
	p := signedHistory(t)
	main := p.head
	branch := p.edit(files{"REQ/rc.md": "---\nid: REQ-0003\ntype: Requirement\ntitle: Three\n---\n"})
	p.with = commitsigtest.Signer{}
	merge := p.commit("Merge into main", main, branch)
	p.wantUnsigned("", merge)
	p.wantUnsigned(branch)
	if _, err := validate.RunCommitsFrom(p.repo(), export.NewRegistry(), "nowhere"); err == nil {
		t.Error("an unknown revision is accepted")
	}
}

// A revoked key's commits still pass when a sign-off made before the
// revocation shows they existed by then.
func TestRevokedKeys(t *testing.T) {
	p := signedHistory(t)
	p.with = commitsigtest.SSH(t, "bob")
	p.edit(files{"REQ/rc.md": "---\nid: REQ-0003\ntype: Requirement\ntitle: Three\n---\n"})
	p.sign("bob", approve("engineering", "REQ-0003"))
	p.with = commitsigtest.SSH(t, "ann")
	p.sign("ann", approve("engineering", "REQ-0001"))

	// The next days, with bob's keys stolen on the 4th.
	p.day = p.day.AddDate(0, 0, 4)
	p.with = commitsigtest.SSH(t, "bob")
	late := p.edit(files{"REQ/rd.md": "---\nid: REQ-0004\ntype: Requirement\ntitle: Four\n---\n"})
	p.sign("bob", approve("engineering", "REQ-0002"))
	lateSign := p.head
	p.status("REQ-0002", "approved")
	p.wantUnsigned("")

	p.day = p.day.AddDate(0, 0, 1)
	p.with = commitsigtest.SSH(t, "ann")
	bob := p.tree["PER/pb.md"]
	for _, k := range []string{public("bob"), commitsigtest.SSH(t, "bob").Public} {
		bob = strings.Replace(bob, "key: "+k+"\n", "key: "+k+"\n    revoked_from: 2026-01-04\n", 1)
	}
	p.edit(files{"PER/pb.md": bob})
	p.wantUnsigned("")
	p.sign("ann", approve("quality", "PER-0002"))
	p.wantUnsigned("", late, lateSign)
	p.status("REQ-0002", "draft")
	p.status("REQ-0003", "approved")
	p.refused("bob", approve("engineering", "REQ-0002"), "revoked")
}

// Commit facts serve rules of the project's own: who wrote it, whether a
// host squashed it, what its message says.
func TestCommitRules(t *testing.T) {
	p := signedHistory(t)
	rule := func(where string) string {
		return "severity: warning\nmessage: m\nfrom: commits\nwhere: " + where + "\n"
	}
	p.edit(files{
		"rules/author-is-signer.yaml": rule("{field: signer, where: {field: name, operator: not_equals, value_of: ^author}}"),
		"rules/names-its-model.yaml":  rule("{field: message, operator: not_matches, value: '(?m)^Model: \\S+$'}"),
	})
	p.author = "Mallory"
	other := p.commit("something\n\nModel: opus")
	r, err := validate.Run(p.repo(), export.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, v := range r.Violations {
		got[v.Rule] = append(got[v.Rule], v.Commit)
	}
	for _, v := range r.Violations {
		if v.Rule == "rules/query" {
			t.Errorf("%s: %s", v.Path, v.Message)
		}
	}
	if !slices.Equal(got["author-is-signer"], []string{other}) {
		t.Errorf("author-is-signer reports %q", got["author-is-signer"])
	}
	if n := len(got["names-its-model"]); n != 3 || slices.Contains(got["names-its-model"], other) {
		t.Errorf("names-its-model reports %q", got["names-its-model"])
	}
}

// The commit a violation is about is in every report.
func TestCommitReports(t *testing.T) {
	p := signedHistory(t)
	p.with = commitsigtest.Signer{}
	c := p.edit(files{"REQ/rc.md": "---\nid: REQ-0003\ntype: Requirement\ntitle: Three\n---\n"})
	r, err := validate.Run(p.repo(), export.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	for format, want := range map[string]string{
		"text":  "commit " + c[:12] + ": error [commit-signed] not signed with",
		"json":  `"commit": "` + c + `"`,
		"junit": c[:12],
		"sarif": `"name": "` + c + `"`,
	} {
		var b bytes.Buffer
		if err := r.Write(&b, format, "dev"); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), want) {
			t.Errorf("%s has no %q:\n%s", format, want, b.String())
		}
		if (format == "json" || format == "sarif") && !json.Valid(b.Bytes()) {
			t.Errorf("%s isn't JSON", format)
		}
	}
}

// A shallow clone can't show its commits are signed.
func TestShallow(t *testing.T) {
	p := signedHistory(t)
	if err := os.WriteFile(filepath.Join(p.r.Dir, ".git", "shallow"), []byte(p.head+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := validate.Run(p.repo(), export.NewRegistry())
	var s *history.ShallowError
	if !errors.As(err, &s) {
		t.Errorf("err = %v", err)
	}
}

// commitOf is a commit of p.tree with no parent.
func commitOf(p *project, msg string) historytest.Commit {
	return historytest.Commit{Message: msg, Author: p.sig("eve"), Files: p.tree, Sign: p.with.Sign}
}
