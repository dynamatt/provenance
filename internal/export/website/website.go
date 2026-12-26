// Package website is the static DHF website exporter (REQ-0073).
// Every link in the output is relative, so the site works from any host path
// or straight from disk, with no network access.
//
// Each entity renders through its project template (templates/<Type>.tmpl)
// or the built-in fallback; embeds are spliced in with their headings shifted
// to their depth; the result is wrapped in the layout (templates/_layout.tmpl
// or built-in). The main page renders through templates/_index.tmpl or the
// built-in index.
package website

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/export"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/markdown"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
	"github.com/dynamatt/provenance/internal/tmpl"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

//go:embed assets/style.css
var styleCSS []byte

// Exporter renders the website format.
type Exporter struct {
	withoutImages bool
}

func New() *Exporter { return &Exporter{} }

// WithoutImages is an exporter that checks each image a page shows exists
// but doesn't copy it into the site, for diff, which compares images by
// their git object hash rather than holding them (DES-0056). The site's
// images are then keys with no bytes.
func WithoutImages() *Exporter { return &Exporter{withoutImages: true} }

// safeID matches IDs usable as a file name on every platform.
var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func (e *Exporter) Export(in *export.Input) (export.Files, error) {
	return e.run(in, newChecker(true))
}

// run renders the site, reporting every problem to check (Check). An
// export's checker stops it at the first problem that stops an export,
// which run returns; a check's records it and rendering goes on, so the
// error returned is then only a failure to read the repository.
func (e *Exporter) run(in *export.Input, check *checker) (export.Files, error) {
	for _, ent := range in.Entities {
		if !safeID.MatchString(ent.ID) {
			if err := check.report(Problem{Check: "schema/id-format", Path: ent.Path, Line: ent.IDLine(), Entity: ent.ID,
				Msg: fmt.Sprintf("ID %s cannot be used as a page name (letters, digits, '.', '_' and '-' only)", ent.ID),
				Err: fmt.Errorf("%s: ID %q cannot be used as a page name (letters, digits, '.', '_' and '-' only)", ent.Path, ent.ID)}); err != nil {
				return nil, err
			}
		}
	}
	ts, err := loadTemplates(in.Repo.Files(), in.Schema, check)
	if err != nil {
		return nil, err
	}
	s := &site{
		component: in.Repo.Component,
		repoFS:    in.Repo.Files(),
		noImages:  e.withoutImages,
		templates: ts,
		data:      tmpl.NewModel(in.Schema, in.Entities),
		graph:     in.Graph,
		scope:     in.Scope,
		git:       in.Git,
		signed:    signedFiles(in.Ledger),
		founding:  foundingData(in.Ledger),
		inputs:    map[string]history.Inputs{},
		byID:      make(map[string]*model.Entity, len(in.Entities)),
		files:     export.Files{"style.css": ts.style},
		check:     check,
		tags:      map[string]map[string]written{},
		own:       map[string]pageAnchors{},
	}
	for _, ent := range in.Entities {
		s.byID[ent.ID] = ent
	}
	s.setupTypePages(in.Tables, in.Entities, in.Scope.Has)
	// Every entity's data carries its git stamps, embedded or not: a
	// template naming .LastChangedSHA must render wherever it is used.
	for _, ent := range in.Entities {
		var in history.Inputs
		if s.git != nil {
			if in, err = s.pageInputs(ent); err != nil {
				return nil, err
			}
		}
		last, revs := s.git.Page(in)
		m := s.data.ByID[ent.ID]
		m["LastChangedSHA"], m["Revisions"] = last, revisionData(revs)
		m["Signatures"] = signatureData(ent.ID, s.graph.Signatures(ent))
	}

	var inScope []*model.Entity
	for _, ent := range in.Entities {
		if in.Scope.Has(ent.ID) {
			inScope = append(inScope, ent)
		}
	}
	// Every page is rendered, then numbered, before any is finished: a
	// reference can show the number its target has on another page.
	var pages []*pageOut
	// An entity scope's entity is the main page, rendered through its own
	// template (DES-0033); otherwise the index lists the scope.
	if root := in.Scope.RootEntity(); root != nil {
		content, data, err := s.renderPage(root, "entities/")
		if err := s.failed(err); err != nil {
			return nil, err
		}
		pages = append(pages, &pageOut{path: "index.html", title: pageTitle(root), content: content, stamps: data, about: root.ID, kind: "index", typ: root.Type, linkBase: "entities/"})
	} else {
		index, err := s.renderIndex(inScope)
		if err := s.failed(err); err != nil {
			return nil, err
		}
		last, revs := s.git.Page(s.indexInputs(inScope))
		stamps := entityData{"LastChangedSHA": last, "Revisions": revisionData(revs)}
		pages = append(pages, &pageOut{path: "index.html", title: in.Repo.Component.Name, content: index, stamps: stamps, kind: "index", linkBase: "entities/"})
	}
	for _, ent := range inScope {
		if !s.hasPage(ent.ID) {
			continue // shown on its type's page
		}
		content, data, err := s.renderPage(ent, "")
		if err := s.failed(err); err != nil {
			return nil, err
		}
		pages = append(pages, &pageOut{path: "entities/" + ent.ID + ".html", root: "../", title: pageTitle(ent), content: content, stamps: data, about: ent.ID, kind: "entity", typ: ent.Type, own: true})
	}
	for _, typ := range s.typePages() {
		var stamps entityData
		if s.git != nil {
			in, err := s.typePageInputs(typ)
			if err != nil {
				return nil, err
			}
			last, revs := s.git.Page(in)
			stamps = entityData{"LastChangedSHA": last, "Revisions": revisionData(revs)}
		}
		if stamps == nil {
			stamps = entityData{}
		}
		stamps["Signatures"] = s.typePageSignatures(typ)
		content, err := s.renderTypePage(typ)
		if err := s.failed(err); err != nil {
			return nil, err
		}
		pages = append(pages, &pageOut{path: "entities/" + typ + ".html", root: "../", title: typ, content: content, stamps: stamps, kind: "type", typ: typ})
	}
	for _, p := range pages {
		p.content, p.anchors = s.prepare(p.content, p.about)
		if p.own {
			s.own[p.about] = p.anchors
		}
	}
	for _, p := range pages {
		content, err := s.resolve(p.content, p.anchors, p.linkBase)
		if err != nil {
			return nil, err
		}
		if err := s.failed(s.page(p, content)); err != nil {
			return nil, err
		}
	}
	if err := s.checkUnseen(); err != nil {
		return nil, err
	}
	return s.files, nil
}

