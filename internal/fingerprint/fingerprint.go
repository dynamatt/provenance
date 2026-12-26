// Package fingerprint computes what a signature approves: an entity's
// content fingerprint, provenance-entity-v1 (DES-0060). It covers the
// entity's identity, type and every value it holds, typed, so formatting
// alone never changes it, with links as their targets' identities, so a
// rename doesn't either.
package fingerprint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/dynamatt/provenance/internal/assets"
	"github.com/dynamatt/provenance/internal/compare"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/schema"
)

// Version names the algorithm, and is the first line of what it hashes.
const Version = "provenance-entity-v1"

// Error is an entity that has no fingerprint, because something it shows
// can't be read: a query block that can't be run, or a missing image.
type Error struct {
	Entity string
	Err    error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Entity, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

// Of is e's fingerprint, "sha256:" and the digest in lower-case hex, with
// its queries run in g and its images read from files. An entity showing
// something that can't be read is an *Error.
func Of(g *query.Graph, files fs.FS, e *model.Entity) (string, error) {
	b, err := Canonical(g, files, e)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// Canonical is the bytes Of hashes: Version and a newline, then tokens,
// each a tag, a NUL, the value's length in bytes in decimal, a NUL and the
// value. DES-0060 lists them. Every list is preceded by its length, so no
// two contents write the same bytes.
func Canonical(g *query.Graph, files fs.FS, e *model.Entity) ([]byte, error) {
	w := &writer{g: g, files: files, e: e}
	w.b.WriteString(Version + "\n")
	w.token("identity", e.Identity())
	w.token("type", e.Type)
	if err := w.fields(e.Fields); err != nil {
		return nil, &Error{Entity: e.ID, Err: err}
	}
	if e.Body != "" {
		w.token("body", "")
		if err := w.text(e.Body); err != nil {
			return nil, &Error{Entity: e.ID, Err: err}
		}
	}
	return w.b.Bytes(), nil
}

type writer struct {
	b     bytes.Buffer
	g     *query.Graph
	files fs.FS
	e     *model.Entity
}

func (w *writer) token(tag, value string) {
	fmt.Fprintf(&w.b, "%s\x00%d\x00%s", tag, len(value), value)
}

func (w *writer) count(tag string, n int) { w.token(tag, strconv.Itoa(n)) }

// identity is the identity of the entity id names, or id as written when
// it names none.
func (w *writer) identity(id string) string {
	if t := w.g.Entity(id); t != nil {
		return t.Identity()
	}
	return id
}

// fields writes the values that are set, by field name, so neither the
// schema's order nor a new optional field changes a fingerprint. A
// calculated field is left out: its inputs are covered where they are
// written.
func (w *writer) fields(values []*model.Value) error {
	var set []*model.Value
	for _, v := range values {
		if v.Field.Kind != schema.Calculated && !v.Blank() {
			set = append(set, v)
		}
	}
	slices.SortFunc(set, func(a, b *model.Value) int { return strings.Compare(a.Field.Name, b.Field.Name) })
	w.count("fields", len(set))
	for _, v := range set {
		w.token("field", v.Field.Name)
		if err := w.value(v); err != nil {
			return err
		}
	}
	return nil
}

func (w *writer) value(v *model.Value) error {
	switch {
	case !v.Present:
		w.token("blank", "")
		return nil
	case v.Invalid:
		w.token("invalid", v.Raw)
		return nil
	}
	switch v.Field.Kind {
	case schema.String, schema.Enum:
		w.token("text", v.Str)
	case schema.Text:
		return w.text(v.Str)
	case schema.Date:
		w.token("date", v.Str)
	case schema.Number:
		n := v.Num
		if n == 0 {
			n = 0 // -0 is 0
		}
		w.token("number", strconv.FormatFloat(n, 'f', -1, 64))
	case schema.Boolean:
		w.token("boolean", strconv.FormatBool(v.Bool))
	case schema.Link:
		w.links("links", v.IDs)
	case schema.Query:
		w.token("query", query.QueryText(v.Query))
		w.results(v.IDs)
	case schema.List:
		if v.Field.Elem != nil {
			w.count("items", len(v.Items))
			for _, item := range v.Items {
				if err := w.value(item); err != nil {
					return err
				}
			}
			return nil
		}
		w.count("rows", len(v.Rows))
		for _, row := range v.Rows {
			if err := w.fields(row); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("field %s: no canonical form for type %s", v.Field.Name, v.Field.Kind)
	}
	return nil
}

func (w *writer) links(tag string, ids []string) {
	w.count(tag, len(ids))
	for _, id := range ids {
		w.token("identity", w.identity(id))
	}
}

// results writes the entities a query returned, in identity order: which
// they are is approved, not the order a value of theirs puts them in.
func (w *writer) results(ids []string) {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = w.identity(id)
	}
	slices.Sort(out)
	w.count("results", len(out))
	for _, id := range out {
		w.token("identity", id)
	}
}

// text writes a Markdown text, its wikilinks and embeds as identities,
// then what it shows that isn't written in it: each query block's results
// and each image's content.
func (w *writer) text(s string) error {
	w.token("text", compare.ResolveText(w.identity, s))
	refs, err := w.e.Record.Refs(s)
	if err != nil {
		return err
	}
	w.count("queries", len(refs.Queries))
	for _, b := range refs.Queries {
		q, err := query.ParseBlock(b.Source, w.g.Schema)
		if err != nil {
			return query.BlockFileError(w.e, s, b.Line, err)
		}
		found, err := w.g.Run(q)
		if err != nil {
			return query.BlockFileError(w.e, s, b.Line, err)
		}
		ids := make([]string, len(found))
		for i, e := range found {
			ids[i] = e.ID
		}
		w.results(ids)
	}
	images := slices.Clone(refs.Assets)
	slices.Sort(images)
	images = slices.Compact(images)
	w.count("images", len(images))
	for _, p := range images {
		data, err := assets.Read(w.files, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		w.token("image", hex.EncodeToString(sum[:]))
	}
	return nil
}
