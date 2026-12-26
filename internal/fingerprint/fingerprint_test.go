package fingerprint_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/fingerprint"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/repo"
)

const schemaPart = `type: Part
id_prefix: PRT
fields:
  - {name: title, type: string, title: true}
  - {name: weight, type: number}
  - {name: made, type: date}
  - {name: safe, type: boolean}
  - {name: made_of, type: link, target: [Part], cardinality: many, reverse_name: used_in}
  - {name: notes, type: text}
  - {name: colours, type: list, of: string}
  - {name: total, type: calculated, formula: "weight * 2"}
  - {name: heavy, type: query, of: [Part]}
  - name: checks
    type: list
    fields:
      - {name: by, type: string}
      - {name: part, type: link, target: [Part], cardinality: one}
      - {name: twice, type: calculated, formula: "by"}
`

func base() map[string]string {
	return map[string]string{
		"schema/Part.yaml": schemaPart,
		"PRT/a.md": `---
id: PRT-0001
type: Part
title: Frame
weight: 2
made: 2026-12-01
safe: true
made_of: [PRT-0002]
notes: See [[PRT-0002|the bolt]].
colours: [red, blue]
heavy: {from: Part, where: {field: weight, operator: greater_than, value: 5}}
checks:
  - {by: Ada, part: PRT-0002}
---
Shows ![](../assets/x.svg)

` + "```query\nfrom: Part\nwhere: {field: weight, operator: greater_than, value: 5}\n```\n",
		"PRT/b.md":     "---\nid: PRT-0002\ntype: Part\ntitle: Bolt\nweight: 1\n---\n",
		"PRT/c.md":     "---\nid: PRT-0003\ntype: Part\ntitle: Block\nweight: 9\n---\n",
		"assets/x.svg": "<svg/>\n",
	}
}

