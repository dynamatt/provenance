// Package refs finds every place an ID is written in a repository
// (DES-0008): the structured references rename rewrites, the plain-text
// mentions it lists, and the CSV cells it refuses. Each is found by the
// syntax of the file it is in, at its line and column, so rewriting it
// changes nothing else in the file.
package refs

import (
	"bytes"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/schema"
)

// Kind is what a place an ID is written is.
type Kind string

const (
	// ID is an entity's own id:.
	ID Kind = "id"
	// Link is a link value: a link field, a list row's link, a wikilink or
	// embed, a query's condition value, or a rule's.
	Link Kind = "link"
	// Mention is the ID in prose, a comment or code: not a reference
	// Provenance reads.
	Mention Kind = "mention"
	// CSV is the ID in a CSV file, which Provenance never writes.
	CSV Kind = "csv"
)

// Ref is one place the ID is written.
type Ref struct {
	// Path is slash-separated and relative to the repository root.
	Path string
	// Line counts from 1; Col is the byte offset in the line, from 0.
	Line, Col int
	Kind      Kind
	// Entity is the ID of the entity whose file holds it, "" for a file
	// that is no entity's.
	Entity string
	// Text is the line it is on, for listing it.
	Text string
}

// Files is what Find reads: the repository's files, its schema, and the
// files its sources read.
type Files struct {
	FS     fs.FS
	Schema *schema.Schema
	// Parsed are the entities read; Tables the CSV files read.
	Parsed []*entity.Entity
	Tables []*entity.Table
}

// Find lists every place id is written: the entity files, the CSV files,
// and the schema, rule and template files, by path, line and column.
func Find(f Files, id string) ([]Ref, error) {
	var out []Ref
	seen := map[string]bool{}
	for _, e := range f.Parsed {
		if seen[e.Path] || !strings.EqualFold(path.Ext(e.Path), ".md") {
			continue
		}
		seen[e.Path] = true
		b, err := fs.ReadFile(f.FS, e.Path)
		if err != nil {
			return nil, err
		}
		m, _ := e.Record.(*entity.Markdown)
		out = append(out, markdownRefs(e, m, f.Schema, b, id)...)
	}
	for _, t := range f.Tables {
		if seen[t.Path] {
			continue
		}
		seen[t.Path] = true
		b, err := fs.ReadFile(f.FS, t.Path)
		if err != nil {
			return nil, err
		}
		for _, o := range occurrences(b, id) {
			out = append(out, Ref{Path: t.Path, Line: o.line, Col: o.col, Kind: CSV, Text: o.text})
		}
	}
	for _, dir := range []string{"rules", "schema", "templates"} {
		err := fs.WalkDir(f.FS, dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if p == dir {
					return fs.SkipDir
				}
				return err
			}
			if d.IsDir() || seen[p] {
				return nil
			}
			b, err := fs.ReadFile(f.FS, p)
			if err != nil {
				return err
			}
			yamlFile := dir != "templates" && (strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml"))
			for _, o := range occurrences(b, id) {
				k := Mention
				if yamlFile && o.col < commentStart(o.text) {
					k = Link // a rule's or query's condition value
				}
				out = append(out, Ref{Path: p, Line: o.line, Col: o.col, Kind: k, Text: o.text})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b Ref) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Col - b.Col
	})
	return out, nil
}

// occurrence is id written as a whole word: not part of a longer name.
type occurrence struct {
	line, col int
	text      string
}

func occurrences(b []byte, id string) []occurrence {
	var out []occurrence
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSuffix(line, "\r")
		for from := 0; ; {
			j := strings.Index(line[from:], id)
			if j < 0 {
				break
			}
			col := from + j
			end := col + len(id)
			if (col == 0 || !word(line[col-1])) && (end == len(line) || !word(line[end])) {
				out = append(out, occurrence{line: i + 1, col: col, text: line})
			}
			from = end
		}
	}
	return out
}

// word reports a byte that can be part of an ID or a name around it.
func word(c byte) bool {
	return c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// commentStart is where a YAML comment starts in line, len(line) when it
// has none: a # at the start or after a space, outside quotes.
func commentStart(line string) int {
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return i
		}
	}
	return len(line)
}

// region is part of a frontmatter line holding one value.
type region struct {
	from, to int // columns; to is exclusive
	prose    bool
}

// markdownRefs classifies the ID's occurrences in an entity file: in the
// frontmatter by the field each value is of, in the body as wikilinks,
// query blocks and prose.
func markdownRefs(e *entity.Entity, m *entity.Markdown, s *schema.Schema, b []byte, id string) []Ref {
	occ := occurrences(b, id)
	if len(occ) == 0 {
		return nil
	}
	lines := strings.Split(string(b), "\n")
	frontEnd := frontmatterEnd(lines)
	regions := map[int][]region{}
	if m != nil && m.Front != nil {
		var t *schema.Type
		if s != nil {
			t = s.Types[e.Type]
		}
		frontRegions(m.Front, t, lines, frontEnd, regions)
	}
	inQuery := queryLines(lines, frontEnd)
	var out []Ref
	for _, o := range occ {
		r := Ref{Path: e.Path, Line: o.line, Col: o.col, Kind: Mention, Entity: e.ID, Text: o.text}
		switch {
		case o.line <= frontEnd:
			for _, rg := range regions[o.line] {
				if o.col < rg.from || o.col >= rg.to {
					continue
				}
				switch {
				case !rg.prose:
					r.Kind = Link
				case wikilink(o.text, o.col, id):
					r.Kind = Link
				}
			}
			if r.Kind == Link && strings.HasPrefix(strings.TrimSpace(o.text), "id:") && strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(o.text), "id:")) == id {
				r.Kind = ID
			}
		case inQuery[o.line]:
			if o.col < commentStart(o.text) {
				r.Kind = Link
			}
		case wikilink(o.text, o.col, id):
			r.Kind = Link
		}
		out = append(out, r)
	}
	return out
}

