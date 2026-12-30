// Package commitsigtest signs commits in tests, with keys of its own.
package commitsigtest

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha512"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"golang.org/x/crypto/ssh"
)

// Signer signs what a commit's signature is over.
type Signer struct {
	// Public is the commit key as a signer registers it.
	Public string
	Sign   func(signed []byte) string
}

// SSH is a signer with an SSH key made from seed, 32 bytes or fewer.
func SSH(t testing.TB, seed string) Signer {
	t.Helper()
	key := ed25519.NewKeyFromSeed([]byte((seed + strings.Repeat("-", ed25519.SeedSize))[:ed25519.SeedSize]))
	s, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return Signer{Public: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey()))), Sign: func(signed []byte) string {
		return SSHSignature(t, s, "git", signed)
	}}
}

// SSHSignature is an SSHSIG of signed in namespace, as ssh-keygen -Y sign
// writes it.
func SSHSignature(t testing.TB, s ssh.Signer, namespace string, signed []byte) string {
	t.Helper()
	sum := sha512.Sum512(signed)
	data := append([]byte("SSHSIG"), ssh.Marshal(struct{ N, R, H, S string }{namespace, "", "sha512", string(sum[:])})...)
	sig, err := s.Sign(nil, data)
	if err != nil {
		t.Fatal(err)
	}
	blob := append([]byte("SSHSIG"), ssh.Marshal(struct {
		V             uint32
		K, N, R, H, S string
	}{1, string(s.PublicKey().Marshal()), namespace, "", "sha512", string(ssh.Marshal(sig))})...)
	var b strings.Builder
	b.WriteString("-----BEGIN SSH SIGNATURE-----\n")
	for s := base64.StdEncoding.EncodeToString(blob); s != ""; {
		n := min(70, len(s))
		b.WriteString(s[:n] + "\n")
		s = s[n:]
	}
	b.WriteString("-----END SSH SIGNATURE-----\n")
	return b.String()
}

// PGP is a signer with a new OpenPGP key.
func PGP(t testing.TB) Signer {
	t.Helper()
	e, err := openpgp.NewEntity("Test", "", "test@example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	var pub bytes.Buffer
	w, err := armor.Encode(&pub, openpgp.PublicKeyType, nil)
	if err == nil {
		err = e.Serialize(w)
	}
	if err == nil {
		err = w.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	return Signer{Public: pub.String(), Sign: func(signed []byte) string {
		var b bytes.Buffer
		if err := openpgp.ArmoredDetachSign(&b, e, bytes.NewReader(signed), nil); err != nil {
			t.Fatal(err)
		}
		return b.String() + "\n"
	}}
}
