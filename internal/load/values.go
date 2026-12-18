package load

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/compare"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
)

// values is history.Values from the sources: each version's files read
// by the sources its own schema gives, typed by that schema and compared
// as diff compares them (DES-0058). A schema is read once per version of
// the schema folder.
type values struct {
	schemas map[string]*schema.Schema
	// ids are the IDs Markdown files declare, by git object hash, so a
	// file is parsed once however many versions hold it.
	ids map[string]string
}

func newValues() *values {
	return &values{schemas: map[string]*schema.Schema{}, ids: map[string]string{}}
}

var _ history.Values = (*values)(nil)

// version is one version's entities by identity (DES-0059): typed when
// its schema reads them, otherwise as parsed.
type version struct {
	typed  map[string]*model.Entity
	parsed map[string]*entity.Entity
	texts  map[string]string
	// resolve gives the identity of the entity an ID names at the
	// version, for links to be compared by.
	resolve compare.Resolve
}

func (v *values) Compare(before, after history.Version) ([]history.EntityChange, error) {
	a, err := v.read(before)
	if err != nil {
		return nil, err
	}
	b, err := v.read(after)
	if err != nil {
		return nil, err
	}
	var ids []string
	for id := range a.parsed {
		ids = append(ids, id)
	}
	for id := range b.parsed {
		if a.parsed[id] == nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	var out []history.EntityChange
	for _, id := range ids {
		pa, pb := a.parsed[id], b.parsed[id]
		switch {
		case pa == nil:
			fields := set(b.typed[id])
			if b.typed[id] == nil {
				fields = written(pb)
			}
			out = append(out, history.EntityChange{ID: pb.ID, Identity: id, Type: pb.Type, Kind: history.Added, Fields: fields})
		case pb == nil:
			out = append(out, history.EntityChange{ID: pa.ID, Identity: id, Type: pa.Type, Kind: history.Removed})
		default:
			fields, same := differ(a, b, id)
			if same {
				continue
			}
			out = append(out, history.EntityChange{ID: pb.ID, Identity: id, Type: pb.Type, Kind: history.ChangedKind, Fields: fields})
		}
	}
	return out, nil
}

// differ compares an entity both versions hold: the own fields whose
// values differ, id first when its ID does, and whether none does. Links
// are compared by their targets' identities, so renaming a target is no
// change (DES-0059). When either version's schema
// can't type it, such as an old commit's that today's Provenance doesn't
// read, it differs when its source writes it differently, and the fields
// are the names whose values are written differently.
func differ(a, b *version, id string) ([]string, bool) {
	ta, tb := a.typed[id], b.typed[id]
	var fields []string
	if a.parsed[id].ID != b.parsed[id].ID {
		fields = append(fields, "id")
	}
	if ta == nil || tb == nil {
		if a.texts[id] == b.texts[id] && a.parsed[id].Type == b.parsed[id].Type {
			return nil, true
		}
		fields = append(fields, writtenDiffer(a.parsed[id], b.parsed[id])...)
		return fields, len(fields) == 0
	}
	if ta.Type != tb.Type {
		fields = append(fields, "type")
	}
	for _, f := range compare.Resolved(ta, tb, a.resolve, b.resolve) {
		if !f.Derived && !slices.Contains(fields, f.Name) {
			fields = append(fields, f.Name)
		}
	}
	return fields, len(fields) == 0
}

// set lists the own fields an added entity gives a value, and its body.
func set(e *model.Entity) []string {
	if e == nil {
		return nil
	}
	var out []string
	for _, v := range e.Fields {
		if v.Field.Kind == schema.Calculated || v.Blank() {
			continue
		}
		out = append(out, v.Field.Name)
	}
	if e.Body != "" {
		out = append(out, "body")
	}
	return out
}

// written lists the names an untyped entity writes values for, and its
// body.
func written(e *entity.Entity) []string {
	var out []string
	for _, k := range e.Record.Keys() {
		if k.Set && k.Name != "id" && k.Name != "type" {
			out = append(out, k.Name)
		}
	}
	if body, _ := e.Record.Body(); strings.TrimSpace(body) != "" {
		out = append(out, "body")
	}
	return out
}

// writtenDiffer lists the names whose values two untyped versions write
// differently, whitespace aside, and the body.
func writtenDiffer(a, b *entity.Entity) []string {
	text := func(e *entity.Entity, name string) string {
		w := e.Record.Value(&schema.Field{Name: name})
		if w == nil {
			return ""
		}
		return strings.Join(strings.Fields(w.SourceText()), " ")
	}
	var out []string
	seen := map[string]bool{}
	for _, e := range []*entity.Entity{b, a} {
		for _, k := range e.Record.Keys() {
			if seen[k.Name] || k.Name == "id" || k.Name == "type" {
				continue
			}
			seen[k.Name] = true
			if text(a, k.Name) != text(b, k.Name) {
				out = append(out, k.Name)
			}
		}
	}
	if a.Type != b.Type {
		out = append([]string{"type"}, out...)
	}
	ba, _ := a.Record.Body()
	bb, _ := b.Record.Body()
	if strings.Join(strings.Fields(ba), " ") != strings.Join(strings.Fields(bb), " ") {
		out = append(out, "body")
	}
	return out
}

// read parses and types the entities of a version's paths.
func (v *values) read(ver history.Version) (*version, error) {
	out := &version{typed: map[string]*model.Entity{}, parsed: map[string]*entity.Entity{}, texts: map[string]string{}}
	if ver.FS == nil || len(ver.Paths) == 0 {
		return out, nil
	}
	out.resolve = v.resolver(ver.FS)
	s, err := v.schema(ver.FS)
	if err != nil {
		return nil, err
	}
	srcs := []Source{markdown{}}
	if s != nil {
		srcs = sources(s)
	}
	// The folders the version's own .component ignores hold no entities;
	// a .component that doesn't read ignores none.
	c, _ := repo.ReadComponent(ver.FS)
	for _, p := range ver.Paths {
		if c.Ignored(p) {
			continue
		}
		data := func() ([]byte, error) { return fs.ReadFile(ver.FS, p) }
		for _, src := range srcs {
			ents, ok, err := src.Parse(p, data)
			if errors.Is(err, fs.ErrNotExist) {
				break
			}
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			texts, _, err := src.Entities(p, data)
			if err != nil {
				return nil, err
			}
			for _, fe := range texts {
				out.texts[entity.Identity(p, fe.ID)] = fe.Text
			}
			for _, e := range ents {
				key := e.Identity()
				if out.parsed[key] != nil {
					continue // a duplicate identity: the first is the entity
				}
				out.parsed[key] = e
				if s == nil || s.Types[e.Type] == nil {
					continue
				}
				typed, err := model.Build(s, []*entity.Entity{e})
				if err != nil {
					return nil, err
				}
				out.typed[key] = typed[0]
			}
			break
		}
	}
	return out, nil
}

// resolver gives the identity of the entity an ID names at the version
// fsys holds (DES-0059), reading the version's Markdown files the first
// time a link is compared. An ID no file declares, such as a CSV row's,
// whose identity is its ID, or one two files declare, is compared as
// written.
func (v *values) resolver(fsys fs.FS) compare.Resolve {
	var index map[string]string
	return func(id string) string {
		if index == nil {
			index = v.index(fsys)
		}
		if ident := index[id]; ident != "" {
			return ident
		}
		return id
	}
}

// index maps each ID a Markdown entity file of fsys declares to its
// identity, "" for an ID two files declare. It walks as the Markdown
// source does; a file it can't read declares nothing.
func (v *values) index(fsys fs.FS) map[string]string {
	out := map[string]string{}
	c, _ := repo.ReadComponent(fsys)
	skipped := map[string]bool{}
	for _, d := range entity.ConfigDirs {
		skipped[d] = true
	}
	_ = fs.WalkDir(fsys, ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel != "." && (d.Name() == ".git" || skipped[rel] || checkout(fsys, rel)) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(path.Ext(rel), ".md") || c.Ignored(rel) {
			return nil
		}
		hash, err := history.BlobHash(fsys, rel)
		if err != nil {
			return nil
		}
		id, ok := v.ids[hash]
		if !ok {
			if b, err := fs.ReadFile(fsys, rel); err == nil {
				if e, _ := entity.Parse(rel, b); e != nil {
					id = e.ID
				}
			}
			v.ids[hash] = id
		}
		if id == "" {
			return nil
		}
		if _, dup := out[id]; dup {
			out[id] = ""
			return nil
		}
		out[id] = entity.Identity(rel, id)
		return nil
	})
	return out
}

// schema is the schema a version's files declare; nil when it has none or
// it has problems, whose entities are then compared as written.
func (v *values) schema(fsys fs.FS) (*schema.Schema, error) {
	key, err := history.DirKey(fsys, "schema")
	if err != nil {
		return nil, err
	}
	if s, ok := v.schemas[key]; ok {
		return s, nil
	}
	s, problems, err := schema.ReadFS(fsys)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		s = nil
	}
	v.schemas[key] = s
	return s, nil
}
