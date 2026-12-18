package cli

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ids"
	"github.com/dynamatt/provenance/internal/load"
	idrefs "github.com/dynamatt/provenance/internal/refs"
	"github.com/dynamatt/provenance/internal/repo"
)

// runRename rewrites an entity's ID and every structured reference to it
// in place (DES-0008), leaving the files for the author to review and
// commit. It changes nothing, lists why and exits 1 when a plain-text
// mention, a CSV file or, for an ID two entities share, a reference whose
// side can't be told would need a decision a flag records.
func runRename(c *cobra.Command, args []string) error {
	name := commandName(c)
	flag := func(f string) bool { v, _ := c.Flags().GetBool(f); return v }
	next, check := flag("next"), flag("check")
	includeText, skipText := flag("include-text"), flag("skip-text")
	includeCSV, leaveAmbiguous := flag("include-csv"), flag("leave-ambiguous")
	against, _ := c.Flags().GetString("against")
	switch {
	case next == (len(args) == 2):
		return exitcode.Usage(fmt.Errorf("%s: give the new ID or --next, not both", name))
	case includeText && skipText:
		return exitcode.Usage(fmt.Errorf("%s: --include-text and --skip-text contradict each other", name))
	case against != "" && !next:
		return exitcode.Usage(fmt.Errorf("%s: --against goes with --next", name))
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	res, err := load.Load(rp)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if res.SchemaBroken {
		return fmt.Errorf("%s: the schema has errors; run provenance validate", name)
	}
	all := append(slices.Clone(res.Parsed), res.Duplicates...)

	// The entity: by ID, or by identity when two share the ID.
	var holders []*entity.Entity
	for _, e := range all {
		if e.ID == args[0] {
			holders = append(holders, e)
		}
	}
	var target *entity.Entity
	switch {
	case len(holders) == 1:
		target = holders[0]
	case len(holders) > 1:
		var named []string
		for _, e := range holders {
			named = append(named, fmt.Sprintf("%s (identity %s)", e.Path, e.Identity()))
		}
		return exitcode.Usage(fmt.Errorf("%s: %s is the ID of %d entities: %s; name the one to rename by its identity", name, args[0], len(holders), strings.Join(named, ", ")))
	default:
		for _, e := range all {
			if e.Identity() == args[0] {
				target = e
			}
		}
	}
	if target == nil {
		return exitcode.Usage(fmt.Errorf("%s: no entity has the ID or identity %s", name, args[0]))
	}
	id, ident := target.ID, target.Identity()
	shared := 0
	for _, e := range all {
		if e.ID == id {
			shared++
		}
	}
	t := res.Schema.Types[target.Type]
	if t == nil {
		return exitcode.Usage(fmt.Errorf("%s: %s's type %s is not in schema/", name, id, target.Type))
	}

	// The new ID: given and checked, or the next in the series.
	var taken []string
	for _, e := range all {
		taken = append(taken, e.ID)
	}
	var newID string
	if next {
		also, err := idsAt(rp, against)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if t.ManualIDs {
			return exitcode.Usage(fmt.Errorf("%s: a %s's ID is written by its author (ids: manual): give the new one", name, t.Name))
		}
		newID = ids.Next(t, taken, also)
	} else {
		newID = args[1]
		if err := ids.Check(t, newID); err != nil {
			return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
		}
		if slices.Contains(taken, newID) {
			return exitcode.Usage(fmt.Errorf("%s: %s is taken", name, newID))
		}
	}

	found, err := idrefs.Find(idrefs.Files{FS: rp.Files(), Schema: res.Schema, Parsed: all, Tables: res.Tables}, id)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	var mine, ambiguous []idrefs.Ref
	if shared > 1 {
		if mine, ambiguous, err = res.Attribute(id, ident, found); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	} else {
		mine = found
	}

	// What needs a decision first.
	var rewrite, mentions, csv []idrefs.Ref
	for _, r := range mine {
		switch r.Kind {
		case idrefs.Mention:
			mentions = append(mentions, r)
		case idrefs.CSV:
			csv = append(csv, r)
		default:
			rewrite = append(rewrite, r)
		}
	}
	out := c.OutOrStdout()
	refused := false
	refuse := func(rs []idrefs.Ref, why, flags string) {
		if len(rs) == 0 {
			return
		}
		refused = true
		fmt.Fprintf(out, "%s (%s):\n", why, flags)
		listRefs(out, rs)
	}
	if !leaveAmbiguous {
		refuse(ambiguous, fmt.Sprintf("references to %s that may mean either entity, written in the merge, after it or not yet committed", id), "--leave-ambiguous leaves them naming the other")
	}
	if !includeText && !skipText {
		refuse(mentions, fmt.Sprintf("plain-text mentions of %s", id), "--include-text rewrites them, --skip-text leaves them")
	}
	if !includeCSV {
		refuse(csv, fmt.Sprintf("%s in CSV files, which Provenance never writes", id), "--include-csv rewrites them")
	}
	if refused {
		return exitcode.Failed(fmt.Errorf("%s: nothing renamed; decide on what is listed, with the flags named", name))
	}
	if includeText {
		rewrite = append(rewrite, mentions...)
	}
	if includeCSV {
		rewrite = append(rewrite, csv...)
	}
	slices.SortFunc(rewrite, func(a, b idrefs.Ref) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})

	if check {
		fmt.Fprintf(out, "%s → %s would change:\n", id, newID)
		listRefs(out, rewrite)
		return exitcode.Failed(fmt.Errorf("%s: %s would change", name, plural(len(rewrite), "place")))
	}
	files, err := rewritten(rp.Files(), rewrite, id, newID)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	for _, p := range sortedKeys(files) {
		if err := os.WriteFile(filepath.Join(rp.Root, filepath.FromSlash(p)), files[p], 0o644); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	fmt.Fprintf(out, "%s → %s: %s in %s\n", id, newID, plural(len(rewrite), "place"), plural(len(files), "file"))
	for _, p := range sortedKeys(files) {
		fmt.Fprintln(out, "  "+p)
	}
	return nil
}

// idsAt are the IDs of the entities at ref, none for "".
func idsAt(rp *repo.Repo, ref string) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	h, err := history.Open(rp.Root)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	commit, err := h.Resolve(ref)
	if err != nil {
		return nil, exitcode.Usage(fmt.Errorf("--against %s: %w", ref, err))
	}
	res, err := load.At(rp, h, commit)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range append(res.Parsed, res.Duplicates...) {
		out = append(out, e.ID)
	}
	return out, nil
}

