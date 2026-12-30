// Package configuration is a project's configuration as one thing to
// approve (DES-0062): what decides what its signatures mean.
package configuration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/repo"
)

// Version names the fingerprint's algorithm, and is the first line of what
// it hashes.
const Version = "provenance-configuration-v1"

// Dirs are the folders whose every file is configuration, beside
// .component.
var Dirs = []string{"rules", "schema", "templates"}

// Has reports whether the repository path p is configuration.
func Has(p string) bool {
	dir, _, _ := strings.Cut(p, "/")
	return p == repo.ComponentFile || dir != p && slices.Contains(Dirs, dir)
}

// Of is the configuration in files: its fingerprint, and each file with
// its own hash, by path.
func Of(files fs.FS) (string, []ledger.ConfigFile, error) {
	paths := []string{repo.ComponentFile}
	for _, dir := range Dirs {
		err := fs.WalkDir(files, dir, func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) && p == dir {
				return nil
			}
			if err != nil || d.IsDir() {
				return err
			}
			if d.Type()&fs.ModeSymlink != 0 {
				if info, err := fs.Stat(files, p); err != nil || info.IsDir() {
					return fmt.Errorf("%s is a link to a folder, or to nothing: what it holds can't be approved with the configuration; put the files there", p)
				}
			}
			paths = append(paths, p)
			return nil
		})
		if err != nil {
			return "", nil, err
		}
	}
	slices.Sort(paths)
	sum := sha256.New()
	sum.Write([]byte(Version + "\n"))
	var out []ledger.ConfigFile
	for _, p := range paths {
		data, err := Read(files, p)
		if err != nil {
			return "", nil, err
		}
		fmt.Fprintf(sum, "blob\x00%s\x00%d\x00", path.Clean(p), len(data))
		sum.Write(data)
		one := sha256.Sum256(data)
		out = append(out, ledger.ConfigFile{Path: p, SHA256: hex.EncodeToString(one[:])})
	}
	return "sha256:" + hex.EncodeToString(sum.Sum(nil)), out, nil
}

// Read is a configuration file as it is approved: a text file's line ends
// as LF, whatever the checkout writes.
func Read(files fs.FS, p string) ([]byte, error) {
	data, err := fs.ReadFile(files, p)
	if err == nil && !bytes.Contains(data, []byte{0}) {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	return data, err
}

// Difference is a file that isn't as approved.
type Difference struct {
	Path string
	// Kind is added, changed or removed.
	Kind string
}

// Differences are the files of now that aren't as approved, by path.
func Differences(approved, now []ledger.ConfigFile) []Difference {
	was := map[string]string{}
	for _, f := range approved {
		was[f.Path] = f.SHA256
	}
	var out []Difference
	for _, f := range now {
		sum, ok := was[f.Path]
		delete(was, f.Path)
		if !ok {
			out = append(out, Difference{f.Path, "added"})
		} else if sum != f.SHA256 {
			out = append(out, Difference{f.Path, "changed"})
		}
	}
	for p := range was {
		out = append(out, Difference{p, "removed"})
	}
	slices.SortFunc(out, func(a, b Difference) int { return strings.Compare(a.Path, b.Path) })
	return out
}
