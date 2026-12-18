// Package artifact checks a release binary against its release's signed
// manifest (DES-0025): the binary's SHA-256 against SHA256SUMS, and the
// manifest's signature against a release key. Signatures are minisign's
// format, so the minisign tool checks the same files the same way.
package artifact

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/blake2b"
)

// algorithm is minisign's prehashed Ed25519: the signature is over the
// BLAKE2b-512 of the file. legacy, Ed25519 over the file itself, is read
// too, as minisign reads it.
var algorithm, legacy = [2]byte{'E', 'D'}, [2]byte{'E', 'd'}

// PublicKey is a release key's public half and its ID.
type PublicKey struct {
	ID  [8]byte
	Key ed25519.PublicKey
}

// KeyID is how minisign writes a key's ID: sixteen upper-case hex digits.
func KeyID(id [8]byte) string {
	return fmt.Sprintf("%016X", binary.LittleEndian.Uint64(id[:]))
}

// String is the key as minisign's public key file holds it: a comment
// line naming its ID, then the key.
func (k PublicKey) String() string {
	return "untrusted comment: provenance release key " + KeyID(k.ID) + "\n" + k.Base64() + "\n"
}

// Base64 is the key's line: what minisign -P takes.
func (k PublicKey) Base64() string {
	return base64.StdEncoding.EncodeToString(slicesConcat([]byte{'E', 'd'}, k.ID[:], k.Key))
}

// ParsePublicKey reads a key as a minisign public key file holds it, or
// its base64 line alone.
func ParsePublicKey(s string) (PublicKey, error) {
	line := strings.TrimSpace(s)
	if lines := strings.Split(line, "\n"); len(lines) == 2 && strings.HasPrefix(lines[0], "untrusted comment:") {
		line = strings.TrimSpace(lines[1])
	}
	b, err := base64.StdEncoding.DecodeString(line)
	if err != nil || len(b) != 2+8+ed25519.PublicKeySize || b[0] != 'E' || b[1] != 'd' {
		return PublicKey{}, errors.New("not a minisign public key: a base64 line of 42 bytes starting Ed")
	}
	var k PublicKey
	copy(k.ID[:], b[2:10])
	k.Key = ed25519.PublicKey(b[10:])
	return k, nil
}

// SecretKey is a release key's secret half: what signs a manifest.
type SecretKey struct {
	ID   [8]byte
	Seed []byte
}

// secretPrefix marks a release secret key, so one is never mistaken for
// a public key or another tool's.
const secretPrefix = "provenance-release-secret-key-v1:"

// String is the key as the release workflow's secret holds it, one line.
func (k SecretKey) String() string {
	return secretPrefix + base64.StdEncoding.EncodeToString(slicesConcat(k.ID[:], k.Seed))
}

// ParseSecretKey reads a key String wrote.
func ParseSecretKey(s string) (SecretKey, error) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(s), secretPrefix)
	b, err := base64.StdEncoding.DecodeString(rest)
	if !ok || err != nil || len(b) != 8+ed25519.SeedSize {
		return SecretKey{}, errors.New("not a provenance release secret key (" + secretPrefix + "…)")
	}
	k := SecretKey{Seed: b[8:]}
	copy(k.ID[:], b[:8])
	return k, nil
}

// Public is the key's public half.
func (k SecretKey) Public() PublicKey {
	return PublicKey{ID: k.ID, Key: ed25519.NewKeyFromSeed(k.Seed).Public().(ed25519.PublicKey)}
}

// Sign is the minisign signature file of msg, prehashed, with its trusted
// comment. Ed25519 is deterministic, so the same key, file and comment
// give the same signature (Rule 6).
func (k SecretKey) Sign(msg []byte, trusted string) string {
	priv := ed25519.NewKeyFromSeed(k.Seed)
	h := blake2b.Sum512(msg)
	sig := ed25519.Sign(priv, h[:])
	global := ed25519.Sign(priv, slicesConcat(sig, []byte(trusted)))
	enc := base64.StdEncoding.EncodeToString
	return "untrusted comment: signature from provenance release key " + KeyID(k.ID) + "\n" +
		enc(slicesConcat(algorithm[:], k.ID[:], sig)) + "\n" +
		"trusted comment: " + trusted + "\n" +
		enc(global) + "\n"
}

// Signature is a minisign signature file read.
type Signature struct {
	Algorithm [2]byte
	KeyID     [8]byte
	Sig       []byte
	// Trusted is the trusted comment, which the global signature covers.
	Trusted string
	Global  []byte
}

// ParseSignature reads a minisign signature file.
func ParseSignature(s string) (*Signature, error) {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
	bad := errors.New("not a minisign signature: four lines, the second and fourth base64, the third the trusted comment")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "untrusted comment:") {
		return nil, bad
	}
	trusted, ok := strings.CutPrefix(lines[2], "trusted comment: ")
	if !ok {
		return nil, bad
	}
	b, err := base64.StdEncoding.DecodeString(lines[1])
	if err != nil || len(b) != 2+8+ed25519.SignatureSize {
		return nil, bad
	}
	global, err := base64.StdEncoding.DecodeString(lines[3])
	if err != nil || len(global) != ed25519.SignatureSize {
		return nil, bad
	}
	sig := &Signature{Sig: b[10:], Trusted: trusted, Global: global}
	copy(sig.Algorithm[:], b[:2])
	copy(sig.KeyID[:], b[2:10])
	if sig.Algorithm != algorithm && sig.Algorithm != legacy {
		return nil, fmt.Errorf("unknown signature algorithm %q", sig.Algorithm[:])
	}
	return sig, nil
}

// Verify reports whether sig is k's signature of msg, its trusted comment
// included.
func (sig *Signature) Verify(k PublicKey, msg []byte) error {
	if sig.KeyID != k.ID {
		return fmt.Errorf("signed by key %s, not %s", KeyID(sig.KeyID), KeyID(k.ID))
	}
	signed := msg
	if sig.Algorithm == algorithm {
		h := blake2b.Sum512(msg)
		signed = h[:]
	}
	if !ed25519.Verify(k.Key, signed, sig.Sig) {
		return errors.New("the signature does not match the file")
	}
	if !ed25519.Verify(k.Key, slicesConcat(sig.Sig, []byte(sig.Trusted)), sig.Global) {
		return errors.New("the trusted comment does not match its signature")
	}
	return nil
}

func slicesConcat(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
