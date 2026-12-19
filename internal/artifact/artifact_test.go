package artifact

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testKey is a fixed key for tests: its seed is 32 bytes of 7s.
var testKey = SecretKey{ID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, Seed: bytes.Repeat([]byte{7}, 32)}

const testManifest = "1111111111111111111111111111111111111111111111111111111111111111  provenance-darwin-arm64\n" +
	"2222222222222222222222222222222222222222222222222222222222222222  provenance-linux-amd64\n"

func TestKeysRoundTrip(t *testing.T) {
	sk, err := ParseSecretKey(testKey.String())
	if err != nil || sk.ID != testKey.ID || !bytes.Equal(sk.Seed, testKey.Seed) {
		t.Fatalf("secret key: %v %+v", err, sk)
	}
	pub := testKey.Public()
	for _, s := range []string{pub.String(), pub.Base64()} {
		got, err := ParsePublicKey(s)
		if err != nil || got.ID != pub.ID || !bytes.Equal(got.Key, pub.Key) {
			t.Errorf("public key %q: %v", s, err)
		}
	}
	if got := KeyID(testKey.ID); got != "0807060504030201" {
		t.Errorf("key ID %s, want minisign's little-endian 0807060504030201", got)
	}
	if _, err := ParsePublicKey(testKey.String()); err == nil {
		t.Error("a secret key read as a public key")
	}
}

// The signature is deterministic and minisign's: the same bytes every
// time, so a release's signature can be checked against a rebuild.
func TestSign(t *testing.T) {
	a := testKey.Sign([]byte(testManifest), Trusted("v1.0.0"))
	if b := testKey.Sign([]byte(testManifest), Trusted("v1.0.0")); a != b {
		t.Fatal("two signatures of one file differ")
	}
	lines := strings.Split(a, "\n")
	if len(lines) != 5 || lines[2] != "trusted comment: provenance v1.0.0 SHA256SUMS" || !strings.HasPrefix(lines[1], "RUQ") {
		t.Fatalf("signature file:\n%s", a)
	}
	s, err := ParseSignature(a)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(testKey.Public(), []byte(testManifest)); err != nil {
		t.Errorf("verify: %v", err)
	}
	if err := s.Verify(testKey.Public(), []byte(testManifest+"x")); err == nil {
		t.Error("verified a changed file")
	}
	s.Trusted = Trusted("v9.9.9")
	if err := s.Verify(testKey.Public(), []byte(testManifest)); err == nil {
		t.Error("verified a changed trusted comment")
	}
}

// Vectors from aead.dev/minisign, an independent implementation of
// minisign, check the format both ways: its signature verifies here (a
// prehashed one and a legacy one), and testdata/ours.minisig, written by
// Sign, verified there when the vectors were made.
func TestMinisignVectors(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	msg := []byte(read("message.txt"))
	pub, err := ParsePublicKey(read("theirs.pub"))
	if err != nil {
		t.Fatal(err)
	}
	if got := KeyID(pub.ID); !strings.Contains(read("theirs.pub"), " "+got+"\n") {
		t.Errorf("key ID %s is not the one minisign wrote: %s", got, read("theirs.pub"))
	}
	for _, name := range []string{"theirs.minisig", "theirs-legacy.minisig"} {
		s, err := ParseSignature(read(name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := s.Verify(pub, msg); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got, want := testKey.Sign(msg, "provenance test"), read("ours.minisig"); got != want {
		t.Errorf("Sign changed: got\n%s\nwant\n%s", got, want)
	}
	if got, want := testKey.Public().String(), read("ours.pub"); got != want {
		t.Errorf("public key file changed: got\n%s\nwant\n%s", got, want)
	}
}

func TestParseManifest(t *testing.T) {
	es, err := ParseManifest([]byte(testManifest))
	if err != nil || len(es) != 2 || es[1].Name != "provenance-linux-amd64" {
		t.Fatalf("%v %+v", err, es)
	}
	for _, bad := range []string{
		"", testManifest[:len(testManifest)-1], // no final LF
		strings.Replace(testManifest, "  ", " ", 1),      // one space
		strings.Replace(testManifest, "1111", "AAAA", 1), // upper case
		strings.ReplaceAll(testManifest, "\n", "\r\n"),   // CRLF
		testManifest + "333  short\n",                    // short hash
	} {
		if _, err := ParseManifest([]byte(bad)); err == nil {
			t.Errorf("read %q", bad)
		}
	}
}

func TestCheck(t *testing.T) {
	m := []byte(testManifest)
	sig := []byte(testKey.Sign(m, Trusted("v1.0.0")))
	keys := []PublicKey{testKey.Public()}
	sum := strings.Repeat("2", 64)
	r, err := Check(sum, m, sig, keys, true, "v1.0.0")
	if err != nil || r.Entry == nil || r.Entry.Name != "provenance-linux-amd64" || r.Release != "v1.0.0" || !r.BuiltIn {
		t.Fatalf("%v %+v", err, r)
	}
	if r, err := Check(strings.Repeat("3", 64), m, sig, keys, true, ""); err != nil || r.Entry != nil || r.Release != "v1.0.0" {
		t.Errorf("a file not listed: %v %+v", err, r)
	}
	other := SecretKey{ID: [8]byte{9}, Seed: bytes.Repeat([]byte{9}, 32)}
	for name, tc := range map[string]struct {
		manifest, sig []byte
		keys          []PublicKey
		release, want string
	}{
		"another release":  {m, sig, keys, "v2.0.0", "SHA256SUMS is v1.0.0's, not v2.0.0's"},
		"untrusted key":    {m, sig, []PublicKey{other.Public()}, "", "signed by key 0807060504030201, which is not trusted (trusted: 0000000000000009)"},
		"no keys":          {m, sig, nil, "", "(trusted: none)"},
		"changed manifest": {append([]byte(testManifest), "4444444444444444444444444444444444444444444444444444444444444444  evil\n"...), sig, keys, "", "bad signature"},
		"not a signature":  {m, []byte("hello\n"), keys, "", "not a minisign signature"},
		"no release named": {m, []byte(testKey.Sign(m, "hello")), keys, "", "names no release"},
	} {
		_, err := Check(sum, tc.manifest, tc.sig, tc.keys, true, tc.release)
		if !IsFailure(err) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want a failure containing %q", name, err, tc.want)
		}
	}
}

// Every key built in parses and is named by its ID.
func TestBuiltIn(t *testing.T) {
	if _, err := BuiltIn(); err != nil {
		t.Fatal(err)
	}
}
