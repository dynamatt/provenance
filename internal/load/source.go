package load

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/problem"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
)

// Source turns files into entities (G3). The loader runs every source
// after the schema, which a source backed by files the schema declares
// needs; a source that doesn't need it, such as Markdown, also runs when
// the schema has problems.
type Source interface {
	// Load reads the source's files from fsys, the repository's files,
	// leaving out the folders in skip (slash-separated, relative to the
	// repository root).
	Load(fsys fs.FS, skip []string) (*Loaded, error)
	// Entities lists the entities path holds, each with the text it is
	// written as, for history to compare two versions of the file (G5).
	// ok is false when path is not one of the source's files, and data,
	// which reads its bytes, is then not called. A file that does not
	// parse holds no entities.
	Entities(path string, data func() ([]byte, error)) (entities []history.FileEntity, ok bool, err error)
	// Parse reads the entities path holds, for history to compare two
	// versions of the file by value (DES-0058); ok as for Entities.
	Parse(path string, data func() ([]byte, error)) (entities []*entity.Entity, ok bool, err error)
}

// Loaded is what a source read.
type Loaded struct {
	// Entities are every entity the source read, one per ID: a second
	// with the same ID is a problem.
	Entities []*entity.Entity
	// Problems are in the order the source found them.
	Problems []problem.Problem
	// Files are the files it read that hold entities, or would but for a
	// problem: the content files a change to which marks an export dirty.
	Files []string
	// Tables are the CSV files it read, in the order read.
	Tables []*entity.Table
	// Duplicates are the entities whose ID an entity read before them
	// already has, in the order read.
	Duplicates []*entity.Entity
}

// sources are the sources of a repository with schema s, Markdown first.
// testSources are added by tests (UseTestSource).
func sources(s *schema.Schema) []Source {
	return append([]Source{markdown{}, csvSource{s}}, testSources...)
}

var testSources []Source

// content is history.Content from the sources and the files they read.
// A file in a folder the component ignores holds no entities.
type content struct {
	files     []string
	sources   []Source
	component repo.Component
}

func (c *content) Files() ([]string, error) { return c.files, nil }

func (c *content) Entities(path string, data func() ([]byte, error)) ([]history.FileEntity, error) {
	if c.component.Ignored(path) {
		return nil, nil
	}
	for _, src := range c.sources {
		if entities, ok, err := src.Entities(path, data); ok || err != nil {
			for i := range entities {
				entities[i].Identity = entity.Identity(path, entities[i].ID)
			}
			return entities, err
		}
	}
	return nil, nil
}

var _ history.Content = (*content)(nil)

// newContent sorts and de-duplicates files.
func newContent(files []string, srcs []Source, c repo.Component) *content {
	files = slices.Clone(files)
	slices.Sort(files)
	return &content{files: slices.Compact(files), sources: srcs, component: c}
}

// UseTestSource adds src to the sources of every load until the test ends,
// so a test can show that a layer handles entities that are not Markdown
// (G6). Tests that use it must not run in parallel.
func UseTestSource(tb testing.TB, src Source) {
	tb.Helper()
	prev := testSources
	testSources = append(slices.Clone(prev), src)
	tb.Cleanup(func() { testSources = prev })
}
