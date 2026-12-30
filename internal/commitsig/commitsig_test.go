package commitsig_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/commitsig"
	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
	"github.com/dynamatt/provenance/internal/history"
)

func parse(t *testing.T, s string) *commitsig.Key {
	t.Helper()
	k, err := commitsig.ParseKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestRealCommits checks commits git itself wrote, signed by an SSH agent
// and by gpg 2.4.
func TestRealCommits(t *testing.T) {
	for _, tt := range []struct{ commit, key string }{{"ssh-commit.txt", "ssh-key.pub"}, {"pgp-commit.txt", "pgp-key.asc"}} {
		sig, signed := history.SplitSignature([]byte(read(t, tt.commit)))
		k := parse(t, read(t, tt.key))
		other := parse(t, commitsigtest.SSH(t, "other").Public)
		if got := commitsig.Signer(sig, signed, []*commitsig.Key{other, k}); got != k {
			t.Errorf("%s: the key is not found", tt.commit)
		}
		if commitsig.Signer(sig, signed, []*commitsig.Key{other}) != nil {
			t.Errorf("%s: another key is found", tt.commit)
		}
		changed := bytes.Replace(signed, []byte("author "), []byte("author X"), 1)
		if commitsig.Signer(sig, changed, []*commitsig.Key{k}) != nil {
			t.Errorf("%s: a changed author still verifies", tt.commit)
		}
	}
}

func TestSigner(t *testing.T) {
	ssh, pgp := commitsigtest.SSH(t, "a"), commitsigtest.PGP(t)
	keys := []*commitsig.Key{parse(t, ssh.Public), parse(t, pgp.Public)}
	msg := []byte("tree x\n\nmessage\n")
	if commitsig.Signer(ssh.Sign(msg), msg, keys) != keys[0] || commitsig.Signer(pgp.Sign(msg), msg, keys) != keys[1] {
		t.Error("a signature isn't its signer's")
	}
	sig := ssh.Sign(msg)
	for name, s := range map[string]string{"empty": "", "text": "signed, me", "cut": sig[:100], "no end": strings.TrimSuffix(sig, "-----END SSH SIGNATURE-----\n")} {
		if commitsig.Signer(s, msg, keys) != nil {
			t.Errorf("%s: verifies", name)
		}
	}
}

func TestParseKey(t *testing.T) {
	a := commitsigtest.SSH(t, "a").Public
	if parse(t, a+" me@laptop").ID != parse(t, a).ID {
		t.Error("a comment makes another key")
	}
	for _, s := range []string{"", "ed25519:AAAA", a + "\n" + commitsigtest.SSH(t, "b").Public, `command="x" ` + a, "-----BEGIN PGP PUBLIC KEY BLOCK-----\nx"} {
		if _, err := commitsig.ParseKey(s); err == nil {
			t.Errorf("%q is a key", s)
		}
	}
}
