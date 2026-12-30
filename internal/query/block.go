package query

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query/datalog"
	"github.com/dynamatt/provenance/internal/schema"
	"github.com/dynamatt/provenance/internal/yamlnode"
)

// Graph is the entity graph prepared for queries, built once per command.
type Graph struct {
	Schema   *schema.Schema
	Entities []*model.Entity
	byID     map[string]*model.Entity
	facts    *datalog.Database

	src         Sources
	historyRead bool
	historyErr  error

	inHistoryRead bool
	inHistoryErr  error
	commits       []Commit
	commitsRead   bool
	commitsErr    error
}

// NewGraph prepares entities (sorted by ID) for queries. It evaluates every
// calculated field, filling in its model value (see Calculate). The graph
// has no history: changes and last_changed are ErrNoHistory.
func NewGraph(s *schema.Schema, entities []*model.Entity) (*Graph, error) {
	return NewGraphWith(s, entities, Sources{})
}

func newGraph(s *schema.Schema, entities []*model.Entity) *Graph {
	g := &Graph{Schema: s, Entities: entities, byID: make(map[string]*model.Entity, len(entities)), facts: Facts(entities)}
	for _, e := range entities {
		g.byID[e.ID] = e
	}
	return g
}

// Entity returns the entity with the ID, or nil.
func (g *Graph) Entity(id string) *model.Entity { return g.byID[id] }

// Render is how a query block shows each matching entity (DES-0032).
type Render struct {
	Mode  RenderMode
	Field string // for RenderField
}

type RenderMode string

const (
	RenderFull  RenderMode = "full"  // the entity's own template, embedded
	RenderID    RenderMode = "id"    // the bare citable ID, linked
	RenderField RenderMode = "field" // one field's current value, linked
)

// Block is a parsed query block: a fenced ```query in Markdown.
type Block struct {
	// From is the selected types: one, or several (REQ-0082).
	From    []*schema.Type
	Where   *Condition
	OrderBy []string
	Render  Render
	// Templates are the named presentation templates the block chooses
	// (REQ-0079): one for every result (Type ""), from
	// template:, or one per type, from templates:.
	Templates []TemplateChoice
}

// TemplateChoice is a named template chosen for a block's results of Type,
// or all of them when Type is "". Line is where the name is written.
type TemplateChoice struct {
	Type, Name string
	Line       int
}

// TemplateFor returns the named template chosen for results of type t:
// the one chosen for every result, else the one chosen for t or its
// nearest ancestor; its Name is "" when they use their type's default.
func (b *Block) TemplateFor(t *schema.Type) TemplateChoice {
	for a := t; a != nil; a = a.Parent {
		for _, c := range b.Templates {
			if c.Type == a.Name || c.Type == "" {
				return c
			}
		}
	}
	return TemplateChoice{}
}

// templateName is the form of a named template's name, and of its file
// templates/<name>.tmpl: lower-case kebab-case, so it cannot be mistaken
// for a CamelCase type template or an _-prefixed site override.
var templateName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// IsTemplateName reports whether name is a valid named template name.
func IsTemplateName(name string) bool { return templateName.MatchString(name) }

var blockKeys = []string{"from", "where", "order_by", "render", "template", "templates"}

// ParseBlock reads a query block's YAML against the schema. Error lines
// count from the block's first line.
func ParseBlock(src string, s *schema.Schema) (*Block, error) {
	return parseBlock(src, s, blockKeys, "query block")
}

// ParseScope reads a --scope query file (DES-0033): from and an
// optional where, nothing about presentation.
func ParseScope(src string, s *schema.Schema) (*Block, error) {
	return parseBlock(src, s, []string{"from", "where"}, "scope query file")
}

// ParseQuery reads the from and where of m, a query block, scope file or
// rule file (DES-0016), against the schema; what names it in errors. The
// caller checks m's other keys.
func ParseQuery(m *yaml.Node, s *schema.Schema, what string) (*Block, error) {
	b, _, err := parseFromTypes(m, s, what)
	if err != nil {
		return nil, err
	}
	return b, b.parseWhere(m, s)
}