// frontmatterEnd is the line of the frontmatter's closing ---, 0 for none.
func frontmatterEnd(lines []string) int {
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r") != "---" {
		return 0
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			return i + 1
		}
	}
	return 0
}

// queryLines are the body's lines inside a fenced query block.
func queryLines(lines []string, frontEnd int) map[int]bool {
	out := map[int]bool{}
	fence, query := "", false
	for i := frontEnd; i < len(lines); i++ {
		l := strings.TrimSpace(strings.TrimRight(lines[i], "\r"))
		switch {
		case fence == "" && (strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~")):
			fence = l[:3]
			query = strings.TrimSpace(strings.TrimLeft(l, "`~")) == "query"
		case fence != "" && strings.HasPrefix(l, fence):
			fence, query = "", false
		case query:
			out[i+1] = true
		}
	}
	return out
}

// wikilink reports whether the ID at col is a wikilink's or embed's
// target: [[ID]], [[ID#field]], [[ID|label]], ![[ID]].
func wikilink(line string, col int, id string) bool {
	before := strings.TrimRight(line[:col], " ")
	if !strings.HasSuffix(before, "[[") {
		return false
	}
	after := strings.TrimLeft(line[col+len(id):], " ")
	return after != "" && strings.ContainsRune("#|]\\", rune(after[0]))
}

// frontRegions marks each value of the frontmatter mapping m with whether
// it is prose (a text or string field, or a key no field declares) or a
// reference (id, a link, a query); an entity of an undeclared type has
// only its id.
func frontRegions(m *yaml.Node, t *schema.Type, lines []string, frontEnd int, out map[int][]region) {
	starts := nodeLines(m)
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		var f *schema.Field
		if t != nil {
			f = t.Field(k.Value)
		}
		switch {
		case k.Value == "id":
			mark(v, false, lines, starts, frontEnd, out)
		case f == nil:
			mark(v, true, lines, starts, frontEnd, out)
		default:
			fieldRegions(v, f, lines, starts, frontEnd, out)
		}
	}
}

func fieldRegions(v *yaml.Node, f *schema.Field, lines []string, starts []int, frontEnd int, out map[int][]region) {
	switch {
	case f.Kind == schema.Link || f.Kind == schema.Query:
		mark(v, false, lines, starts, frontEnd, out)
	case f.Kind == schema.List && f.Elem != nil:
		for _, item := range v.Content {
			fieldRegions(item, f.Elem, lines, starts, frontEnd, out)
		}
	case f.Kind == schema.List && v.Kind == yaml.SequenceNode:
		for _, row := range v.Content {
			if row.Kind != yaml.MappingNode {
				mark(row, true, lines, starts, frontEnd, out)
				continue
			}
			for i := 0; i+1 < len(row.Content); i += 2 {
				var sub *schema.Field
				for _, sf := range f.Fields {
					if sf.Name == row.Content[i].Value {
						sub = sf
					}
				}
				if sub == nil {
					mark(row.Content[i+1], true, lines, starts, frontEnd, out)
					continue
				}
				fieldRegions(row.Content[i+1], sub, lines, starts, frontEnd, out)
			}
		}
	default:
		mark(v, true, lines, starts, frontEnd, out)
	}
}

// mark adds the regions of every scalar in v: a block scalar's lines up
// to the next node, a flow scalar from its column to its end.
func mark(v *yaml.Node, prose bool, lines []string, starts []int, frontEnd int, out map[int][]region) {
	if v.Kind != yaml.ScalarNode {
		for _, c := range v.Content {
			mark(c, prose, lines, starts, frontEnd, out)
		}
		return
	}
	if v.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		end := frontEnd - 1
		for _, s := range starts {
			if s > v.Line {
				end = s - 1
				break
			}
		}
		for l := v.Line + 1; l <= end; l++ {
			out[l] = append(out[l], region{0, len(lines[l-1]), prose})
		}
		return
	}
	line := lines[v.Line-1]
	from := v.Column - 1
	to := commentStart(line)
	if v.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 && v.Line > 0 {
		// A plain scalar in a flow sequence ends at its , or ].
		if i := bytes.IndexAny([]byte(line[min(from, len(line)):]), ",]}"); i >= 0 && strings.ContainsAny(line[:from], "[{") {
			to = min(to, from+i)
		}
	}
	out[v.Line] = append(out[v.Line], region{from, to, prose})
}

// nodeLines are the lines every node of the mapping starts on, sorted.
func nodeLines(n *yaml.Node) []int {
	var out []int
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		out = append(out, n.Line)
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(n)
	slices.Sort(out)
	return slices.Compact(out)
}