func loadFiles(t *testing.T, files map[string]string) *load.Result {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := load.Load(&repo.Repo{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Err(); err != nil {
		t.Fatal(err)
	}
	return res
}

func print(t *testing.T, files map[string]string, id string) string {
	t.Helper()
	res := loadFiles(t, files)
	fp, err := fingerprint.Of(res.Graph, res.Repo.Files(), res.Graph.Entity(id))
	if err != nil {
		t.Fatal(err)
	}
	return fp
}

// edit replaces old by new in one file, which must hold it.
func edit(t *testing.T, path, old, new string) map[string]string {
	t.Helper()
	files := maps.Clone(base())
	if !strings.Contains(files[path], old) {
		t.Fatalf("%s doesn't hold %q", path, old)
	}
	files[path] = strings.ReplaceAll(files[path], old, new)
	return files
}

// The format is written out byte by byte: a change to it leaves every
// signature made before it invalid, so this must not change.
func TestCanonicalBytes(t *testing.T) {
	res := loadFiles(t, map[string]string{
		"schema/Part.yaml":    schemaPart,
		"PRT/3f9a1c07b2e4.md": "---\nid: PRT-0001\ntype: Part\ntitle: Frame\nweight: 2.50\nmade_of: [PRT-0001, PRT-9999]\n---\n",
	})
	got, err := fingerprint.Canonical(res.Graph, res.Repo.Files(), res.Graph.Entity("PRT-0001"))
	if err != nil {
		t.Fatal(err)
	}
	want := "provenance-entity-v1\n" +
		"identity\x0012\x003f9a1c07b2e4" + "type\x004\x00Part" + "fields\x001\x003" +
		"field\x007\x00made_of" + "links\x001\x002" + "identity\x0012\x003f9a1c07b2e4" + "identity\x008\x00PRT-9999" +
		"field\x005\x00title" + "text\x005\x00Frame" +
		"field\x006\x00weight" + "number\x003\x002.5"
	if string(got) != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// What leaves a signature valid.
func TestSameFingerprint(t *testing.T) {
	want := print(t, base(), "PRT-0001")
	renamed := maps.Clone(base())
	for p, s := range renamed {
		renamed[p] = strings.ReplaceAll(s, "PRT-0002", "PRT-0042")
	}
	moved := maps.Clone(base())
	moved["other/a.md"] = moved["PRT/a.md"]
	delete(moved, "PRT/a.md")
	for name, files := range map[string]map[string]string{
		"its own ID renamed":      edit(t, "PRT/a.md", "id: PRT-0001", "id: PRT-0077"),
		"a linked entity renamed": renamed,
		"file moved":              moved,
		"keys reordered":          edit(t, "PRT/a.md", "weight: 2\nmade: 2026-12-01", "made: 2026-12-01\nweight: 2.0"),
		"CRLF":                    edit(t, "PRT/a.md", "\n", "\r\n"),
		"an empty field written":  edit(t, "PRT/b.md", "weight: 1", "weight: 1\nnotes: ''"),
		"a linked entity edited":  edit(t, "PRT/b.md", "title: Bolt", "title: Nut"),
		"a query result edited":   edit(t, "PRT/c.md", "title: Block", "title: Slab"),
		"an optional field added": edit(t, "schema/Part.yaml", "  - {name: weight", "  - {name: extra, type: string}\n  - {name: weight"),
		"a formula changed":       edit(t, "schema/Part.yaml", "weight * 2", "weight * 3"),
		"a field made required":   edit(t, "schema/Part.yaml", "{name: by, type: string}", "{name: by, type: string, required: true}"),
		"an SVG's line endings":   edit(t, "assets/x.svg", "\n", "\r\n"),
	} {
		id := "PRT-0001"
		if name == "its own ID renamed" {
			id = "PRT-0077"
		}
		if got := print(t, files, id); got != want {
			t.Errorf("%s: the fingerprint changed", name)
		}
	}
}

// What returns an entity to unsigned.
func TestChangedFingerprint(t *testing.T) {
	was := print(t, base(), "PRT-0001")
	renamedFile := maps.Clone(base())
	renamedFile["PRT/z.md"] = renamedFile["PRT/a.md"]
	delete(renamedFile, "PRT/a.md")
	seen := map[string]string{was: "unchanged"}
	for name, files := range map[string]map[string]string{
		"title":                     edit(t, "PRT/a.md", "title: Frame", "title: Frames"),
		"number":                    edit(t, "PRT/a.md", "weight: 2", "weight: 3"),
		"date":                      edit(t, "PRT/a.md", "2026-12-01", "2026-12-02"),
		"boolean":                   edit(t, "PRT/a.md", "safe: true", "safe: false"),
		"link":                      edit(t, "PRT/a.md", "made_of: [PRT-0002]", "made_of: [PRT-0003]"),
		"text":                      edit(t, "PRT/a.md", "See ", "Not "),
		"wikilink's target":         edit(t, "PRT/a.md", "[[PRT-0002|", "[[PRT-0003|"),
		"list order":                edit(t, "PRT/a.md", "[red, blue]", "[blue, red]"),
		"list split":                edit(t, "PRT/a.md", "[red, blue]", "[redblue]"),
		"row":                       edit(t, "PRT/a.md", "by: Ada", "by: Bob"),
		"row's link":                edit(t, "PRT/a.md", "part: PRT-0002", "part: PRT-0003"),
		"body":                      edit(t, "PRT/a.md", "Shows", "Hides"),
		"a hard break's spaces":     edit(t, "PRT/a.md", "Shows ", "Shows  "),
		"an image under one name":   edit(t, "assets/x.svg", "<svg/>", "<svg></svg>"),
		"what its queries returned": edit(t, "PRT/b.md", "weight: 1", "weight: 6"),
		"another identity":          renamedFile,
	} {
		got := print(t, files, "PRT-0001")
		if prev, ok := seen[got]; ok {
			t.Errorf("%s: same fingerprint as %s", name, prev)
		}
		seen[got] = name
	}
}

// An entity showing something that can't be read has no fingerprint, so
// it can't be signed.
func TestNoFingerprint(t *testing.T) {
	files := maps.Clone(base())
	delete(files, "assets/x.svg")
	res := loadFiles(t, files)
	_, err := fingerprint.Of(res.Graph, res.Repo.Files(), res.Graph.Entity("PRT-0001"))
	if err == nil || err.Error() != "PRT-0001: image assets/x.svg does not exist" {
		t.Errorf("got %v", err)
	}
}