// pageOut is a rendered page waiting to be finished: numbered (prepare),
// then its references resolved (resolve), then wrapped in the layout.
type pageOut struct {
	path, root, title string
	content           string
	stamps            entityData
	// about is the entity the page is about, "" for the index and type
	// pages; own is true for its own page in entities/. kind and typ are
	// the layout's .Page and .Type.
	about    string
	kind     string
	typ      string
	own      bool
	linkBase string // from the page to the entity pages
	anchors  pageAnchors
}

// pageInputs are what e's page shows (DES-0023): the entities its
// dependency walk pulls in and those their calculated fields read, the
// images it shows, every entity of the types its queries select, the
// schema of the types it renders, and the templates it renders through:
// the layout, the type template of each entity shown in full (a path that
// does not exist yet still counts, so adding one is a change) and the
// named templates its queries choose, and _cite.tmpl when it cites
// anything; and the ledger's entries covering any of those entities, whose
// signatures the page or a status it shows is from. When the page lists its citations, or a _cite.tmpl renders
// them, the entities it cites are inputs too. The stylesheet is a
// separate file, so it is not an input of any page.
func (s *site) pageInputs(e *model.Entity) (history.Inputs, error) {
	if in, ok := s.inputs[e.ID]; ok {
		return in, nil
	}
	deps, err := s.graph.Dependencies(e)
	if err != nil {
		return history.Inputs{}, err
	}
	paths := map[string]bool{
		".component":                   true,
		templatesDir + "/_layout.tmpl": true,
	}
	ids := map[string]bool{}
	for _, id := range append(slices.Clone(deps.IDs), deps.Read...) {
		ids[s.byID[id].Identity()] = true
		s.schemaFiles(s.byID[id].Schema, paths)
	}
	for id := range ids {
		for _, p := range s.signed[id] {
			paths[p] = true
		}
	}
	for _, id := range deps.Full {
		paths[templatesDir+"/"+s.byID[id].Type+".tmpl"] = true
	}
	for _, name := range deps.Templates {
		paths[templatesDir+"/"+name+".tmpl"] = true
	}
	for _, a := range deps.Assets {
		paths[a] = true
	}
	if len(deps.Cited) > 0 {
		paths[templatesDir+"/_cite.tmpl"] = true
	}
	if s.listsCitations(e) || s.templates.cite != nil {
		for _, id := range deps.Cited {
			if ent := s.byID[id]; ent != nil {
				ids[ent.Identity()] = true
				s.schemaFiles(ent.Schema, paths)
			}
		}
	}
	in := history.Inputs{Entities: slices.Sorted(maps.Keys(ids)), Paths: slices.Sorted(maps.Keys(paths)), Types: deps.Types}
	s.inputs[e.ID] = in
	return in, nil
}