// ParseRule is ParseQuery for a rule, which can also select what is no
// entity: from: commits or from: removed (Graph.Derived runs those).
func ParseRule(m *yaml.Node, s *schema.Schema) (*Block, error) {
	t := s.Derived(scalar(yamlnode.Lookup(m, "from")))
	if t == nil {
		return ParseQuery(m, s, "rule")
	}
	b := &Block{Render: Render{Mode: RenderFull}, From: []*schema.Type{t}}
	return b, b.parseWhere(m, s)
}

// parseWhere reads m's where: into b.
func (b *Block) parseWhere(m *yaml.Node, s *schema.Schema) error {
	if where := yamlnode.Lookup(m, "where"); where != nil {
		cond, err := ParseCondition(where)
		if err != nil {
			return err
		}
		b.Where = cond
		// Compile now, so every schema error is reported while parsing.
		if _, _, err := Compile(s, b.From, cond, "q_"); err != nil {
			return err
		}
	}
	return nil
}

// parseFromTypes reads m's from: into a block's From, every type it stands for,
// and returns the types named as written; nil for any.
func parseFromTypes(m *yaml.Node, s *schema.Schema, what string) (*Block, []*schema.Type, error) {
	b := &Block{Render: Render{Mode: RenderFull}}
	from := yamlnode.Lookup(m, "from")
	if from == nil {
		return nil, nil, errorf(m, "%s has no from: <type>, from: [<type>, …] or from: any", what)
	}
	fromNodes := []*yaml.Node{from}
	if from.Kind == yaml.ScalarNode && from.Value == "any" {
		// Every entity type (DES-0015).
		fromNodes = nil
		for _, name := range s.TypeNames() {
			if !s.Types[name].Abstract {
				b.From = append(b.From, s.Types[name])
			}
		}
	}
	if from.Kind == yaml.SequenceNode {
		fromNodes = from.Content
		if len(fromNodes) == 0 {
			return nil, nil, errorf(from, "from: an empty list of types")
		}
	}
	var named []*schema.Type
	for _, n := range fromNodes {
		t := s.Types[scalar(n)]
		if t == nil {
			return nil, nil, errorf(n, "from: unknown type %q (types: %s)", n.Value, strings.Join(s.TypeNames(), ", "))
		}
		if slices.Contains(named, t) {
			return nil, nil, errorf(n, "from: %s is listed twice", t.Name)
		}
		named = append(named, t)
	}
	// A type stands for its subtypes too (DES-0010).
	for _, t := range named {
		for _, c := range s.Concrete(t) {
			if !slices.Contains(b.From, c) {
				b.From = append(b.From, c)
			}
		}
	}
	if len(fromNodes) > 0 && len(b.From) == 0 {
		return nil, nil, errorf(from, "from: %s is abstract and no type extends it, so it has no entities", named[0].Name)
	}
	return b, named, nil
}

