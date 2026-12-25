package artifact

import (
	"fmt"
	"regexp"
	"strings"
)

// Entry is one line of a manifest: a release file and its SHA-256.
type Entry struct {
	SHA256, Name string
}

var manifestLine = regexp.MustCompile(`^([0-9a-f]{64})  ([A-Za-z0-9._-]+)$`)

// ParseManifest reads SHA256SUMS as DES-0025 fixes it: one line per
// release file, sixty-four lower-case hex digits, two spaces and the file
// name, LF line endings. Anything else is refused, at its line.
func ParseManifest(b []byte) ([]Entry, error) {
	s := string(b)
	if s == "" || !strings.HasSuffix(s, "\n") {
		return nil, fmt.Errorf("SHA256SUMS: empty, or its last line has no LF")
	}
	var out []Entry
	for i, l := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		m := manifestLine.FindStringSubmatch(l)
		if m == nil {
			return nil, fmt.Errorf("SHA256SUMS:%d: not <sha256>  <file name>", i+1)
		}
		out = append(out, Entry{SHA256: m[1], Name: m[2]})
	}
	return out, nil
}

// Find is the entry whose hash is sum, or nil.
func Find(entries []Entry, sum string) *Entry {
	for i := range entries {
		if entries[i].SHA256 == sum {
			return &entries[i]
		}
	}
	return nil
}
