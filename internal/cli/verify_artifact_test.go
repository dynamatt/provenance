package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/artifact"
)

var releaseKey = artifact.SecretKey{ID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, Seed: bytes.Repeat([]byte{7}, 32)}

// release writes a binary, its release's manifest and the manifest's
// signature in dir, and the release key's public half.
func release(t *testing.T, dir, version string) (binary, manifest, key string) {
	t.Helper()
	bin := []byte("pretend binary " + version)
	sum := sha256.Sum256(bin)
	m := "0000000000000000000000000000000000000000000000000000000000000000  provenance-darwin-arm64\n" +
		hex.EncodeToString(sum[:]) + "  provenance-linux-amd64\n"
	binary, manifest, key = filepath.Join(dir, "provenance"), filepath.Join(dir, "SHA256SUMS"), filepath.Join(dir, "release.pub")
	for p, b := range map[string]string{
		binary:                string(bin),
		manifest:              m,
		manifest + ".minisig": releaseKey.Sign([]byte(m), artifact.Trusted(version)),
		key:                   releaseKey.Public().String(),
	} {
		if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return binary, manifest, key
}

// With the manifest given, nothing is downloaded: the file's hash is
// found in a manifest signed by the key given, of the release named.
func TestVerifyArtifactOffline(t *testing.T) {
	dir := t.TempDir()
	bin, manifest, key := release(t, dir, "v1.2.0")
	code, out, errOut := run("verify", "artifact", "--path", bin, "--manifest", manifest, "--key", key)
	if code != 0 || !strings.HasPrefix(out, bin+" is provenance-linux-amd64 of v1.2.0\nsha256:    ") ||
		!strings.Contains(out, "signed by: key 0807060504030201 (given with --key)\n") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	// The key as its base64 line, as minisign -P takes it.
	if code, _, errOut := run("verify", "artifact", "--path", bin, "--manifest", manifest, "--key", releaseKey.Public().Base64(), "--release", "v1.2.0"); code != 0 {
		t.Errorf("--key as a line: exit %d, %s", code, errOut)
	}
	code, out, _ = run("verify", "artifact", "--path", bin, "--manifest", manifest, "--key", key, "--json")
	var r artifactReport
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || !r.Match || r.Asset != "provenance-linux-amd64" || r.Key != "0807060504030201" || r.BuiltInKey {
		t.Errorf("--json: exit %d, %+v, %v", code, r, err)
	}

	other := filepath.Join(dir, "other")
	os.WriteFile(other, []byte("something else"), 0o644)
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"not listed":    {[]string{"--path", other, "--manifest", manifest, "--key", key}, "is not in v1.2.0's manifest"},
		"other release": {[]string{"--path", bin, "--manifest", manifest, "--key", key, "--release", "v1.3.0"}, "SHA256SUMS is v1.2.0's, not v1.3.0's"},
		"built-in keys": {[]string{"--path", bin, "--manifest", manifest}, "which is not trusted"},
		"no signature":  {[]string{"--path", bin, "--manifest", manifest, "--key", key, "--signature", filepath.Join(dir, "none")}, "no signature"},
		"dev build":     {[]string{"--path", bin}, "dev is not a release version"},
	} {
		code, _, errOut := run(append([]string{"verify", "artifact"}, tc.args...)...)
		if code != 1 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%s: exit %d, stderr %q, want 1 and %q", name, code, errOut, tc.want)
		}
	}
	os.WriteFile(manifest+".minisig", []byte(releaseKey.Sign([]byte("tampered\n"), artifact.Trusted("v1.2.0"))), 0o644)
	if code, _, errOut := run("verify", "artifact", "--path", bin, "--manifest", manifest, "--key", key); code != 1 || !strings.Contains(errOut, "bad signature") {
		t.Errorf("tampered: exit %d, %q", code, errOut)
	}
	for _, args := range [][]string{
		{"--path", filepath.Join(dir, "missing"), "--manifest", manifest},
		{"--path", bin, "--signature", manifest + ".minisig"},
		{"--path", bin, "--manifest", manifest, "--key", "not a key"},
	} {
		if code, _, errOut := run(append([]string{"verify", "artifact"}, args...)...); code != 2 || errOut == "" {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}

// Without --manifest, the release's manifest and signature are
// downloaded; a release from before signing says so.
func TestVerifyArtifactDownload(t *testing.T) {
	dir := t.TempDir()
	bin, manifest, key := release(t, filepath.Join(dir), "v1.2.0")
	os.MkdirAll(filepath.Join(dir, "srv", "v1.2.0"), 0o755)
	os.MkdirAll(filepath.Join(dir, "srv", "v0.9.0"), 0o755)
	for _, name := range []string{"SHA256SUMS", "SHA256SUMS.minisig"} {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		os.WriteFile(filepath.Join(dir, "srv", "v1.2.0", name), b, 0o644)
	}
	b, _ := os.ReadFile(manifest)
	os.WriteFile(filepath.Join(dir, "srv", "v0.9.0", "SHA256SUMS"), b, 0o644)
	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(dir, "srv"))))
	defer srv.Close()
	prev := artifact.ReleaseURL
	artifact.ReleaseURL = srv.URL
	defer func() { artifact.ReleaseURL = prev }()

	if code, out, errOut := run("verify", "artifact", "--path", bin, "--release", "v1.2.0", "--key", key); code != 0 || !strings.Contains(out, "of v1.2.0") {
		t.Errorf("download: exit %d, %q, %q", code, out, errOut)
	}
	if code, _, errOut := run("verify", "artifact", "--path", bin, "--release", "v0.9.0", "--key", key); code != 1 || !strings.Contains(errOut, "v0.9.0's manifest is not signed") {
		t.Errorf("unsigned release: exit %d, %q", code, errOut)
	}
	if code, _, errOut := run("verify", "artifact", "--path", bin, "--release", "v7.0.0", "--key", key); code != 1 || !strings.Contains(errOut, "no release v7.0.0") {
		t.Errorf("no release: exit %d, %q", code, errOut)
	}
	srv.Close()
	if code, _, errOut := run("verify", "artifact", "--path", bin, "--release", "v1.2.0", "--key", key); code != 2 || !strings.Contains(errOut, "--manifest") {
		t.Errorf("no network: exit %d, %q", code, errOut)
	}
}
