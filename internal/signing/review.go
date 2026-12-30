package signing

import (
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/dynamatt/provenance/internal/configuration"
	"github.com/dynamatt/provenance/internal/diff"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/model"
)

// Review writes what e covers, with what changed in each entity since the
// newest approval of it (DES-0041): what the signer reads before giving
// the passphrase.
func (p *Project) Review(w io.Writer, e *ledger.Entry) error {
	fmt.Fprintf(w, "%s (%s) signs %s of commit %s\nas %s, in the role %s\n", e.Signer.Name, e.Signer.ID, plural(len(e.Items), "item"), history.Short(e.Commit), e.Meaning, e.Role)
	if e.Withdraws != "" {
		fmt.Fprintf(w, "withdrawing entry %s for:\n", e.Withdraws)
		for _, it := range e.Items {
			fmt.Fprintf(w, "  %s\n", name(it))
		}
		return nil
	}
	if e.Items[0].Configuration != "" {
		return p.reviewConfiguration(w, e.Items[0])
	}
	commits := map[string]*load.Result{} // nil for one that can't be read
	for _, it := range e.Items {
		fmt.Fprintln(w)
		if it.Fingerprint == ledger.Removed {
			fmt.Fprintf(w, "%s  removed\n", name(it))
			continue
		}
		m := find(p.Head, it.Identity)
		fmt.Fprintf(w, "%s  %s  %s\n", m.ID, m.Type, m.Title())
		was := p.Head.Ledger.Newest(it.Identity)
		switch {
		case was == nil:
			fmt.Fprintln(w, "  never signed before; whole:")
			if err := p.whole(w, m); err != nil {
				return err
			}
			continue
		case was.Item.Fingerprint == it.Fingerprint:
			fmt.Fprintf(w, "  unchanged since %s\n", signedOn(was.Record))
			continue
		}
		commit := was.Record.Entry.Commit
		old, read := commits[commit]
		if !read {
			// A commit gone, or beyond a shallow clone's edge, leaves nil.
			if r, err := load.At(p.repo, p.h, commit); err == nil && r.Err() == nil {
				old = r
			}
			commits[commit] = old
		}
		if old != nil {
			if om := find(old, it.Identity); om != nil {
				if fp, err := old.Fingerprint(om); err == nil && fp == was.Item.Fingerprint {
					fmt.Fprintf(w, "  changed since %s:\n", signedOn(was.Record))
					if err := changes(w, old, p.Head, om, m); err != nil {
						return err
					}
					continue
				}
			}
		}
		fmt.Fprintf(w, "  changed since %s, but git no longer has what was signed in commit %s; whole:\n", signedOn(was.Record), history.Short(commit))
		if err := p.whole(w, m); err != nil {
			return err
		}
	}
	return nil
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

func name(it ledger.Item) string {
	if it.Configuration != "" {
		return "the configuration"
	}
	return it.ID + "  " + it.Type
}

func signedOn(r *ledger.Record) string {
	return fmt.Sprintf("%s signed it as %s on %s", r.Entry.Signer.Name, r.Entry.Meaning, r.Time.Format("2006-01-02"))
}

// changes writes how an entity differs, as diff's text output does.
func changes(w io.Writer, old, new *load.Result, om, m *model.Entity) error {
	d, err := diff.Compare(diff.NewSide("", "", "", old), diff.NewSide("", "", "", new), map[string]bool{om.ID: true, m.ID: true})
	if err != nil {
		return err
	}
	d.Files = nil
	out, err := d.BuiltinText()
	if err != nil {
		return err
	}
	// Its first line names the sides and its last counts the entities.
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 3 {
		indent(w, strings.Join(lines[2:len(lines)-1], "\n"))
		return nil
	}
	fmt.Fprintln(w, "  only an image it shows, or what its queries find")
	return nil
}

func indent(w io.Writer, text string) {
	for line := range strings.SplitSeq(strings.TrimRight(text, "\n"), "\n") {
		fmt.Fprintln(w, "  "+line)
	}
}

// whole writes m as its file has it.
func (p *Project) whole(w io.Writer, m *model.Entity) error {
	fes, err := p.Head.Content().Entities(m.Path, func() ([]byte, error) { return fs.ReadFile(p.Head.Repo.Files(), m.Path) })
	if err != nil {
		return err
	}
	for _, fe := range fes {
		if fe.ID == m.ID {
			for line := range strings.SplitSeq(strings.TrimRight(strings.ReplaceAll(fe.Text, "\r\n", "\n"), "\n"), "\n") {
				fmt.Fprintln(w, "  | "+line)
			}
		}
	}
	return nil
}

func (p *Project) reviewConfiguration(w io.Writer, it ledger.Item) error {
	approved := p.Head.Ledger.Configuration()
	if approved == nil {
		fmt.Fprintf(w, "\nthe configuration, never approved before; read each of its %s:\n", plural(len(it.Files), "file"))
		for _, f := range it.Files {
			fmt.Fprintf(w, "  %s\n", f.Path)
		}
		return nil
	}
	was := approved.Entry.Items[0]
	diffs := configuration.Differences(was.Files, it.Files)
	if len(diffs) == 0 {
		fmt.Fprintf(w, "\nthe configuration, unchanged since %s\n", signedOn(approved))
		return nil
	}
	fmt.Fprintf(w, "\nthe configuration, changed since %s:\n", signedOn(approved))
	old, err := p.h.Tree(approved.Entry.Commit)
	held := false
	if err == nil {
		fp, _, err := configuration.Of(old)
		held = err == nil && fp == was.Configuration
	}
	if !held {
		fmt.Fprintf(w, "git no longer has what was approved in commit %s, so each file is whole\n", history.Short(approved.Entry.Commit))
	}
	for _, d := range diffs {
		var a, b []byte
		if held && d.Kind != "added" {
			if a, err = configuration.Read(old, d.Path); err != nil {
				return err
			}
		}
		if d.Kind != "removed" {
			if b, err = configuration.Read(p.Head.Repo.Files(), d.Path); err != nil {
				return err
			}
		}
		fmt.Fprintf(w, "  %s  %s\n", d.Path, d.Kind)
		for _, l := range diff.Lines(a, b) {
			mark := map[diff.Op]string{diff.Added: "+", diff.Removed: "-", diff.Skipped: "@"}[l.Op]
			if mark == "" {
				mark = " "
			}
			fmt.Fprintln(w, strings.TrimRight("    "+mark+" "+l.Text, " "))
		}
	}
	return nil
}
