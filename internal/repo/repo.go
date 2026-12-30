// Package repo finds the repository a command runs in and loads its
// repo-level configuration (DES-0005).
package repo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/dynamatt/provenance/internal/yamlnode"
)

// ComponentFile marks a repository root and holds its component metadata.
const ComponentFile = ".component"

// Component is the metadata in .component: the code used for cross-repo
// addressing, the human-readable name, and the folders Provenance ignores.
type Component struct {
	Code string `yaml:"code"`
	Name string `yaml:"name"`
	// Ignore are folders Provenance does not read (DES-0005): no entity
	// is found in them, so nothing validates, exports, formats or diffs
	// their files, and history leaves their changes out. Slash-separated
	// and relative to the repository root, cleaned: "drafts/" is "drafts".
	Ignore []string `yaml:"ignore"`
	// SignedHistoryAfter are the commits the project's signed history
	// starts after, full hashes: from: commits selects those they don't
	// reach (DES-0061).
	SignedHistoryAfter []string `yaml:"signed_history_after"`
	// Timestamp is the authority signatures are timestamped by (DES-0040).
	Timestamp Timestamp `yaml:"timestamp"`
}

// Timestamp is a timestamp authority: where to ask it, and the root
// certificates, in PEM, its timestamps are checked against.
type Timestamp struct {
	URL   string `yaml:"url"`
	Roots string `yaml:"roots"`
}

// Ignored reports whether p, slash-separated and relative to the
// repository root, is an ignored folder or inside one.
func (c Component) Ignored(p string) bool {
	for _, dir := range c.Ignore {
		if p == dir || strings.HasPrefix(p, dir+"/") {
			return true
		}
	}
	return false
}

// Repo is a provenance repository.
type Repo struct {
	// Root is the absolute path of the directory holding .component.
	Root      string
	Component Component
	// FS is what the repository's files are read from, slash-separated
	// paths relative to Root: the working tree, or a commit's tree
	// (DES-0055). Nil is the working tree at Root.
	FS fs.FS
}

// Files is what the repository's files are read from: FS, or the working
// tree at Root.
func (r *Repo) Files() fs.FS {
	if r.FS != nil {
		return r.FS
	}
	return os.DirFS(r.Root)
}

// FromFS is the repository at root whose files are read from fsys, such
// as a commit's tree; its .component is fsys's.
func FromFS(root string, fsys fs.FS) (*Repo, error) {
	c, err := ReadComponent(fsys)
	if err != nil {
		return nil, err
	}
	return &Repo{Root: root, Component: c, FS: fsys}, nil
}

// ReadComponent reads the .component at the root of fsys.
func ReadComponent(fsys fs.FS) (Component, error) {
	data, err := fs.ReadFile(fsys, ComponentFile)
	if errors.Is(err, fs.ErrNotExist) {
		return Component{}, fmt.Errorf("no %s file: not a Provenance repository there", ComponentFile)
	}
	if err != nil {
		return Component{}, err
	}
	return parseComponent(data)
}

// ErrNotFound is returned when no .component exists in the start directory or
// any of its parents. .component is hidden, so the message says so: a
// repository moved without its hidden files is the likely cause.
var ErrNotFound = errors.New("not in a Provenance repository: no " + ComponentFile +
	" file here or in any folder above. It is a hidden file at the repository's root: " +
	"when moving a repository, move its hidden files (" + ComponentFile + ", .git) too; " +
	"to start one, run provenance init")

// Find returns the nearest directory at or above start that contains
// .component.
func Find(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		info, err := os.Stat(filepath.Join(dir, ComponentFile))
		if err == nil && !info.IsDir() {
			return dir, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotFound
		}
		dir = parent
	}
}

// Open finds the repository containing start and loads its .component.
func Open(start string) (*Repo, error) {
	root, err := Find(start)
	if err != nil {
		return nil, err
	}
	c, err := loadComponent(root)
	if err != nil {
		return nil, err
	}
	return &Repo{Root: root, Component: c}, nil
}

func loadComponent(root string) (Component, error) {
	data, err := os.ReadFile(filepath.Join(root, ComponentFile))
	if err != nil {
		return Component{}, err
	}
	return parseComponent(data)
}

func parseComponent(data []byte) (Component, error) {
	var c Component
	var doc yaml.Node
	err := yamlnode.Unmarshal(data, 1, &doc)
	if err == nil && len(doc.Content) > 0 {
		err = doc.Content[0].Decode(&c)
	}
	if err != nil {
		if line, msg := yamlnode.ErrorLine(err); line > 0 {
			return c, fmt.Errorf("%s:%d: %s", ComponentFile, line, msg)
		}
		return c, fmt.Errorf("%s: %w", ComponentFile, err)
	}
	if c.Code == "" {
		return c, fmt.Errorf("%s: no code: give the component's code, such as code: NEURO", ComponentFile)
	}
	if c.Name == "" {
		return c, fmt.Errorf("%s: no name: give the component's name, such as name: Neurostimulator", ComponentFile)
	}
	ignore, err := cleanIgnore(c.Ignore)
	if err != nil {
		line := 0
		if len(doc.Content) > 0 {
			line = keyLine(doc.Content[0], "ignore")
		}
		if line > 0 {
			return c, fmt.Errorf("%s:%d: %w", ComponentFile, line, err)
		}
		return c, fmt.Errorf("%s: %w", ComponentFile, err)
	}
	c.Ignore = ignore
	for _, h := range c.SignedHistoryAfter {
		if !fullHash.MatchString(h) {
			return c, fmt.Errorf("%s:%d: signed_history_after: %q is not a commit's full hash, 40 hex digits, as git rev-parse prints it", ComponentFile, keyLine(doc.Content[0], "signed_history_after"), h)
		}
	}
	return c, nil
}

// fullHash is a commit named in full.
var fullHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

// cleanIgnore cleans and sorts ignore's folders: each a folder inside the
// repository, written relative to its root with slashes.
func cleanIgnore(ignore []string) ([]string, error) {
	var out []string
	for _, dir := range ignore {
		clean := path.Clean(strings.TrimSpace(dir))
		switch {
		case strings.TrimSpace(dir) == "" || clean == ".":
			return nil, fmt.Errorf("ignore: an empty folder: give each folder's path from the repository root, such as drafts")
		case strings.Contains(dir, `\`):
			return nil, fmt.Errorf("ignore: %q: write the folder's path with forward slashes", dir)
		case path.IsAbs(clean) || filepath.IsAbs(dir) || clean == ".." || strings.HasPrefix(clean, "../"):
			return nil, fmt.Errorf("ignore: %q is not inside the repository: give the folder's path from the repository root, such as drafts", dir)
		}
		out = append(out, clean)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// keyLine is the file line of key in mapping node m, or 0.
func keyLine(m *yaml.Node, key string) int {
	if m.Kind != yaml.MappingNode {
		return 0
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i].Line
		}
	}
	return 0
}
