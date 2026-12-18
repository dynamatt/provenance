package load

import (
	"github.com/dynamatt/provenance/internal/history"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/repo"
)

func entityFile(id, typ string) string {
	return "---\nid: " + id + "\ntype: " + typ + "\n---\n"
}

// The Markdown source reads every .md file (any case) outside .git, the
// configuration folders at the root, the skipped folders and other
// checkouts (a nested clone, a linked worktree or a submodule); a file
// without frontmatter is not an entity. Its files are the entity files.
func TestMarkdownWalk(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"REQ/REQ-0002.md":                      entityFile("REQ-0002", "Requirement"),
		"REQ/REQ-0001.md":                      entityFile("REQ-0001", "Requirement"),
		"USR/deep/USR-0001.MD":                 entityFile("USR-0001", "UserNeed"),
		"README.md":                            "# not an entity\n",
		"REQ/notes.txt":                        entityFile("TXT-1", "Ignored"),
		"DOC/templates/DOC-0001.md":            entityFile("DOC-0001", "Document"), // only skipped at the root
		".git/x.md":                            entityFile("GIT-1", "Ignored"),
		"sub/.git/x.md":                        entityFile("GIT-2", "Ignored"),
		"sub/REQ-0001.md":                      entityFile("REQ-0001", "Requirement"), // a nested clone
		".claude/worktrees/wt/.git":            "gitdir: ../../../.git/worktrees/wt\n",
		".claude/worktrees/wt/REQ/REQ-0001.md": entityFile("REQ-0001", "Requirement"),
		"lib/mod/.git":                         "gitdir: ../../.git/modules/mod\n",
		"lib/mod/REQ-0002.md":                  entityFile("REQ-0002", "Requirement"),
		"lib/REQ-0003.md":                      entityFile("REQ-0003", "Requirement"), // beside a checkout, read
		"_site/copy.md":                        entityFile("REQ-0001", "Requirement"),
	}
	for _, d := range entity.ConfigDirs {
		files[d+"/x.md"] = entityFile("CFG-"+d, "Ignored")
	}
	write(t, root, files)
	l, err := markdown{}.Load(os.DirFS(root), []string{"_site"})
	if err != nil || len(l.Problems) != 0 {
		t.Fatal(err, l.Problems)
	}
	var ids []string
	for _, e := range l.Entities {
		ids = append(ids, e.ID+"="+e.Path)
	}
	want := "DOC-0001=DOC/templates/DOC-0001.md REQ-0001=REQ/REQ-0001.md REQ-0002=REQ/REQ-0002.md REQ-0003=lib/REQ-0003.md USR-0001=USR/deep/USR-0001.MD"
	if got := strings.Join(slices.Sorted(slices.Values(ids)), " "); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := strings.Join(newContent(l.Files, nil, repo.Component{}).files, " "); got != "DOC/templates/DOC-0001.md REQ/REQ-0001.md REQ/REQ-0002.md USR/deep/USR-0001.MD lib/REQ-0003.md" {
		t.Errorf("files %s", got)
	}
}

// Every problem is collected in walk order; every copy of a duplicated ID
// is reported where the walk first found the duplicate, and only the
// first copy is an entity. Files with problems are content files too.
func TestMarkdownProblems(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"A/bad.md":        "---\nid: 1\ntype: Requirement\n---\n",
		"REQ/REQ-0001.md": entityFile("REQ-0001", "Requirement"),
		"REQ/copy1.md":    entityFile("REQ-0001", "Requirement"),
		"REQ/copy2.md":    entityFile("REQ-0001", "Requirement"),
		"REQ/half.md":     "---\ntitle: x\ntype: Requirement\n---\n",
		"Z/bad.md":        "---\nid: [\n---\n",
	})
	l, err := markdown{}.Load(os.DirFS(root), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range l.Problems {
		line := p.Check + " " + p.Path + ": " + p.Msg
		if p.Err != nil {
			line += " | " + p.Err.Error()
		}
		got = append(got, line)
	}
	want := []string{
		"content/frontmatter A/bad.md: id must be a non-empty string | A/bad.md:2: id must be a non-empty string",
		"content/duplicate-id REQ/REQ-0001.md: duplicate entity ID REQ-0001, also in REQ/copy1.md, REQ/copy2.md | duplicate entity ID REQ-0001 in REQ/REQ-0001.md and REQ/copy1.md",
		"content/duplicate-id REQ/copy1.md: duplicate entity ID REQ-0001, also in REQ/REQ-0001.md, REQ/copy2.md",
		"content/duplicate-id REQ/copy2.md: duplicate entity ID REQ-0001, also in REQ/REQ-0001.md, REQ/copy1.md",
		"content/frontmatter Z/bad.md: invalid frontmatter: did not find expected node content | Z/bad.md:2: invalid frontmatter: did not find expected node content",
		"content/frontmatter REQ/half.md: frontmatter has a type but no id, so the file is not read as an entity",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(l.Entities) != 1 || l.Entities[0].Path != "REQ/REQ-0001.md" {
		t.Errorf("entities = %v", l.Entities)
	}
	if len(l.Files) != 6 {
		t.Errorf("files = %v", l.Files)
	}
}

// Entities reads a .md file's bytes only, and names its entity, written as
// the whole file.
func TestMarkdownEntities(t *testing.T) {
	read := func(s string) func() ([]byte, error) { return func() ([]byte, error) { return []byte(s), nil } }
	file := entityFile("R-1", "Requirement")
	if es, ok, err := (markdown{}).Entities("R/r.md", read(file)); !ok || err != nil || len(es) != 1 || es[0] != (history.FileEntity{ID: "R-1", Type: "Requirement", Text: file}) {
		t.Errorf("entity file: %v %v %v", es, ok, err)
	}
	if es, ok, _ := (markdown{}).Entities("README.md", read("# hi\n")); !ok || es != nil {
		t.Errorf("not an entity: %v %v", es, ok)
	}
	called := false
	if _, ok, _ := (markdown{}).Entities("schema/x.yaml", func() ([]byte, error) { called = true; return nil, nil }); ok || called {
		t.Errorf("other file: ok %v, read %v", ok, called)
	}
}
