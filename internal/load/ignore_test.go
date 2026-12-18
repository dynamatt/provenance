package load

import (
	"slices"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/repo"
)

// A folder .component ignores is not read (DES-0005): its entities are
// not entities, its broken files no problems, and history leaves its
// changes out.
func TestIgnoredFolder(t *testing.T) {
	const component = "code: T\nname: Test\nignore:\n  - drafts\n  - docs/old/\n"
	files := map[string]string{
		".component":      component,
		"schema/Doc.yaml": docSchema,
		"DOC/DOC-0001.md": doc("DOC-0001", "title: Pump\n", "Kept.\n"),
		// Ignored: a duplicate ID, a broken frontmatter, an unknown type.
		"drafts/DOC-0001.md":     doc("DOC-0001", "title: Copy\n", "Ignored.\n"),
		"drafts/deep/broken.md":  "---\nid: [\n---\n",
		"docs/old/OLD-0001.md":   "---\nid: OLD-0001\ntype: Nope\n---\n",
		"docs/DOC-0002.md":       doc("DOC-0002", "title: Valve\n", "Kept.\n"),
		"draftsmore/DOC-0003.md": doc("DOC-0003", "title: Seal\n", "Kept: not under drafts/.\n"),
		"docs/older/DOC-0004.md": doc("DOC-0004", "title: Pipe\n", "Kept: not under docs/old/.\n"),
		"REQ/drafts/DOC-0005.md": doc("DOC-0005", "title: Hose\n", "Kept: drafts/ is at the root only.\n"),
	}
	r := historytest.New(t)
	c1 := r.Commit(historytest.Commit{Message: "add", Author: on(ann, 1), Files: files})
	// An ignored entity changed in a later commit and in the working tree.
	r.Commit(historytest.Commit{Message: "draft", Author: on(ann, 2), Parents: []string{c1}, Files: with(files, map[string]string{
		"drafts/DOC-0006.md": doc("DOC-0006", "title: Draft\n", "Ignored.\n")})})
	r.Write(with(files, map[string]string{
		"drafts/DOC-0006.md": doc("DOC-0006", "title: Draft 2\n", "Ignored.\n")}))

	rp, err := repo.Open(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Load(rp)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) > 0 {
		t.Errorf("problems: %v", res.Problems)
	}
	var ids []string
	for _, e := range res.Entities {
		ids = append(ids, e.ID+"@"+e.Path)
	}
	want := "DOC-0001@DOC/DOC-0001.md DOC-0002@docs/DOC-0002.md DOC-0003@draftsmore/DOC-0003.md DOC-0004@docs/older/DOC-0004.md DOC-0005@REQ/drafts/DOC-0005.md"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("entities:\n %s\nwant\n %s", got, want)
	}
	files2, _ := res.Content().Files()
	for _, f := range files2 {
		if rp.Component.Ignored(f) {
			t.Errorf("content file %s is in an ignored folder", f)
		}
	}

	h, err := res.History()
	if err != nil {
		t.Fatal(err)
	}
	eh, err := h.Changes()
	if err != nil {
		t.Fatal(err)
	}
	if c := eh.Changes[entity.NameIdentity("DOC-0006")]; len(c) > 0 {
		t.Errorf("changes of ignored DOC-0006: %d", len(c))
	}
	if len(eh.Changes[entity.NameIdentity("DOC-0001")]) != 1 {
		t.Errorf("changes of DOC-0001: %d, want 1", len(eh.Changes[entity.NameIdentity("DOC-0001")]))
	}
	log, err := h.Log()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range log.Commits {
		if c.Subject == "draft" && len(c.Entities) > 0 {
			t.Errorf("commit draft changed entities %v, want none", c.Entities)
		}
		if slices.Contains(c.Entities, "DOC-0006") {
			t.Errorf("commit %s lists ignored DOC-0006", c.Subject)
		}
	}
}
