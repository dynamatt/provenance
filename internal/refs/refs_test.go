package refs

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/schema"
)

const widgetSchema = `type: Widget
id_prefix: WID
fields:
  - {name: title, type: string, title: true}
  - {name: uses, type: link, target: [Widget], cardinality: many}
  - {name: parent, type: link, target: [Widget], cardinality: one}
  - {name: notes, type: text}
  - name: steps
    type: list
    fields:
      - {name: part, type: link, target: [Widget], cardinality: one}
      - {name: check, type: string}
  - {name: scope, type: query, of: [Widget]}
  - {name: body, type: text, body: true}
`

// Every place WID-0001 is written, by kind: its id, links in each form,
// and mentions in prose, comments, code and a title; a longer ID that
// starts with it is not it.
func TestFind(t *testing.T) {
	files := fstest.MapFS{
		"schema/Widget.yaml": {Data: []byte(widgetSchema + "# WID-0001 is the first\n")},
		"W/WID-0001.md":      {Data: []byte("---\nid: WID-0001\ntype: Widget\ntitle: Not WID-0001's title\n---\nThe first.\n")},
		"W/WID-0002.md": {Data: []byte(`---
id: WID-0002
type: Widget
title: Replaces WID-0001
uses: [WID-0001, WID-00011]  # was WID-0001
parent: WID-0001
notes: |
  See [[WID-0001#title]] and WID-0001.
steps:
  - part: WID-0001
    check: WID-0001 fits
scope:
  from: Widget
  where: {field: id, operator: equals, value: WID-0001}
---
Uses ![[WID-0001]] and [[ WID-0001 | the first]], unlike WID-0001.

` + "```query\nfrom: Widget\nwhere: {field: id, operator: equals, value: WID-0001} # WID-0001\n```\n\n```text\nWID-0001\n```\n")},
		"rules/r.yaml":          {Data: []byte("# not WID-0001\nfrom: Widget\nwhere: {field: id, operator: not_equals, value: WID-0001}\n")},
		"templates/Widget.tmpl": {Data: []byte("{{/* WID-0001 */}}\n")},
		"data/rows.csv":         {Data: []byte("id,uses\nCSV-1,WID-0001\n")},
	}
	s, problems, err := schema.ReadFS(files)
	if err != nil || len(problems) > 0 {
		t.Fatal(err, problems)
	}
	var parsed []*entity.Entity
	for _, p := range []string{"W/WID-0001.md", "W/WID-0002.md"} {
		e, err := entity.Parse(p, files[p].Data)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, e)
	}
	refs, err := Find(Files{FS: files, Schema: s, Parsed: parsed, Tables: []*entity.Table{{Type: "Row", Path: "data/rows.csv"}}}, "WID-0001")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range refs {
		got = append(got, fmt.Sprintf("%s:%d:%d %s", r.Path, r.Line, r.Col, r.Kind))
	}
	want := []string{
		"W/WID-0001.md:2:4 id",
		"W/WID-0001.md:4:11 mention",
		"W/WID-0002.md:4:16 mention",
		"W/WID-0002.md:5:7 link",
		"W/WID-0002.md:5:35 mention",
		"W/WID-0002.md:6:8 link",
		"W/WID-0002.md:8:8 link",
		"W/WID-0002.md:8:29 mention",
		"W/WID-0002.md:10:10 link",
		"W/WID-0002.md:11:11 mention",
		"W/WID-0002.md:14:46 link",
		"W/WID-0002.md:16:8 link",
		"W/WID-0002.md:16:26 link",
		"W/WID-0002.md:16:57 mention",
		"W/WID-0002.md:20:44 link",
		"W/WID-0002.md:20:56 mention",
		"W/WID-0002.md:24:0 mention",
		"data/rows.csv:2:6 csv",
		"rules/r.yaml:1:6 mention",
		"rules/r.yaml:3:48 link",
		"schema/Widget.yaml:15:2 mention",
		"templates/Widget.tmpl:1:5 mention",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
