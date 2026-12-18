package repo

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOpenFromNestedDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ComponentFile), "# comment\ncode: NEURO\nname: NeuroPulse\n")
	nested := filepath.Join(root, "REQ", "deeper")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	r, err := Open(nested)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(root)
	got, _ := filepath.EvalSymlinks(r.Root)
	if got != want {
		t.Errorf("Root = %q, want %q", r.Root, root)
	}
	if !reflect.DeepEqual(r.Component, Component{Code: "NEURO", Name: "NeuroPulse"}) {
		t.Errorf("Component = %+v", r.Component)
	}
}

func TestNotFound(t *testing.T) {
	_, err := Find(t.TempDir())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestDirectoryNamedComponentIsIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ComponentFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(dir); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestInvalidComponent(t *testing.T) {
	cases := map[string]string{
		"code: NEURO\n":      ".component: no name: give the component's name, such as name: Neurostimulator",
		"name: NeuroPulse\n": ".component: no code: give the component's code, such as code: NEURO",
		"code: [unclosed\n":  ".component:1: did not find expected ',' or ']'",
		"- just\n- a list\n": ".component:1: cannot construct !!seq into repo.Component",
	}
	for content, want := range cases {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, ComponentFile), content)
		_, err := Open(root)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("content %q: err = %v, want prefix %q", content, err, want)
		}
	}
}

func TestIgnore(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ComponentFile), "code: NEURO\nname: NeuroPulse\nignore:\n  - drafts/\n  - docs/old\n  - drafts\n")
	r, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"docs/old", "drafts"}; !reflect.DeepEqual(r.Component.Ignore, want) {
		t.Fatalf("Ignore = %q, want %q", r.Component.Ignore, want)
	}
	for p, want := range map[string]bool{
		"drafts": true, "drafts/REQ-0001.md": true, "drafts/a/b.md": true, "docs/old/x.md": true,
		"draftsmore/x.md": false, "docs/x.md": false, "docs/older/x.md": false, "REQ/drafts/x.md": false,
	} {
		if got := r.Component.Ignored(p); got != want {
			t.Errorf("Ignored(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestInvalidIgnore(t *testing.T) {
	cases := map[string]string{
		"ignore: [\"\"]\n":   ".component:3: ignore: an empty folder",
		"ignore: [\"..\"]\n": `.component:3: ignore: ".." is not inside the repository`,
		"ignore: [../x]\n":   `.component:3: ignore: "../x" is not inside the repository`,
		"ignore: [/abs]\n":   `.component:3: ignore: "/abs" is not inside the repository`,
		"ignore: ['a\\b']\n": `.component:3: ignore: "a\\b": write the folder's path with forward slashes`,
		"ignore: drafts\n":   ".component:3: cannot construct !!str",
	}
	for content, want := range cases {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, ComponentFile), "code: NEURO\nname: NeuroPulse\n"+content)
		_, err := Open(root)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("content %q: err = %v, want prefix %q", content, err, want)
		}
	}
}