func parseBlock(src string, s *schema.Schema, keys []string, what string) (*Block, error) {
	var doc yaml.Node
	if err := yamlnode.Unmarshal([]byte(src), 1, &doc); err != nil {
		return nil, yamlError(err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, &Error{Line: 1, Msg: "a " + what + " is a mapping with " + strings.Join(keys, ", ")}
	}
	m := doc.Content[0]
	if err := onlyKeys(m, "a "+what, keys...); err != nil {
		return nil, err
	}

	b, err := ParseQuery(m, s, what)
	if err != nil {
		return nil, err
	}

	if b.OrderBy, err = parseOrderBy(m, b.From); err != nil {
		return nil, err
	}

	if r := yamlnode.Lookup(m, "render"); r != nil {
		mode, field, _ := strings.Cut(scalar(r), ":")
		switch RenderMode(strings.TrimSpace(mode)) {
		case RenderFull, RenderID:
			if field != "" {
				return nil, errorf(r, "render: %s takes no field", mode)
			}
			b.Render.Mode = RenderMode(strings.TrimSpace(mode))
		case RenderField:
			field = strings.TrimSpace(field)
			if !slices.ContainsFunc(b.From, func(t *schema.Type) bool { return t.Field(field) != nil || facetOf(t, field) != nil }) {
				return nil, errorf(r, "render: %s", noField(b.From, field))
			}
			b.Render = Render{Mode: RenderField, Field: field}
		default:
			return nil, errorf(r, "render: unknown mode %q (expected full, id or field:<name>)", r.Value)
		}
	}
	if err := b.parseTemplates(m); err != nil {
		return nil, err
	}
	return b, nil
}

// parseTemplates reads template: or templates:.
func (b *Block) parseTemplates(m *yaml.Node) error {
	one, perType := yamlnode.Lookup(m, "template"), yamlnode.Lookup(m, "templates")
	switch {
	case one == nil && perType == nil:
		return nil
	case one != nil && perType != nil:
		return errorf(perType, "use template: (every result) or templates: (per type), not both")
	}
	key := "template"
	if perType != nil {
		key = "templates"
	}
	if b.Render.Mode != RenderFull {
		return errorf(yamlnode.Lookup(m, "render"), "%s: applies only to render: full, which embeds each result through a template", key)
	}
	name := func(n *yaml.Node) (string, error) {
		v := scalar(n)
		if n.Kind != yaml.ScalarNode || !IsTemplateName(v) {
			return "", errorf(n, "%s: %q is not a template name: named templates are lower-case kebab-case, as in templates/requirement-checklist.tmpl", key, v)
		}
		return v, nil
	}
	if one != nil {
		v, err := name(one)
		if err != nil {
			return err
		}
		b.Templates = []TemplateChoice{{Name: v, Line: one.Line}}
		return nil
	}
	if perType.Kind != yaml.MappingNode || len(perType.Content) == 0 {
		return errorf(perType, "templates: expected a mapping of type to template name, e.g. {Requirement: requirement-checklist}")
	}
	var selected []string
	for _, t := range b.From {
		selected = append(selected, t.Name)
	}
	for i := 0; i+1 < len(perType.Content); i += 2 {
		k, v := perType.Content[i], perType.Content[i+1]
		// A key may name a selected type or a type one extends.
		if !slices.ContainsFunc(b.From, func(t *schema.Type) bool { return t.IsA(k.Value) }) {
			return errorf(k, "templates: %s is not selected by from (%s)", k.Value, strings.Join(selected, ", "))
		}
		n, err := name(v)
		if err != nil {
			return err
		}
		b.Templates = append(b.Templates, TemplateChoice{Type: k.Value, Name: n, Line: v.Line})
	}
	return nil
}

// checkOrderField accepts a field that at least one selected type has, with
// at most one value wherever it is declared: sorting by a list or a
// many-link would have to pick one of its values.
func checkOrderField(types []*schema.Type, name string) error {
	if name == "id" {
		return nil
	}
	if name == "" {
		return fmt.Errorf("expected a field name")
	}
	found := false
	for _, t := range types {
		f := t.Field(name)
		if f == nil {
			continue
		}
		found = true
		if f.Kind == schema.List || (f.Kind == schema.Link && f.Cardinality != "one") {
			return fmt.Errorf("%q has several values and cannot order entities", name)
		}
	}
	if !found {
		return fmt.Errorf("%s", noField(types, name))
	}
	return nil
}

// noField says that no selected type has the field, listing the fields of a
// single type.
func noField(types []*schema.Type, name string) string {
	if len(types) == 1 {
		return fmt.Sprintf("%s has no field %q (fields: %s)", types[0].Name, name, fieldNames(types[0]))
	}
	return fmt.Sprintf("%s has a field %q", noneOf(types), name)
}

// parseOrderBy reads m's order_by: one field or a list, each one the types
// from selects can sort by.
func parseOrderBy(m *yaml.Node, from []*schema.Type) ([]string, error) {
	ob := yamlnode.Lookup(m, "order_by")
	if ob == nil {
		return nil, nil
	}
	nodes := []*yaml.Node{ob}
	if ob.Kind == yaml.SequenceNode {
		nodes = ob.Content
	}
	var out []string
	for _, n := range nodes {
		name := scalar(n)
		if err := checkOrderField(from, name); err != nil {
			return nil, errorf(n, "order_by: %v", err)
		}
		out = append(out, name)
	}
	return out, nil
}

func yamlError(err error) error {
	line, msg := yamlnode.ErrorLine(err)
	return &Error{Line: line, Msg: msg}
}

// Run returns the entities matching b, in order: by each order_by field
// ascending, entities without a value after those with one, then by ID.
func (g *Graph) Run(b *Block) ([]*model.Entity, error) {
	ids, err := g.Match(b.From, b.Where)
	if err != nil {
		return nil, err
	}
	out := make([]*model.Entity, len(ids))
	for i, id := range ids {
		out[i] = g.byID[id]
	}
	g.sortEntities(out, b.OrderBy)
	return out, nil
}

// sortEntities sorts out by each of orderBy's fields ascending, entities
// without a value after those with one, then by ID.
func (g *Graph) sortEntities(out []*model.Entity, orderBy []string) {
	keys := make(map[string][]datalog.Value, len(out))
	for _, e := range out {
		for _, name := range orderBy {
			keys[e.ID] = append(keys[e.ID], g.sortValue(e.ID, name))
		}
	}
	slices.SortStableFunc(out, func(a, b *model.Entity) int {
		for i := range keys[a.ID] {
			if c := compareSortValues(keys[a.ID][i], keys[b.ID][i]); c != 0 {
				return c
			}
		}
		return strings.Compare(a.ID, b.ID)
	})
}

// Match returns the IDs of the entities of the given types satisfying cond
// (nil for all), sorted.
func (g *Graph) Match(types []*schema.Type, cond *Condition) ([]string, error) {
	ms, err := g.Matches(types, cond)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.Entity.ID
	}
	return ids, nil
}