// schemaFiles adds the files declaring t: its own, and the records its lists
// use.
func (s *site) schemaFiles(t *schema.Type, paths map[string]bool) {
	paths[t.File] = true
	for _, f := range t.Fields {
		if f.Record != "" {
			if r := s.graph.Schema.Records[f.Record]; r != nil {
				paths[r.File] = true
			}
		}
	}
}

// indexInputs are what the index page shows: every entity in scope, with
// the schema of their types, the index template and the layout.
func (s *site) indexInputs(entities []*model.Entity) history.Inputs {
	paths := map[string]bool{
		".component":                   true,
		templatesDir + "/_layout.tmpl": true,
		templatesDir + "/_index.tmpl":  true,
	}
	var ids []string
	for _, e := range entities {
		ids = append(ids, e.Identity())
		s.schemaFiles(e.Schema, paths)
	}
	slices.Sort(ids)
	return history.Inputs{Entities: ids, Paths: slices.Sorted(maps.Keys(paths))}
}

// revisionData is revision history as template data, newest first.
func revisionData(revs []*history.Commit) []entityData {
	out := []entityData{}
	for _, c := range revs {
		out = append(out, entityData{
			"SHA": c.SHA, "Short": history.Short(c.SHA), "Date": c.Date,
			"Author": c.Author, "Subject": c.Subject, "Tags": c.Tags,
		})
	}
	return out
}

// signatureData is an entity's signatures as template data (DES-0031).
func signatureData(id string, sigs []query.Signature) []entityData {
	out := []entityData{}
	for _, g := range sigs {
		out = append(out, entityData{"Entity": id, "Entry": g.Entry, "Signer": g.Signer, "Name": g.Name,
			"Date": g.Date, "Time": g.Time, "Meaning": g.Meaning, "Role": g.Role, "Commit": g.Commit})
	}
	return out
}

func signedFiles(l *ledger.Ledger) map[string][]string {
	if l == nil {
		return nil
	}
	return l.Files()
}

// foundingData is the ledger's founding entry, for a reader to compare
// with a copy kept elsewhere; nil with no ledger.
func foundingData(l *ledger.Ledger) entityData {
	if l == nil || l.Founding == nil {
		return nil
	}
	e := l.Founding.Entry
	return entityData{"Entry": l.Founding.Hash, "Signer": e.Signer.ID, "Name": e.Signer.Name}
}

func pageTitle(e *model.Entity) string {
	if t := e.Title(); t != "" {
		return e.ID + " " + t
	}
	return e.ID
}

type site struct {
	component repo.Component
	repoFS    fs.FS // the repository's files, for images
	noImages  bool  // check images exist, but don't copy them
	templates *templateSet
	data      *tmpl.Model
	graph     *query.Graph
	scope     *export.Scope
	git       *export.Git
	// signed are the ledger's files covering each entity, by identity, and
	// founding its founding entry as the layout sees it.
	signed   map[string][]string
	founding entityData
	inputs   map[string]history.Inputs // page inputs by entity ID
	serial   int                       // numbers caption placeholders
	// refs are the references to tags and captions, by their placeholder's
	// number; tags the tags and caption ids each entity writes; own the
	// anchors of each entity's own page (references.go).
	refs  []ref
	tags  map[string]map[string]written
	own   map[string]pageAnchors
	byID  map[string]*model.Entity
	files export.Files
	// cites collects the citations of the page being rendered, during its
	// first render; pageData is the page's own entity data, with its
	// citations, and cited those citations by ID, during its second.
	cites    *citations
	pageData entityData
	cited    map[string]entityData
	// check is where rendering reports the problems it finds.
	check *checker
	typeSite
}

