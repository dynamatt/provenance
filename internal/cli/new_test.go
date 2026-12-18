package cli

import (
	"path"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/entity"
)

// new writes the next ID in the type's folder, named by twelve hex
// digits, in canonical form; a manual-ID type takes the ID given.
func TestNew(t *testing.T) {
	root := gitRepo(t, map[string]string{
		"schema/Requirement.yaml": "type: Requirement\nid_prefix: REQ\nfields:\n  - {name: title, type: string, title: true}\n",
		"schema/Severity.yaml":    "type: Severity\nids: manual\nfields:\n  - {name: title, type: string, title: true}\n",
		"REQ/REQ-0004.md":         "---\nid: REQ-0004\ntype: Requirement\n---\n",
	})
	code, out, errOut := run("new", "Requirement", "--title", "Pump primes: twice")
	rel := strings.TrimSpace(out)
	if code != 0 || path.Dir(rel) != "REQ" || !entity.IsIdentity(strings.TrimSuffix(path.Base(rel), ".md")) {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	if got, want := read(t, root, rel), "---\nid: REQ-0005\ntype: Requirement\ntitle: \"Pump primes: twice\"\n---\n"; got != want {
		t.Errorf("wrote:\n%s\nwant:\n%s", got, want)
	}
	if code, out, _ := run("fmt", "--check"); code != 0 {
		t.Errorf("the new file is not canonical or not named by its identity: %q", out)
	}
	// The next is free of the one just written, and named apart from it.
	if code, out, _ := run("new", "Requirement"); code != 0 || strings.TrimSpace(out) == rel || !strings.Contains(read(t, root, strings.TrimSpace(out)), "id: REQ-0006\n") {
		t.Errorf("second: exit %d, stdout %q", code, out)
	}
	if code, out, _ := run("new", "Severity", "catastrophic", "--dir", "levels"); code != 0 || !strings.HasPrefix(out, "levels/") {
		t.Errorf("manual: exit %d, stdout %q", code, out)
	}
	for _, args := range [][]string{
		{"new", "Severity"},                // a manual ID is needed
		{"new", "Severity", "Bad_Name"},    // not of the form
		{"new", "Requirement", "REQ-0004"}, // taken
		{"new", "Gadget"},                  // no such type
		{"new"},                            // no type
	} {
		if code, _, errOut := run(args...); code != 2 || errOut == "" {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}
