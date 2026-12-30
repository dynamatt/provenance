package validate

import (
	"fmt"
	"strings"

	"github.com/dynamatt/provenance/internal/configuration"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/repo"
)

// signatures reports what is wrong with the ledger (DES-0040) and with the
// configuration's approval (DES-0062). Whether an entity has the
// signatures it needs is a rule's to say; that the rules themselves are
// approved can't be, since whoever edits the rules could delete it.
func (r *Report) signatures(res *load.Result) error {
	l := res.Ledger
	if l.Empty() {
		return nil
	}
	if f := l.Founding; f != nil {
		r.Founding, r.Founder = f.Hash, fmt.Sprintf("%s (%s)", f.Entry.Signer.Name, f.Entry.Signer.ID)
	}
	for _, rec := range l.Records {
		switch {
		case rec.Invalid != "":
			r.add(Violation{Rule: "signature/entry", Severity: Error, Path: rec.Path(), Message: rec.Invalid})
		case rec.Discounted != "":
			r.add(Violation{Rule: "signature/not-counted", Severity: Warning, Path: rec.Path(), Message: rec.Discounted})
		}
	}
	for _, id := range res.Unsettled {
		e := res.Graph.Entity(id)
		r.add(Violation{Rule: "signature/unsettled", Severity: Error, Entity: id, Path: e.Path, Line: e.IDLine(),
			Message: "its own signatures change what it shows, so none of them counts: have its queries read no value that depends on them"})
	}

	now, files, err := configuration.Of(res.Repo.Files())
	if err != nil {
		return err
	}
	approved := l.Configuration()
	const how = "; someone who approves the configuration signs it with provenance sign --configuration"
	if approved == nil {
		r.add(Violation{Rule: "signature/configuration-unapproved", Severity: Error, Path: repo.ComponentFile,
			Message: "the project has signatures, and its schema, rules and templates were never approved" + how})
		return nil
	}
	it := approved.Entry.Items[0]
	if it.Configuration == now {
		return nil
	}
	for _, d := range configuration.Differences(it.Files, files) {
		r.add(Violation{Rule: "signature/configuration-unapproved", Severity: Error, Path: d.Path,
			Message: fmt.Sprintf("%s since the configuration was approved on %s by %s%s", strings.TrimSpace(d.Kind), approved.Time.Format("2006-01-02"), approved.Entry.Signer.Name, how)})
	}
	return nil
}