// citations are the IDs a page cites, in order of first citation.
type citations struct {
	ids  []string
	seen map[string]bool
}

func (c *citations) add(id string) {
	if !c.seen[id] {
		c.seen[id] = true
		c.ids = append(c.ids, id)
	}
}

// citesField matches a template that may read .Citations; a false match
// (a comment) only adds page inputs.
var citesField = regexp.MustCompile(`\.Citations\b`)

// listsCitations reports whether e's page may list its citations: its type
// template or the layout reads .Citations. The built-in templates do not.
func (s *site) listsCitations(e *model.Entity) bool {
	if citesField.MatchString(s.templates.layout.text) {
		return true
	}
	t, ok := s.templates.types[e.Type]
	return ok && citesField.MatchString(t.text)
}

// renderPage renders e as the entity a page is about (DES-0046). A page
// that cites anything is rendered twice: the first render collects its
// citations, in order of first citation; the second renders with them
// known, as e's .Citations and to _cite.tmpl. The data returned is e's, with .Citations, for
// the layout.
func (s *site) renderPage(e *model.Entity, linkBase string) (string, entityData, error) {
	// The page's captions are known once it has rendered: from its second
	// render when it cites anything, which repeats the first.
	defer s.check.pageEnd()
	s.check.pageStart()
	chain := []*model.Entity{e}
	s.cites = &citations{seen: map[string]bool{}}
	content, err := s.renderEntity(e, chain, "", linkBase)
	cites := s.cites
	s.cites = nil
	data := s.data.ByID[e.ID]
	if err != nil || len(cites.ids) == 0 {
		return content, data, err
	}
	data = maps.Clone(data)
	list := s.data.Citations(cites.ids)
	data["Citations"] = list
	s.pageData, s.cited = data, map[string]entityData{}
	for _, c := range list {
		s.cited[c["ID"].(string)] = c
	}
	s.check.pageStart()
	content, err = s.renderEntity(e, chain, "", linkBase)
	s.pageData, s.cited = nil, nil
	return content, data, err
}

// layoutData is what the layout template receives.
type layoutData struct {
	// Title is the page title; Root the relative path from the page to the
	// site root ("" or "../"), for the stylesheet and site links.
	Title     string
	Root      string
	Component repo.Component
	// Content is the page's rendered content, also available to the layout
	// as {{template "content" .}}.
	Content template.HTML
	// Git stamps (DES-0021, DES-0023), all empty outside a git repository:
	// HEAD's commit, the DHF content hash, and for this page the last
	// commit that changed what it shows and the commits that did.
	GitSHA         string
	ContentHash    string
	LastChangedSHA string
	Revisions      []entityData
	// Signatures are those of the entity the page is about, or of every
	// entity a type page shows; Founding the ledger's founding entry, nil
	// with no ledger: .Entry, .Signer and .Name.
	Signatures []entityData
	Founding   entityData
	// Citations are what the page cites (DES-0046), as on its entity; none
	// on the site index.
	Citations []entityData
	// Page is what kind of page this is: "entity" (an entity's own page),
	// "index" (the main page) or "type" (a type's page, DES-0054). Type is
	// the type of the entity the page is about, or the type a type page
	// shows; Entity the ID of the entity it is about. Both are "" when
	// there is none. The built-in layout writes all three on <body> as
	// data-page, data-type and data-entity, for the stylesheet.
	Page   string
	Type   string
	Entity string
}

// page wraps content in the layout and stores it at path. stamps holds the
// page's LastChangedSHA, Revisions, Signatures and Citations.
func (s *site) page(p *pageOut, content string) error {
	path, root, title, stamps := p.path, p.root, p.title, p.stamps
	ctx := &renderCtx{site: s, linkBase: root + "entities/"}
	t, err := parse(s.templates.layout, ctx.funcs())
	if err == nil {
		_, err = t.New("content").Parse(`{{.Content}}`)
	}
	if err != nil {
		return templateError(err)
	}
	var b bytes.Buffer
	d := layoutData{Title: title, Root: root, Component: s.component, Content: template.HTML(content), Page: p.kind, Type: p.typ, Entity: p.about, Founding: s.founding}
	if s.git != nil {
		d.GitSHA, d.ContentHash = s.git.SHA, s.git.ContentHash
	}
	d.LastChangedSHA, _ = stamps["LastChangedSHA"].(string)
	d.Revisions, _ = stamps["Revisions"].([]entityData)
	d.Signatures, _ = stamps["Signatures"].([]entityData)
	d.Citations, _ = stamps["Citations"].([]entityData)
	if err := t.Execute(&b, d); err != nil {
		return templateError(err)
	}
	s.files[path] = b.Bytes()
	return nil
}

