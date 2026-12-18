package cli

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/canon"
	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ids"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/repo"
)

// runNew writes a new entity's file (DES-0059): in canonical form, with
// the type's next ID or the one given, in the type's folder, named by
// its identity. The name hashes the component code, the file's contents,
// HEAD and the git user, so two people starting the same record from the
// same commit name their files apart, and the same command at the same
// commit names it alike.
func runNew(c *cobra.Command, args []string) error {
	name := commandName(c)
	dir, _ := c.Flags().GetString("dir")
	title, _ := c.Flags().GetString("title")
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	res, err := load.Read(rp)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if res.SchemaBroken {
		return fmt.Errorf("%s: the schema has errors; run provenance validate", name)
	}
	t := res.Schema.Types[args[0]]
	switch {
	case t == nil:
		return exitcode.Usage(fmt.Errorf("%s: no type %s in schema/ (types: %s)", name, args[0], strings.Join(res.Schema.TypeNames(), ", ")))
	case t.Abstract:
		return exitcode.Usage(fmt.Errorf("%s: type %s is abstract: it has no entities of its own", name, t.Name))
	case t.Source != nil:
		return exitcode.Usage(fmt.Errorf("%s: a %s is a row of %s, which Provenance never writes", name, t.Name, t.Source.CSV))
	}
	var taken []string
	for _, e := range res.Parsed {
		taken = append(taken, e.ID)
	}
	var id string
	switch {
	case len(args) > 1:
		id = args[1]
		if err := ids.Check(t, id); err != nil {
			return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
		}
		for _, e := range res.Parsed {
			if e.ID == id {
				return exitcode.Usage(fmt.Errorf("%s: %s is taken, by %s", name, id, e.Path))
			}
		}
	case t.ManualIDs:
		return exitcode.Usage(fmt.Errorf("%s: a %s's ID is written by its author (ids: manual): give it, as in provenance new %s <id>", name, t.Name, t.Name))
	default:
		id = ids.Next(t, taken)
	}
	if dir == "" {
		dir = t.IDPrefix
		if dir == "" {
			dir = t.Name
		}
	} else if dir, err = repoDir(rp.Root, cwd, dir); err != nil {
		return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
	}

	raw := "---\nid: " + id + "\ntype: " + t.Name + "\n"
	if title != "" && t.TitleField != nil {
		raw += t.TitleField.Name + ": " + strconv.Quote(title) + "\n"
	}
	raw += "---\n"
	e, err := entity.Parse(path.Join(dir, "new.md"), []byte(raw))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	out, _, ok, err := canon.Format(e, res.Schema)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !ok {
		out = []byte(raw)
	}
	salt := out
	if hr, err := history.Open(rp.Root); err == nil {
		salt = append(append(append(append([]byte{}, out...), 0), hr.HEAD()...), append([]byte{0}, hr.Author()...)...)
		hr.Close()
	} else if !errors.Is(err, history.ErrNotRepository) && !errors.Is(err, history.ErrNoCommits) {
		return fmt.Errorf("%s: %w", name, err)
	}
	rel := path.Join(dir, entity.NewIdentity(rp.Component.Code, salt)+".md")
	local := filepath.Join(rp.Root, filepath.FromSlash(rel))
	if _, err := os.Stat(local); err == nil {
		return fmt.Errorf("%s: %s already exists", name, rel)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := os.WriteFile(local, out, 0o644); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	fmt.Fprintln(c.OutOrStdout(), rel)
	return nil
}

// repoDir is dir, relative to cwd, as a slash-separated folder relative to
// the repository root.
func repoDir(root, cwd, dir string) (string, error) {
	rel, err := repoPaths(root, cwd, []string{dir})
	if err != nil {
		return "", err
	}
	return rel[0], nil
}