// Match is an entity a condition matched, with what matched it.
type Match struct {
	Entity *model.Entity
	// Items are the rows and linked entities the sub-queries among the
	// condition's top-level conditions matched (not those inside any_of),
	// in the order the sub-queries are written, then file order.
	Items []Item
}

// Item is a row or linked entity a sub-query matched, and where it is
// written: a row in the matched entity's file; a link value where the link
// is written, which for an incoming facet is the linking entity's file; an
// entity a sub-query on from found, at its id.
type Item struct {
	// Field is the sub-query's list, link or incoming facet; "" for a
	// sub-query on from.
	Field string
	// Row is the row's index from 0, for a list; -1 otherwise.
	Row int
	// ID is the linked entity, for a link or facet, or the entity a
	// sub-query on from found.
	ID   string
	Path string
	Line int
}

// Matches returns the entities of the given types satisfying cond (nil for
// all), sorted by ID, each with the items that matched it.
func (g *Graph) Matches(types []*schema.Type, cond *Condition) ([]Match, error) {
	cp, err := compile(g.Schema, types, cond, "q_")
	if err != nil {
		return nil, err
	}
	if err := g.use(cp.needs); err != nil {
		return nil, err
	}
	out, err := datalog.Eval(cp.prog, g.facts)
	if err != nil {
		return nil, err
	}
	var ms []Match
	index := map[string]int{}
	for _, tuple := range out.Relation(cp.match).Tuples() {
		index[tuple[0].S] = len(ms)
		ms = append(ms, Match{Entity: g.byID[tuple[0].S]})
	}
	for _, w := range cp.witnesses {
		found := map[int][]Item{}
		for _, tuple := range out.Relation(w.rel).Tuples() {
			i := index[tuple[0].S]
			found[i] = append(found[i], g.item(ms[i].Entity, w.test, tuple[1]))
		}
		for i, items := range found {
			slices.SortFunc(items, func(a, b Item) int {
				return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Row, b.Row), strings.Compare(a.ID, b.ID))
			})
			ms[i].Items = append(ms[i].Items, items...)
		}
	}
	return ms, nil
}

