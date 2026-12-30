// Package validate runs the checks of provenance validate and reports their
// violations (DES-0048, DES-0049). A problem with the repository's content,
// a file that cannot be loaded included, is a violation; only a problem with
// the tool or its invocation is an error.
package validate

import (
	"cmp"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/export"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/problem"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
	"github.com/dynamatt/provenance/internal/tmpl"
)

// Severity is how a violation affects the gate: errors fail it, warnings
// are reported without failing it (REQ-0055).
type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Violation is one problem, placed at a file and line (DES-0048).
type Violation struct {
	// Rule is a rule's ID, or a built-in check's, e.g. "content/frontmatter".
	Rule     string
	Severity Severity
	Message  string
	// Entity is the ID of the entity the violation is about, or "".
	Entity string
	// Path is slash-separated and relative to the repository root.
	Path string
	// Line is 0 when the problem has no line, such as an empty file.
	Line int
	// Commit is the full hash of the commit the violation is about, in
	// place of a file (DES-0061); "" for every other.
	Commit string
}

// Report is the outcome of validating a repository.
type Report struct {
	// Violations are sorted by path, line, rule and message.
	Violations []Violation
	// RulesSkipped counts the rules not run because the schema they are
	// checked against has errors.
	RulesSkipped int
	// Rules are every rule file, in file name order, run or skipped.
	Rules []RuleInfo

	// Founding is the entry the signature ledger starts from, "" when there
	// is none, and Founder who made it, for a reader to compare with a copy
	// kept elsewhere (DES-0040).
	Founding, Founder string

	// For report templates: the repository's root and component, and
	// every entity's template data by ID (nil when the schema has errors).
	root      string
	component repo.Component
	history   func() (*load.History, error)
	entities  map[string]tmpl.Data
	schema    *schema.Schema
}

// Errors counts the error-severity violations.
func (r *Report) Errors() int { return r.count(Error) }

// Warnings counts the warning-severity violations.
func (r *Report) Warnings() int { return r.count(Warning) }

func (r *Report) count(s Severity) int {
	n := 0
	for _, v := range r.Violations {
		if v.Severity == s {
			n++
		}
	}
	return n
}

func (r *Report) add(v Violation) { r.Violations = append(r.Violations, v) }

func (r *Report) sort() {
	slices.SortStableFunc(r.Violations, func(a, b Violation) int {
		return cmp.Or(
			strings.Compare(a.Path, b.Path),
			cmp.Compare(a.Line, b.Line),
			strings.Compare(a.Rule, b.Rule),
			strings.Compare(a.Message, b.Message),
		)
	})
}

// RulesDir is the folder of rule files at the repository root (DES-0016).
const RulesDir = "rules"

// Run validates the repository rp, checking it against every exporter in
// exporters as an export would render it. Every problem is reported, not
// just the first (REQ-0038). err is an I/O error: the repository could not
// be read.
func Run(rp *repo.Repo, exporters *export.Registry) (*Report, error) {
	return RunCommitsFrom(rp, exporters, "")
}

// RunCommitsFrom is Run with rules on commits reading the history of rev
// in place of HEAD's (DES-0061).
func RunCommitsFrom(rp *repo.Repo, exporters *export.Registry, rev string) (*Report, error) {
	root := rp.Root
	r := &Report{root: root, component: rp.Component}
	res, err := load.LoadCommitsFrom(rp, rev)
	if err != nil {
		return nil, err
	}
	r.history = res.History
	if err := res.MergedDuplicates(); err != nil {
		return nil, err
	}
	r.loadProblems(res)
	changed, err := res.IdentityChanged()
	if err != nil {
		return nil, err
	}
	for _, p := range changed {
		r.add(violation(p))
	}
	if res.SchemaBroken {
		if r.RulesSkipped, err = r.skipRules(root, "the schema has errors"); err != nil {
			return nil, err
		}
	} else {
		r.schemaChecks(res.Schema, res.Parsed)
		r.conformance(res.Schema, res.Entities)
		r.format(res.Schema, res.Parsed)
		if err := r.signatures(res); err != nil {
			return nil, err
		}
		if err := r.content(res.Input(), exporters); err != nil {
			return nil, err
		}
		if err := r.rules(root, res.Schema, res.Graph); err != nil {
			return nil, err
		}
		r.entities = tmpl.NewModel(res.Schema, res.Entities).ByID
		r.schema = res.Schema
	}
	r.sort()
	// Report templates are checked against everything else found.
	if err := r.checkReports(); err != nil {
		return nil, err
	}
	r.sort()
	return r, nil
}

// violation is p as validate reports it.
func violation(p problem.Problem) Violation {
	sev := Error
	if p.Warning {
		sev = Warning
	}
	return Violation{Rule: p.Check, Severity: sev, Message: p.Msg, Entity: p.Entity, Path: p.Path, Line: p.Line}
}

// loadProblems reports what loading found, each under its built-in check.
func (r *Report) loadProblems(res *load.Result) {
	for _, p := range res.Problems {
		r.add(violation(p))
	}
}

// content reports what would stop an export, and what it would show as a
// gap, found by rendering as each exporter does (export.Exporter.Check).
func (r *Report) content(in *export.Input, exporters *export.Registry) error {
	for _, exp := range exporters.Exporters() {
		problems, err := exp.Check(in)
		if err != nil {
			return err
		}
		for _, p := range problems {
			r.add(violation(p))
		}
	}
	return nil
}