// indexData is what the index template receives.
type indexData struct {
	Component repo.Component
	// Types groups every entity (as template data) by type, types in name
	// order and entities by ID.
	Types []typeGroup
}

type typeGroup struct {
	Type     string
	Entities []entityData
	// File is the CSV file the type's entities are read from, as a row's
	// .File without .Line; nil for a type of entity files.
	File entityData
	// Page is the type's page, relative to the main page, for a type
	// with pages: false (DES-0054); "" for any other.
	Page string
}

func (s *site) renderIndex(entities []*model.Entity) (string, error) {
	byType := map[string][]entityData{}
	for _, e := range entities {
		byType[e.Type] = append(byType[e.Type], s.data.ByID[e.ID])
	}
	d := indexData{Component: s.component}
	for _, t := range slices.Sorted(maps.Keys(byType)) {
		g := typeGroup{Type: t, Entities: byType[t]}
		if table := s.typeSite.tables[t]; table != nil {
			g.File = tmpl.TableFile(table)
		}
		if href := s.typePageHref(t); href != "" {
			g.Page = "entities/" + href
		}
		d.Types = append(d.Types, g)
	}

	ctx := &renderCtx{site: s, linkBase: "entities/"}
	t, err := parse(s.templates.index, ctx.funcs())
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return "", templateError(err)
	}
	return b.String(), nil
}

// renderCtx is the state of rendering one entity: the chain of entities
// being rendered, outermost first, for embed cycle detection; where links
// point from; the rendered embeds awaiting splicing; and the Markdown being
// converted, to place query errors in the file.
type renderCtx struct {
	site      *site
	chain     []*model.Entity
	linkBase  string
	fragments []string
	source    string
	cite      *template.Template // _cite.tmpl, parsed on first use
	// lineAt, while a caption's text is converted, is the caption's line
	// in the file, where problems in its text are reported.
	lineAt int
}

// entity is the entity being rendered, whose Markdown is being converted:
// the last in the chain. It is nil on the index and in the layout, which
// render no entity.
func (ctx *renderCtx) entity() *model.Entity {
	if len(ctx.chain) == 0 {
		return nil
	}
	return ctx.chain[len(ctx.chain)-1]
}

// renderEntity renders e through the named template (a query's choice,
// already checked to exist), else its project type template, else the
// built-in fallback, with embeds spliced in. Headings are relative to e:
// <h1> is its top level. chain ends with e.
//
// linkBase is the relative path from the page to the entity pages: "" on an
// entity page, "entities/" when rendered on the main page.
func (s *site) renderEntity(e *model.Entity, chain []*model.Entity, named, linkBase string) (string, error) {
	ctx := &renderCtx{site: s, chain: chain, linkBase: linkBase}
	var b bytes.Buffer
	src, overlays, ok := s.templates.forType(e.Schema)
	if named != "" {
		src, ok = s.templates.named[named]
		overlays = nil
	}
	data := s.data.ByID[e.ID]
	if len(chain) == 1 && s.pageData != nil {
		data = s.pageData // the page's own entity, with its citations
	}
	if ok {
		t, err := parse(src, ctx.funcs())
		if err == nil {
			err = layer(t, overlays)
		}
		if err != nil {
			return "", err
		}
		if err := t.Execute(&b, data); err != nil {
			return "", templateError(err)
		}
	} else {
		t, err := template.New("").Funcs(fallbackFuncs).Funcs(ctx.funcs()).Funcs(template.FuncMap{"ref": ctx.ref}).ParseFS(templateFS,
			"templates/values.tmpl", "templates/entity-body.tmpl")
		if err != nil {
			return "", err
		}
		if err := layer(t, overlays); err != nil {
			return "", err
		}
		view := entityView(e)
		view.Data = data
		if _, ok := e.Record.(*entity.Row); ok {
			view.RowFile = s.data.ByID[e.ID]["File"]
		}
		if err := t.ExecuteTemplate(&b, "entity", view); err != nil {
			return "", templateError(err)
		}
	}
	return splice(b.String(), ctx.fragments)
}

