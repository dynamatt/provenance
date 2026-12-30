package validate

import (
	"fmt"
	"io"
)

// WriteText writes the text report (DES-0049): one line per violation,
//
//	path:line: severity [rule] message (ENTITY-ID)
//
// then a line when rules were skipped, one naming the entry the signature
// ledger starts from, then the summary. A violation about a commit has the
// commit in place of the path.
func (r *Report) WriteText(w io.Writer) error {
	for _, v := range r.Violations {
		if _, err := fmt.Fprintln(w, textLine(v)); err != nil {
			return err
		}
	}
	if r.RulesSkipped > 0 {
		if _, err := fmt.Fprintf(w, "%s not run: the schema has errors\n", plural(r.RulesSkipped, "rule")); err != nil {
			return err
		}
	}
	if r.Founding != "" {
		if _, err := fmt.Fprintf(w, "signatures: founded by entry %s, %s\n", r.Founding, r.Founder); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, r.Summary())
	return err
}

// Summary is the report's last line, e.g. "2 errors, 1 warning".
func (r *Report) Summary() string {
	return plural(r.Errors(), "error") + ", " + plural(r.Warnings(), "warning")
}

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