// rewritten are the files rs are in with id replaced by newID at each,
// by path. rs are sorted by path, line and column.
func rewritten(fsys fs.FS, rs []idrefs.Ref, id, newID string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for i := 0; i < len(rs); {
		p := rs[i].Path
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, err
		}
		lines := bytes.SplitAfter(b, []byte("\n"))
		j := i
		for ; j < len(rs) && rs[j].Path == p; j++ {
		}
		// Last first, so earlier columns on a line stay put.
		for k := j - 1; k >= i; k-- {
			r := rs[k]
			if r.Line < 1 || r.Line > len(lines) {
				return nil, fmt.Errorf("%s:%d: no such line", p, r.Line)
			}
			l := lines[r.Line-1]
			if !bytes.HasPrefix(l[min(r.Col, len(l)):], []byte(id)) {
				return nil, fmt.Errorf("%s:%d: %s is not at column %d", p, r.Line, id, r.Col)
			}
			lines[r.Line-1] = slices.Concat(l[:r.Col], []byte(newID), l[r.Col+len(id):])
		}
		out[p] = bytes.Join(lines, nil)
		i = j
	}
	return out, nil
}

func listRefs(w io.Writer, rs []idrefs.Ref) {
	for _, r := range rs {
		fmt.Fprintf(w, "  %s:%d: %s\n", r.Path, r.Line, strings.TrimSpace(r.Text))
	}
}

func sortedKeys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
