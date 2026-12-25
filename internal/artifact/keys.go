package artifact

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

//go:embed keys
var keyFiles embed.FS

// BuiltIn are the release keys built into the binary (keys/*.pub), by
// file name.
func BuiltIn() ([]PublicKey, error) {
	return keysIn(keyFiles, "keys")
}

func keysIn(fsys fs.FS, dir string) ([]PublicKey, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var out []PublicKey
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".pub") {
			continue
		}
		b, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		k, err := ParsePublicKey(string(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if want := KeyID(k.ID) + ".pub"; e.Name() != want {
			return nil, fmt.Errorf("%s: the key's ID is %s; name it %s", e.Name(), KeyID(k.ID), want)
		}
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b PublicKey) int { return strings.Compare(KeyID(a.ID), KeyID(b.ID)) })
	return out, nil
}
