package cli

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/canon"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/repo"
)

// rewrite is an entity file's canonical form.
type rewrite struct {
	path string
	out  []byte
}

// runFmt writes entity files in canonical form (DES-0038): the files
// changed since HEAD under the paths given, or every one with --all. It
// reads the repository without typing it (load.Read): formatting needs
// the schema and the files, not the graph. It writes nothing unless every
// file it would write passes canon's checks; with --check it writes
// nothing and lists the files not in canonical form. A file it can't read
// is skipped and reported, exit 1. It names each entity file by its
// identity (DES-0038, DES-0059): a new file by its contents, a committed
// one by the hash of its name, so a committed file keeps its identity.
func runFmt(c *cobra.Command, args []string) error {
	name := commandName(c)
	all, _ := c.Flags().GetBool("all")
	check, _ := c.Flags().GetBool("check")
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	under, err := repoPaths(rp.Root, cwd, args)
	if err != nil {
		return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
	}
	res, err := load.Read(rp)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if res.SchemaBroken {
		return fmt.Errorf("%s: the schema has errors, so no file can be put in schema order; run provenance validate", name)
	}
	selected := func(p string) bool { return within(p, under) }
	if !all {
		h, err := res.History()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		switch {
		case h == nil && !history.InRepository(rp.Root):
			return exitcode.Usage(fmt.Errorf("%s: not in a git repository (no .git folder here or in any folder above), so there is no HEAD to compare with; use --all to check every entity file", name))
		case h != nil:
			// In a repository with no commits yet, every file is new.
			changed := map[string]bool{}
			for _, p := range h.Dirty.Paths {
				changed[p] = true
			}
			selected = func(p string) bool { return changed[p] && within(p, under) }
		}
	}

	// A file load could not read as one entity of a declared type is
	// skipped, with the problem validate reports for it.
	skipped := map[string]string{}
	for _, p := range res.Problems {
		switch p.Check {
		case "content/frontmatter", "content/duplicate-id", "schema/unknown-type":
			if _, seen := skipped[p.Path]; !seen && selected(p.Path) {
				skipped[p.Path] = (&entity.Error{Path: p.Path, Line: p.Line, Msg: p.Msg}).Error()
			}
		}
	}
	var rewrites []rewrite
	for _, e := range res.Parsed {
		if _, skip := skipped[e.Path]; skip || !selected(e.Path) {
			continue
		}
		out, line, ok, err := canon.Format(e, res.Schema)
		switch {
		case err != nil:
			return fmt.Errorf("%s: %w; nothing was written", name, err)
		case ok && line > 0:
			rewrites = append(rewrites, rewrite{e.Path, out})
		}
	}
	slices.SortFunc(rewrites, func(a, b rewrite) int { return strings.Compare(a.path, b.path) })
	renames, err := fileNames(rp, res, selected, skipped, rewrites)
	if err != nil {
		return fmt.Errorf("%s: %w; nothing was written", name, err)
	}
	for _, rw := range rewrites {
		if !check {
			local := filepath.Join(rp.Root, filepath.FromSlash(rw.path))
			info, err := os.Stat(local)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if err := os.WriteFile(local, rw.out, info.Mode().Perm()); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if _, renamed := renames[rw.path]; !renamed {
			fmt.Fprintln(c.OutOrStdout(), rw.path)
		}
	}
	for _, from := range slices.Sorted(maps.Keys(renames)) {
		to := renames[from]
		if !check {
			if err := os.Rename(filepath.Join(rp.Root, filepath.FromSlash(from)), filepath.Join(rp.Root, filepath.FromSlash(to))); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		fmt.Fprintf(c.OutOrStdout(), "%s → %s\n", from, to)
	}
	for _, p := range slices.Sorted(maps.Keys(skipped)) {
		fmt.Fprintf(c.ErrOrStderr(), "%s: %s; skipped\n", name, skipped[p])
	}
	switch {
	case check && len(rewrites)+len(renames) > 0:
		return exitcode.Failed(fmt.Errorf("%s: the files listed are not in canonical form or not named by their identity", name))
	case len(skipped) > 0:
		return exitcode.Failed(fmt.Errorf("%s: files that could not be read were skipped", name))
	}
	return nil
}

// fileNames are the new names of the selected entity files not named by
// their identity (DES-0059), by old path: a file not in HEAD by the hash
// of the component code and its contents, as formatted; a committed one
// by the hash of its name, its identity already. A new file already
// named by twelve hex digits keeps its name, unless another entity has
// its identity, as a copy has. A name another file or entity already has
// is an error.
func fileNames(rp *repo.Repo, res *load.Result, selected func(string) bool, skipped map[string]string, rewrites []rewrite) (map[string]string, error) {
	committed, err := res.Committed()
	if err != nil {
		return nil, err
	}
	formatted := map[string][]byte{}
	for _, rw := range rewrites {
		formatted[rw.path] = rw.out
	}
	held := map[string]int{}
	for _, e := range res.Parsed {
		held[e.Identity()]++
	}
	out := map[string]string{}
	taken := map[string]string{}
	for _, e := range res.Parsed {
		if _, skip := skipped[e.Path]; skip || !selected(e.Path) || !strings.EqualFold(path.Ext(e.Path), ".md") {
			continue
		}
		base := path.Base(e.Path)
		stem := base[:len(base)-len(".md")]
		isNew := !committed(e.Path)
		var ident string
		switch {
		case entity.IsIdentity(stem) && path.Ext(base) == ".md" && !(isNew && held[stem] > 1):
			continue
		case isNew:
			b, ok := formatted[e.Path]
			if !ok {
				if b, err = os.ReadFile(filepath.Join(rp.Root, filepath.FromSlash(e.Path))); err != nil {
					return nil, err
				}
			}
			ident = entity.NewIdentity(rp.Component.Code, b)
			if held[ident] > 0 {
				return nil, fmt.Errorf("%s would be named %s.md, the identity of another entity, as a copy is: change it first", e.Path, ident)
			}
		default:
			ident = e.Identity()
		}
		to := path.Join(path.Dir(e.Path), ident+".md")
		if prev, ok := taken[to]; ok {
			return nil, fmt.Errorf("%s and %s would both be named %s", prev, e.Path, to)
		}
		if _, err := os.Stat(filepath.Join(rp.Root, filepath.FromSlash(to))); err == nil {
			return nil, fmt.Errorf("%s would be named %s, which another file has", e.Path, to)
		}
		taken[to] = e.Path
		out[e.Path] = to
	}
	return out, nil
}

// repoPaths are args, paths relative to cwd, as slash-separated paths
// relative to the repository root; nil for none, the whole repository.
func repoPaths(root, cwd string, args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		abs := a
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cwd, a)
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s is outside the repository", a)
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out, nil
}

// within reports whether p is one of under or in a folder of under; every
// path is when under is empty.
func within(p string, under []string) bool {
	if len(under) == 0 {
		return true
	}
	for _, u := range under {
		if u == "." || p == u || strings.HasPrefix(p, u+"/") {
			return true
		}
	}
	return false
}
