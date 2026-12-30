package query

import (
	"errors"
	"fmt"

	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/schema"
)

// Signs is a row of the signer type's signs: (DES-0039), what a role may
// sign with a meaning.
type Signs struct {
	schema.RoleMeaning
	*Block
	Line int
}

// ParseSigns reads the rows of the schema's signs:, none when it has none.
// The error joins an *Error for each row that can't be read. A signs: under
// which nobody could approve a signer is one too.
func ParseSigns(s *schema.Schema) ([]Signs, error) {
	if s.Signer == nil || s.Signer.Signs == nil {
		return nil, nil
	}
	var out []Signs
	var errs []error
	approves := map[string]bool{}
	for _, row := range s.Signer.Signs {
		b, err := ParseQuery(row.Query, s, "signs")
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, Signs{row.RoleMeaning, b, row.Query.Line})
		if row.RoleMeaning == s.Signer.ApprovedBy {
			for _, t := range b.From {
				approves[t.Name] = true
			}
		}
	}
	if len(errs) == 0 {
		for _, t := range s.Concrete(s.Signer.Type) {
			if !approves[t.Name] {
				by := s.Signer.ApprovedBy
				errs = append(errs, &Error{Line: s.Signer.SignsLine, Msg: fmt.Sprintf("signs: no row lets the role %s sign %s as %s, so approved_by could approve no signer", by.Role, t.Name, by.Meaning)})
			}
		}
	}
	return out, errors.Join(errs...)
}

// Allows reports whether row lets e be signed now.
func (g *Graph) Allows(row Signs, e *model.Entity) (bool, error) {
	if !row.Takes(e.Type) {
		return false, nil
	}
	if row.Where == nil {
		return true, nil
	}
	ids, err := g.Match([]*schema.Type{e.Schema}, row.Where)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if id == e.ID {
			return true, nil
		}
	}
	return false, nil
}

// Takes reports whether row is of entities of the type named.
func (s Signs) Takes(name string) bool {
	for _, t := range s.From {
		if t.Name == name {
			return true
		}
	}
	return false
}
