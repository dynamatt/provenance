package cli

import (
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/timestamp/timestamptest"
)

// signs runs a command with stdin as its standard input.
func signs(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(stdin), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	was := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = was }()
	return run(args...)
}

// The whole way from a new key to a verified signature, as a signer goes
// it.
func TestSignEndToEnd(t *testing.T) {
	tsa, err := timestamptest.New()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(tsa)
	defer srv.Close()
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HOME", config)
	t.Setenv("AppData", config)

	if code, _, errOut := signs(t, "one\ntwo\n", "sign", "keygen"); code != 2 || !strings.Contains(errOut, "the two passphrases differ") {
		t.Errorf("exit %d: %s", code, errOut)
	}
	code, out, errOut := signs(t, "correct horse\ncorrect horse\n", "sign", "keygen")
	if code != 0 || !strings.Contains(errOut, "wrote ") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	public := strings.TrimSpace(out)

	r := historytest.New(t)
	files := map[string]string{
		".component":             "code: TEST\nname: Test\ntimestamp:\n  url: " + srv.URL + "\n  roots: |\n    " + strings.ReplaceAll(strings.TrimSpace(tsa.PEM), "\n", "\n    ") + "\n",
		"schema/enums/Role.yaml": "enum: Role\nvalues: [quality, configuration]\n", "schema/enums/Meaning.yaml": "enum: Meaning\nvalues: [approved]\n",
		"schema/records/KeyRow.yaml": "record: KeyRow\nfields:\n  - {name: key, type: text, required: true}\n  - {name: revoked_from, type: date}\n",
		"schema/Person.yaml": `type: Person
id_prefix: PER
signer:
  approval_keys: {field: approval_keys, key: key, revoked: revoked_from}
  commit_keys: {field: commit_keys, key: key, revoked: revoked_from}
  roles: roles
  meanings: Meaning
  approved_by: {role: quality, meaning: approved}
  configuration_approved_by: {role: configuration, meaning: approved}
fields:
  - {name: name, type: string, title: true}
  - {name: roles, type: list, of: Role}
  - {name: approval_keys, type: list, of: KeyRow}
  - {name: commit_keys, type: list, of: KeyRow}
`,
		"PER/pa.md": "---\nid: PER-0001\ntype: Person\nname: Ann\nroles:\n  - quality\n  - configuration\napproval_keys:\n  - key: " + public + "\ncommit_keys:\n  - key: " + commitsigtest.SSH(t, "ann").Public + "\n---\n",
	}
	head := ""
	commit := func() {
		t.Helper()
		_ = filepath.WalkDir(filepath.Join(r.Dir, ".signatures"), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, _ := os.ReadFile(p)
				rel, _ := filepath.Rel(r.Dir, p)
				files[filepath.ToSlash(rel)] = string(b)
			}
			return nil
		})
		var parents []string
		if head != "" {
			parents = []string{head}
		}
		head = r.Commit(historytest.Commit{Message: "m", Author: historytest.Signature{Name: "Ann", When: time.Now()}, Parents: parents, Files: files})
	}
	commit()
	t.Chdir(r.Dir)

	want := func(stdin string, wantCode int, wantText string, args ...string) string {
		t.Helper()
		code, out, errOut := signs(t, stdin, args...)
		if code != wantCode || !strings.Contains(out+errOut, wantText) {
			t.Errorf("%q: exit %d, want %d with %q:\n%s%s", args, code, wantCode, wantText, out, errOut)
		}
		return out
	}
	quality := []string{"--meaning", "approved", "--role", "quality"}
	want("", 0, "quality\n  held by: nobody approved yet\n  approved: any entity\n", "sign", "roles")
	want("wrong\n", 2, "passphrase", append([]string{"sign", "PER-0001"}, quality...)...)
	want("", 2, "no passphrase given", append([]string{"sign", "PER-0001"}, quality...)...)
	want("correct horse\n", 0, "signed: .signatures/", append([]string{"sign", "PER-0001"}, quality...)...)
	commit()
	want("correct horse\n", 0, "schema/Person.yaml", "sign", "--configuration")
	commit()
	want("", 0, "2 entries, 0 invalid", "sign", "verify")
	var report struct {
		Entries []verified `json:"entries"`
	}
	if err := json.Unmarshal([]byte(want("", 0, "", "sign", "verify", "PER-0001", "--json")), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Items[0].Status != "counts" || report.Entries[0].Name != "Ann" {
		t.Errorf("report = %+v", report)
	}
	want("", 2, "no entity REQ-1", "sign", "verify", "REQ-1")
	want("", 0, "0 errors", "validate")

	was := files["schema/Person.yaml"]
	files["schema/Person.yaml"] = strings.Replace(was, "fields:\n", "  signs:\n    - {role: quality, meaning: approved, from: [Person], where: {field: name, operator: exists}}\nfields:\n", 1)
	commit()
	if got, w := want("", 0, "", "sign", "roles"), `quality
  held by: Ann (PER-0001)
  approved: Person, when the where: at schema/Person.yaml:11 holds

configuration
  held by: Ann (PER-0001)
  approved: the configuration (sign --configuration)
`; got != w {
		t.Errorf("roles:\n%s\nwant:\n%s", got, w)
	}
	files["schema/Person.yaml"] = was

	files["PER/pa.md"] = strings.Replace(files["PER/pa.md"], "Ann", "Anna", 1)
	commit()
	want("", 0, "PER-0001: content changed", "sign", "verify")

	srv.Close()
	want("correct horse\n", 2, "timestamp from "+srv.URL, append([]string{"sign", "PER-0001"}, quality...)...)
	if n, _ := filepath.Glob(filepath.Join(r.Dir, ".signatures", "*")); len(n) != 2 {
		t.Errorf("%d entries: one was written without its timestamp", len(n))
	}

	// An edited entry is invalid.
	for f, s := range files {
		if strings.HasPrefix(f, ".signatures/") {
			if err := os.WriteFile(filepath.Join(r.Dir, f), []byte(strings.Replace(s, "Ann", "Eve", 1)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	want("", 1, "INVALID", "sign", "verify")

	// A key never lands in a repository.
	want("a\na\n", 2, "inside a git repository", "sign", "keygen", "--out", filepath.Join(r.Dir, "key.json"))
}