// funcs are the template functions bound to this render.
func (ctx *renderCtx) funcs() template.FuncMap {
	l := ctx.linker()
	return template.FuncMap{
		"markdown":  ctx.markdown,
		"link":      l.Link,
		"href":      l.Href,
		"title":     l.Title,
		"isa":       l.IsA,
		"collect":   tmpl.Collect,
		"titlecase": tmpl.TitleCase,
		"short":     history.Short,
	}
}

// linker links from the page being rendered to the entity pages in the
// export's scope.
func (ctx *renderCtx) linker() tmpl.Linker {
	return tmpl.Linker{Base: ctx.linkBase, HasPage: ctx.site.hasPage, ShownOn: ctx.site.shownOn, Schema: ctx.site.graph.Schema}
}

// markdown converts entity Markdown, resolving wikilinks against the site.
// An absent field (nil) renders as nothing.
func (ctx *renderCtx) markdown(v any) (template.HTML, error) {
	src, ok := v.(string)
	if v == nil || (ok && src == "") {
		return "", nil
	}
	if !ok {
		return "", fmt.Errorf("markdown: want text, got %T", v)
	}
	prev := ctx.source
	ctx.source = src
	defer func() { ctx.source = prev }()
	r := &resolver{ctx: ctx}
	out, errs := markdown.ConvertAll(src, r, r.options())
	for _, err := range errs {
		exportErr := err
		var me *markdown.Error
		if e := ctx.entity(); errors.As(err, &me) && e != nil {
			exportErr = &ContentError{Path: e.Path, Line: e.TextFileLine(src, me.Line), Entity: e.ID, Msg: me.Msg}
		}
		if err := ctx.markdownProblem(err, exportErr); err != nil {
			return "", err
		}
	}
	return template.HTML(out), nil
}

// anchor writes a link with the given class to target's page showing text,
// or, when target is outside the export's scope, the text alone (Requirements
// Spec §7: the plain citable ID for an ID).
func (ctx *renderCtx) anchor(w io.StringWriter, class string, target *model.Entity, text string) {
	ctx.linker().Anchor(w, class, target.ID, target.Title(), text)
}

// ref renders one link target for the built-in templates: a link, the bare
// ID marked unresolved, or the plain ID outside the scope.
func (ctx *renderCtx) ref(id string, e *model.Entity) template.HTML {
	if e == nil {
		return template.HTML(tmpl.UnresolvedHTML(id, "unresolved"))
	}
	var b strings.Builder
	ctx.anchor(&b, "id", e, id)
	return template.HTML(b.String())
}

// Built-in fallback rendering.

// entityPage is the fallback rendering of one entity: a table of its fields
// in schema order, then its body.
type entityPage struct {
	*model.Entity
	// Fields excludes the body field, which is rendered below the table.
	Fields    []*model.Value
	BodyField *model.Value
	// RowFile is a CSV row's .File, nil for an entity file (DES-0053).
	RowFile any
	// Data is the entity as project templates see it, the dot of the
	// blocks a subtype's template may fill (DES-0031).
	Data any
}

func entityView(e *model.Entity) entityPage {
	p := entityPage{Entity: e}
	for _, v := range e.Fields {
		if v.Field == e.Schema.BodyField {
			p.BodyField = v
			continue
		}
		p.Fields = append(p.Fields, v)
	}
	return p
}

var fallbackFuncs = template.FuncMap{
	// kind is the field's kind, or for a calculated value the kind of
	// value its formula gave.
	"kind": func(v *model.Value) string {
		if v.Field.Kind == schema.Calculated && v.Result != "" {
			return string(v.Result)
		}
		return string(v.Field.Kind)
	},
	"number": formatNumber,
	// label is how a field is labelled: its friendly_name, else its name
	// as written (DES-0010). A facet is labelled by its reverse_name.
	"label": func(f *schema.Field) string { return f.Label() },
}

func formatNumber(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// entityData is an entity as a template sees it (DES-0030).
type entityData = tmpl.Data
