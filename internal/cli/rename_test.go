package cli

import (
	"strings"
	"testing"
)

// rename rewrites the ID in place, everywhere it is a reference; a
// plain-text mention stops it until a flag decides (DES-0008).
func TestRename(t *testing.T) {
	const a, b = "REQ/000000000001.md", "REQ/000000000002.md"
	root := gitRepo(t, map[string]string{
		"schema/Requirement.yaml": "type: Requirement\nid_prefix: REQ\nfields:\n  - {name: title, type: string, title: true}\n  - {name: parent, type: link, target: [Requirement], cardinality: one, reverse_name: children}\n  - {name: text, type: text, body: true}\n",
		a:                         "---\nid: REQ-0001\ntype: Requirement\ntitle: Pump\n---\nThe pump.\n",
		b:                         "---\nid: REQ-0002\ntype: Requirement\ntitle: Prime\nparent: REQ-0001\n---\nRefines [[REQ-0001]]; REQ-0001 says so.\n",
	})
	before := read(t, root, b)
	code, out, errOut := run("rename", "REQ-0001", "REQ-0007")
	if code != 1 || !strings.Contains(out, "plain-text mentions of REQ-0001") || !strings.Contains(out, b+":7:") {
		t.Fatalf("mention: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	if read(t, root, b) != before {
		t.Fatal("a refusal changed a file")
	}
	if code, out, _ := run("rename", "REQ-0001", "REQ-0007", "--skip-text", "--check"); code != 1 || strings.Count(out, "\n  ") != 3 {
		t.Errorf("--check: exit %d, stdout %q", code, out)
	}
	if code, out, errOut := run("rename", "REQ-0001", "REQ-0007", "--skip-text"); code != 0 || !strings.Contains(out, "3 places in 2 files") {
		t.Fatalf("--skip-text: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	if got, want := read(t, root, b), "---\nid: REQ-0002\ntype: Requirement\ntitle: Prime\nparent: REQ-0007\n---\nRefines [[REQ-0007]]; REQ-0001 says so.\n"; got != want {
		t.Errorf("wrote:\n%s\nwant:\n%s", got, want)
	}
	if !strings.HasPrefix(read(t, root, a), "---\nid: REQ-0007\n") {
		t.Errorf("own id: %q", read(t, root, a))
	}
	// --next takes the series' next; the identity names the entity too.
	if code, out, errOut := run("rename", "000000000002", "--next", "--include-text"); code != 0 || !strings.Contains(out, "REQ-0002 → REQ-0008") {
		t.Errorf("--next: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	for _, args := range [][]string{
		{"rename", "REQ-0007", "REQ-0008"},           // taken
		{"rename", "REQ-0007", "R-1"},                // not of the form
		{"rename", "REQ-0099", "REQ-0010"},           // no such entity
		{"rename", "REQ-0007"},                       // no new ID
		{"rename", "REQ-0007", "REQ-0010", "--next"}, // both
		{"rename", "REQ-0007", "--next", "--include-text", "--skip-text"},
	} {
		if code, _, errOut := run(args...); code != 2 || errOut == "" {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}
