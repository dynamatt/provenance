package validate

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/schema"
)

// The schema conformance checks (DES-0048): the schema's own declarations,
// then every entity against its type.

// declared is a field declaration with the file it is written in.
type declared struct {
	path string
	f    *schema.Field
}

// declaredFields lists every field declaration once, in a stable order:
// each type's fields and the sub-fields of its inline lists, in its file,
// then each record's fields, in the record's file.
func declaredFields(s *schema.Schema) []declared {
	var out []declared
	for _, tn := range s.TypeNames() {
		t := s.Types[tn]
		for _, f := range t.Declared {
			out = append(out, declared{t.File, f})
			if f.Kind == schema.List && f.Record == "" {
				for _, sub := range f.Fields {
					out = append(out, declared{t.File, sub})
				}
			}
		}
	}
	for _, rn := range slices.Sorted(maps.Keys(s.Records)) {
		r := s.Records[rn]
		for _, f := range r.Fields {
			out = append(out, declared{r.File, f})
		}
	}
	return out
}

// schemaChecks reports problems in the schema's declarations that do not
// stop it loading, and declarations nothing uses.
func (r *Report) schemaChecks(s *schema.Schema, entities []*entity.Entity) {
	fields := declaredFields(s)
	enumsUsed, recordsUsed, targeted := map[string]bool{}, map[string]bool{}, map[string]bool{}
	if s.Signer != nil {
		enumsUsed[s.Signer.Meanings] = true
	}
	for _, d := range fields {
		f := d.f
		enumsUsed[f.EnumName] = true
		if f.Elem != nil {
			enumsUsed[f.Elem.EnumName] = true
		}
		recordsUsed[f.Record] = true
		if f.Kind != schema.Link {
			continue
		}
		for _, tn := range f.Target {
			targeted[tn] = true
			if s.Types[tn] == nil {
				r.add(Violation{Rule: "schema/link-target", Severity: Error, Path: d.path, Line: f.Line,
					Message: fmt.Sprintf("field %q: target %q is not a declared type (declared: %s)", f.Name, tn, strings.Join(s.TypeNames(), ", "))})
			}
		}
	}

	for _, p := range query.FormulaProblems(s) {
		var path string
		if p.List != nil {
			path = p.Type.Owner(p.List).File
		} else {
			path = p.Type.Owner(p.Field).File
		}
		if p.List != nil && p.List.Record != "" {
			path = s.Records[p.List.Record].File
		}
		r.add(Violation{Rule: "schema/formula", Severity: Error, Path: path, Line: p.Field.Line,
			Message: fmt.Sprintf("field %q: %s", p.Field.Name, p.Msg)})
	}

	if _, err := query.ParseSigns(s); err != nil {
		for _, err := range err.(interface{ Unwrap() []error }).Unwrap() {
			v := Violation{Rule: "schema/signs", Severity: Error, Path: s.Signer.Type.File, Line: s.Signer.Line, Message: err.Error()}
			var qe *query.Error
			if errors.As(err, &qe) {
				v.Line, v.Message = qe.Line, qe.Msg
			}
			r.add(v)
		}
	}

	prefixes := map[string][]*schema.Type{}
	for _, tn := range s.TypeNames() {
		t := s.Types[tn]
		switch {
		case t.Abstract, t.ManualIDs:
		case t.IDPrefix == "":
			r.add(Violation{Rule: "schema/id-format", Severity: Error, Path: t.File, Line: t.Line,
				Message: fmt.Sprintf("type %s has no id_prefix, so its IDs cannot be checked", t.Name)})
		case t.PrefixType == t:
			// A subtype numbering in its parent's series shares the prefix
			// declared once, up its chain (DES-0007).
			prefixes[t.IDPrefix] = append(prefixes[t.IDPrefix], t)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(prefixes)) {
		types := prefixes[p]
		for _, t := range types {
			for _, o := range types {
				if o != t {
					r.add(Violation{Rule: "schema/id-format", Severity: Error, Path: t.File, Line: t.Line,
						Message: fmt.Sprintf("type %s has the id_prefix %s, which %s (%s) also has", t.Name, p, o.Name, o.File)})
				}
			}
		}
	}

	// A type has entities when it or a subtype does.
	hasEntities := map[string]bool{}
	for _, e := range entities {
		hasEntities[e.Type] = true
		if t := s.Types[e.Type]; t != nil {
			for _, a := range t.Ancestors() {
				hasEntities[a.Name] = true
			}
		}
	}
	for _, en := range slices.Sorted(maps.Keys(s.Enums)) {
		if e := s.Enums[en]; !enumsUsed[en] {
			r.add(Violation{Rule: "schema/unused-enum", Severity: Warning, Path: e.File, Line: e.Line,
				Message: fmt.Sprintf("enum %s is not used by any field", en)})
		}
	}
	for _, rn := range slices.Sorted(maps.Keys(s.Records)) {
		if rec := s.Records[rn]; !recordsUsed[rn] {
			r.add(Violation{Rule: "schema/unused-record", Severity: Warning, Path: rec.File, Line: rec.Line,
				Message: fmt.Sprintf("record %s is not used by any list", rn)})
		}
	}
	// A type in a chain of links is part of the design even before it has
	// entities: the last artefact in a chain links out and is never a target.
	for _, tn := range s.TypeNames() {
		if t := s.Types[tn]; !hasEntities[tn] && !targeted[tn] && !linksOut(t) {
			r.add(Violation{Rule: "schema/unused-type", Severity: Warning, Path: t.File, Line: t.Line,
				Message: fmt.Sprintf("type %s has no entities and no links to or from it", tn)})
		}
	}
}

// linksOut reports whether t has a link field, on itself or its list rows.
func linksOut(t *schema.Type) bool {
	for _, f := range t.Fields {
		if f.Kind == schema.Link {
			return true
		}
		for _, sub := range f.Fields {
			if sub.Kind == schema.Link {
				return true
			}
		}
	}
	return false
}

// conformance checks every typed entity against its type. Their calculated
// values were evaluated when they were loaded, so a value a formula cannot
// give is reported; one whose formula is broken is reported once, on the
// schema.
func (r *Report) conformance(s *schema.Schema, typed []*model.Entity) {
	broken := map[*schema.Field]bool{}
	for _, p := range query.FormulaProblems(s) {
		broken[p.Field] = true
	}
	for _, e := range typed {
		c := &entityCheck{r: r, s: s, e: e, broken: broken}
		c.id()
		c.keys()
		for _, v := range e.Fields {
			c.value(v)
		}
	}
}

type entityCheck struct {
	r      *Report
	s      *schema.Schema
	e      *model.Entity
	broken map[*schema.Field]bool
}

func (c *entityCheck) add(rule string, line int, format string, args ...any) {
	c.r.add(Violation{Rule: rule, Severity: Error, Entity: c.e.ID, Path: c.e.Path, Line: line, Message: fmt.Sprintf(format, args...)})
}

// id checks the ID is the type's prefix and a number of at least four
// digits (REQ-0013, DES-0007). A row of a CSV file keeps the ID written in
// its ID column, as its source system gave it, which must only start with
// the prefix and a hyphen (DES-0053).
func (c *entityCheck) id() {
	if c.e.Schema.ManualIDs {
		// A name the author writes (DES-0007), never a file's identity
		// (DES-0059).
		if !schema.ManualID.MatchString(c.e.ID) || entity.IsIdentity(c.e.ID) {
			c.add("schema/id-format", c.e.IDLine(), "ID %s is not a manual ID of a %s: lower-case letters, digits and hyphens, starting with a letter, and not twelve hex digits", c.e.ID, c.e.Schema.Name)
		}
		return
	}
	p := c.e.Schema.IDPrefix
	if p == "" {
		return // reported on the schema
	}
	if c.e.Schema.Source != nil {
		if !strings.HasPrefix(c.e.ID, p+"-") || len(c.e.ID) == len(p)+1 {
			c.add("schema/id-format", c.e.IDLine(), "ID %s does not start with %s-, the prefix of a %s ID", c.e.ID, p, c.e.Schema.Name)
		}
		return
	}
	if !regexp.MustCompile(`^` + regexp.QuoteMeta(p) + `-[0-9]{4,}$`).MatchString(c.e.ID) {
		c.add("schema/id-format", c.e.IDLine(), "ID %s is not %s-NNNN, the form of a %s ID", c.e.ID, p, c.e.Schema.Name)
	}
}

// keys checks every name the record writes is a field it may set.
func (c *entityCheck) keys() {
	t := c.e.Schema
	for _, k := range c.e.Record.Keys() {
		name := k.Name
		if name == "id" || name == "type" {
			continue
		}
		f := t.Field(name)
		switch {
		case f == nil:
			c.add("schema/unknown-field", k.Line, "%s", c.unknownField(name))
		case f.Kind == schema.Calculated:
			c.add("schema/calculated-set", k.Line, "%s is calculated (%s); it cannot be written in the file", name, f.Formula)
		case f == t.BodyField:
			c.add("schema/unknown-field", k.Line, "%s is the Markdown body below the frontmatter, not a frontmatter field", name)
		}
	}
}

func (c *entityCheck) unknownField(name string) string {
	t := c.e.Schema
	for _, fc := range t.Facets {
		if fc.Name != name {
			continue
		}
		var from []string
		for _, src := range fc.Sources {
			// An inherited link is named once, on the type declaring it.
			at := src.Type.Owner(src.Field)
			if src.List != nil {
				at = src.Type.Owner(src.List)
			}
			if name := at.Name + "." + src.Field.Name; !slices.Contains(from, name) {
				from = append(from, name)
			}
		}
		return fmt.Sprintf("%s is derived from %s, set on the linking entity; a %s does not store it", name, strings.Join(from, ", "), t.Name)
	}
	var names []string
	for _, f := range t.Fields {
		if f != t.BodyField && f.Kind != schema.Calculated {
			names = append(names, f.Name)
		}
	}
	return fmt.Sprintf("%s has no field %q (fields: %s)", t.Name, name, strings.Join(names, ", "))
}

// value checks one field's value: required, of its type, in its enum, and
// for a list each row or item.
func (c *entityCheck) value(v *model.Value) {
	f := v.Field
	w := v.Written
	switch {
	case f.Kind == schema.Calculated:
		if v.Invalid && !c.broken[f] {
			c.add("schema/invalid-value", c.e.IDLine(), "%s: %s", f.Name, v.Problem)
		}
		return
	case f.Kind == schema.Query && v.Invalid:
		// A query that cannot run, at its line (DES-0032).
		line := v.ProblemLine
		if line == 0 && v.Written != nil {
			line = v.Written.Line
		}
		c.add("schema/query", line, "%s: %s", f.Name, v.Problem)
		return
	case f.Required && v.Blank():
		c.add("schema/required", c.e.IDLine(), "required field %s is not set", f.Name)
		return
	case !v.Present || w == nil:
		return
	}
	c.check(f.Name, w, v)
	if f.Kind != schema.List || v.Invalid {
		return
	}
	for i, item := range v.Items {
		c.check(fmt.Sprintf("%s item %d", f.Name, i+1), w.Items[i], item)
	}
	for i, row := range v.Rows {
		c.row(fmt.Sprintf("%s row %d", f.Name, i+1), f, w.Items[i], row)
	}
}

// check reports a present value that is not of its type, not in its enum,
// or a link to no entity or to one of a type its field doesn't allow.
func (c *entityCheck) check(label string, w *entity.Written, v *model.Value) {
	switch {
	case v.Invalid:
		c.add("schema/invalid-value", w.Line, "%s: %s, got %s", label, v.Problem, v.Raw)
	case v.Field.Kind == schema.Enum:
		if e := c.s.Enums[v.Field.EnumName]; e != nil && !slices.Contains(e.Values, v.Str) {
			c.add("schema/enum-value", w.Line, "%s: %q is not one of %s: %s", label, v.Str, e.Name, strings.Join(e.Values, ", "))
		}
	case v.Field.Kind == schema.Link:
		for i, id := range v.IDs {
			line := w.Line
			if w.Kind == entity.List {
				line = w.Items[i].Line
			}
			switch t := v.Targets[i]; {
			case t == nil:
				c.add("links/unresolved", line, "%s: no entity %s", label, id)
			case len(v.Field.Target) > 0 && !slices.Contains(v.Field.Targets, t.Type):
				c.add("links/target-type", line, "%s: %s is of type %s, but %s links only to %s", label, id, t.Type, v.Field.Name, strings.Join(v.Field.Target, ", "))
			}
		}
	}
}

// row checks one list row, written as w: its keys, and each sub-field's
// value.
func (c *entityCheck) row(label string, list *schema.Field, w *entity.Written, row model.Row) {
	for _, k := range w.Row.Keys() {
		var sub *schema.Field
		for _, f := range list.Fields {
			if f.Name == k.Name {
				sub = f
			}
		}
		switch {
		case sub == nil:
			var names []string
			for _, f := range list.Fields {
				if f.Kind != schema.Calculated {
					names = append(names, f.Name)
				}
			}
			c.add("schema/list-row", k.Line, "%s: no sub-field %q (sub-fields: %s)", label, k.Name, strings.Join(names, ", "))
		case sub.Kind == schema.Calculated:
			c.add("schema/calculated-set", k.Line, "%s: %s is calculated (%s); it cannot be written in the file", label, sub.Name, sub.Formula)
		}
	}
	for _, cell := range row {
		sub := cell.Field
		switch {
		case sub.Kind == schema.Calculated:
			if cell.Invalid && !c.broken[sub] {
				c.add("schema/invalid-value", w.Line, "%s: %s: %s", label, sub.Name, cell.Problem)
			}
		case sub.Required && cell.Blank():
			c.add("schema/required", w.Line, "%s: required sub-field %s is not set", label, sub.Name)
		case cell.Present && cell.Written != nil:
			c.check(label+": "+sub.Name, cell.Written, cell)
		}
	}
}
