package diff

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"

	"github.com/dynamatt/provenance/internal/compare"
	"github.com/dynamatt/provenance/internal/configuration"
)

// Line is a line of a changed file: added, removed, kept beside one that
// is, or Skipped.
type Line struct {
	Op   Op
	Text string
}

// Skipped stands for the kept lines left out between two changes.
const Skipped Op = "skipped"

// around is how many kept lines are shown beside a change.
const around = 2

// fileLines are f's changed lines; nil when a side isn't text.
func fileLines(old, new fs.FS, f *File) ([]Line, error) {
	read := func(files fs.FS, without Op) ([]byte, error) {
		if f.Op == without {
			return nil, nil
		}
		return configuration.Read(files, f.Path)
	}
	a, err := read(old, Added)
	if err != nil {
		return nil, err
	}
	b, err := read(new, Removed)
	if err != nil {
		return nil, err
	}
	return Lines(a, b), nil
}

// Lines are the lines that differ between two texts, with the kept lines
// around them; nil when either isn't text.
func Lines(old, new []byte) []Line {
	if bytes.IndexByte(old, 0) >= 0 || bytes.IndexByte(new, 0) >= 0 {
		return nil
	}
	split := func(b []byte) []string {
		if len(b) == 0 {
			return nil
		}
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
	a, b := split(old), split(new)
	es := compare.Script(a, b)
	near := make([]bool, len(es))
	for i, e := range es {
		if !e.Kept() {
			for j := max(0, i-around); j < min(len(es), i+around+1); j++ {
				near[j] = true
			}
		}
	}
	var out []Line
	skipped := 0
	flush := func() {
		if skipped > 0 {
			n := "1 line"
			if skipped > 1 {
				n = fmt.Sprintf("%d lines", skipped)
			}
			out = append(out, Line{Skipped, n + " unchanged"})
		}
		skipped = 0
	}
	for i, e := range es {
		switch {
		case !near[i]:
			skipped++
			continue
		case e.Deleted():
			flush()
			out = append(out, Line{Removed, a[e.A]})
		case e.Inserted():
			flush()
			out = append(out, Line{Added, b[e.B]})
		default:
			flush()
			out = append(out, Line{Same, b[e.B]})
		}
	}
	flush()
	return out
}
