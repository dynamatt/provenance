package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"golang.org/x/crypto/nacl/secretbox"
	"golang.org/x/crypto/scrypt"
)

// keyFile is a signer's approval key, locked with its passphrase
// (DES-0039).
type keyFile struct {
	Format string `json:"format"`
	Public string `json:"public"`
	KDF    string `json:"kdf"`
	N      int    `json:"n"`
	R      int    `json:"r"`
	P      int    `json:"p"`
	Salt   string `json:"salt"`
	Nonce  string `json:"nonce"`
	Box    string `json:"box"`
}

const (
	keyFormat                 = "provenance-key-v1"
	scryptN, scryptR, scryptP = 1 << 17, 8, 1
)

// ErrPassphrase is a key file opened with the wrong passphrase.
var ErrPassphrase = errors.New("wrong passphrase")

// NewKey makes an approval key: its file, locked with passphrase, and its
// public half.
func NewKey(passphrase []byte) (file []byte, public string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	salt := make([]byte, 16)
	var nonce [24]byte
	if _, err := rand.Read(salt); err != nil {
		return nil, "", err
	}
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, "", err
	}
	k, err := lockKey(passphrase, salt, scryptN, scryptR, scryptP)
	if err != nil {
		return nil, "", err
	}
	b64 := base64.StdEncoding.EncodeToString
	f := keyFile{Format: keyFormat, Public: PublicKey(pub), KDF: "scrypt", N: scryptN, R: scryptR, P: scryptP,
		Salt: b64(salt), Nonce: b64(nonce[:]), Box: b64(secretbox.Seal(nil, priv.Seed(), &nonce, k))}
	file, err = json.MarshalIndent(f, "", "  ")
	return append(file, '\n'), f.Public, err
}

// KeyFileName is the file name of the public key's key file: the first 16
// hex digits of the SHA-256 of the public key as written.
func KeyFileName(public string) string {
	sum := sha256.Sum256([]byte(public))
	return hex.EncodeToString(sum[:8]) + ".json"
}

// KeyFilePublic is the public key of a key file.
func KeyFilePublic(file []byte) (string, error) {
	f, err := readKeyFile(file)
	return f.Public, err
}

func readKeyFile(file []byte) (keyFile, error) {
	var f keyFile
	if err := json.Unmarshal(file, &f); err != nil || f.Format != keyFormat {
		return f, errors.New("not a Provenance key file")
	}
	// Bounds what a file can ask of memory: 128·N·r bytes.
	if f.KDF != "scrypt" || f.N < 1<<14 || f.N > 1<<20 || f.R != 8 || f.P != 1 {
		return f, fmt.Errorf("unknown key derivation %s, n %d, r %d, p %d", f.KDF, f.N, f.R, f.P)
	}
	return f, nil
}

// OpenKey unlocks a key file. A wrong passphrase is ErrPassphrase.
func OpenKey(file, passphrase []byte) (ed25519.PrivateKey, error) {
	f, err := readKeyFile(file)
	if err != nil {
		return nil, err
	}
	dec := func(s string) []byte { b, _ := base64.StdEncoding.DecodeString(s); return b }
	k, err := lockKey(passphrase, dec(f.Salt), f.N, f.R, f.P)
	if err != nil {
		return nil, err
	}
	var nonce [24]byte
	copy(nonce[:], dec(f.Nonce))
	seed, ok := secretbox.Open(nil, dec(f.Box), &nonce, k)
	if !ok || len(seed) != ed25519.SeedSize {
		return nil, ErrPassphrase
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if PublicKey(priv.Public().(ed25519.PublicKey)) != f.Public {
		return nil, errors.New("the key file's public key is not its secret key's")
	}
	return priv, nil
}

func lockKey(passphrase, salt []byte, n, r, p int) (*[32]byte, error) {
	b, err := scrypt.Key(passphrase, salt, n, r, p, 32)
	if err != nil {
		return nil, err
	}
	return (*[32]byte)(b), nil
}