// item describes v, a row node, linked ID or other entity's ID that
// sub-query t matched on e.
func (g *Graph) item(e *model.Entity, t *Test, v datalog.Value) Item {
	field := t.Field.Field
	it := Item{Field: field, Row: -1, Path: e.Path}
	if t.From != nil {
		// Another entity, found by its type: placed at its own id.
		it.ID = v.S
		if other := g.byID[v.S]; other != nil {
			it.Path, it.Line = other.Path, other.IDLine()
		}
		return it
	}
	if v.Kind == datalog.Node {
		// RowNode: id/list/index; the list name and index have no slash.
		it.Row, _ = strconv.Atoi(v.S[strings.LastIndex(v.S, "/")+1:])
		if f := schema.Builtin(field); f != nil && f != schema.CodeBlocks {
			// A change or signature is no line of the file: placed at the entity's id.
			it.Line = e.IDLine()
			return it
		}
		if field == schema.CodeBlocks.Name {
			// A derived row: placed at its block's opening fence.
			if ts := g.facts.Lookup(RelField, v, datalog.String("line")); len(ts) > 0 {
				it.Line = int(ts[0][2].N)
			}
			return it
		}
		if list := written(e, field); list != nil && list.Kind == entity.List && it.Row < len(list.Items) {
			it.Line = list.Items[it.Row].Line
		}
		return it
	}
	it.ID = v.S
	if f := e.Schema.Field(field); f != nil {
		w := written(e, field)
		if it.Line = valueLine(w, it.ID); it.Line == 0 && t.Transitive && w != nil {
			// Reached through other entities, such as e itself around a
			// cycle: placed at e's link, where the walk starts (D8).
			it.Line = w.Line
			if w.Kind == entity.List && len(w.Items) > 0 {
				it.Line = w.Items[0].Line
			}
		}
		return it
	}
	// An incoming facet: the link is written on the linking entity, as a
	// field of its own or of one of its list rows.
	src := g.byID[it.ID]
	facet := facetOf(e.Schema, field)
	if src == nil || facet == nil {
		return it
	}
	it.Path = src.Path
	for _, fs := range facet.Sources {
		if fs.Type != src.Schema {
			continue
		}
		if fs.List == nil {
			if line := valueLine(written(src, fs.Field.Name), e.ID); line > 0 {
				it.Line = line
				return it
			}
			continue
		}
		if list := written(src, fs.List.Name); list != nil && list.Kind == entity.List {
			for _, row := range list.Items {
				if row.Kind != entity.Mapping {
					continue
				}
				if line := valueLine(row.Row.Value(fs.Field), e.ID); line > 0 {
					it.Line = line
					return it
				}
			}
		}
	}
	if t.Transitive {
		// Reached through other entities: src writes no link to e, so the
		// match is placed at e's own id.
		it.Path, it.Line = e.Path, e.IDLine()
	}
	return it
}

// written is what e's record writes for the field name, or nil.
func written(e *model.Entity, name string) *entity.Written {
	if v := e.Field(name); v != nil {
		return v.Written
	}
	return nil
}

// valueLine is the line of w, a link field's value, where it names id: the
// value, or the list item. 0 when it doesn't.
func valueLine(w *entity.Written, id string) int {
	switch {
	case w == nil:
	case w.Kind == entity.Text && w.Text == id:
		return w.Line
	case w.Kind == entity.List:
		for _, item := range w.Items {
			if item.Kind == entity.Text && item.Text == id {
				return item.Line
			}
		}
	}
	return 0
}

// sortValue is an entity's single value for an order_by field, or the zero
// Value when it has none.
func (g *Graph) sortValue(id, name string) datalog.Value {
	if name == "id" {
		return datalog.String(id)
	}
	e := datalog.String(id)
	n := datalog.String(name)
	for _, rel := range []string{RelField, RelLink} {
		if ts := g.facts.Lookup(rel, e, n); len(ts) > 0 {
			return ts[0][2]
		}
	}
	return datalog.Value{}
}

// compareSortValues orders values, missing ones last; values of different
// kinds (an invalid entry beside valid ones) order by kind.
func compareSortValues(a, b datalog.Value) int {
	switch {
	case a.Kind == 0 && b.Kind == 0:
		return 0
	case a.Kind == 0:
		return 1
	case b.Kind == 0:
		return -1
	case a.Kind != b.Kind:
		return int(a.Kind) - int(b.Kind)
	}
	c, _ := datalog.CompareValues(a, b)
	return c
}
