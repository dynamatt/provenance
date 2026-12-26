// Package commitsig checks a git commit's signature against the commit
// keys a project's signers registered (DES-0061): SSH signatures (SSHSIG)
// and OpenPGP ones.
package commitsig

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"golang.org/x/crypto/ssh"
)

const (
	sshBegin = "-----BEGIN SSH SIGNATURE-----"
	sshEnd   = "-----END SSH SIGNATURE-----"
	pgpKey   = "-----BEGIN PGP PUBLIC KEY BLOCK-----"
)

// Key is a commit key as registered: an authorized_keys line, or an
// armoured OpenPGP public key.
type Key struct {
	// ID is the key itself, however it is written: two keys with one ID
	// are one key.
	ID  string
	ssh ssh.PublicKey
	pgp *openpgp.Entity
}

// ParseKey reads a commit key.
func ParseKey(s string) (*Key, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, pgpKey) {
		es, err := openpgp.ReadArmoredKeyRing(strings.NewReader(s))
		if err != nil {
			return nil, fmt.Errorf("not an OpenPGP public key: %w", err)
		}
		if len(es) != 1 {
			return nil, fmt.Errorf("%d OpenPGP keys in one block: register each as a key of its own", len(es))
		}
		if es[0].PrivateKey != nil {
			return nil, errors.New("this is a secret key: register its public half, and treat this one as leaked")
		}
		return &Key{ID: "openpgp:" + hex.EncodeToString(es[0].PrimaryKey.Fingerprint), pgp: es[0]}, nil
	}
	k, _, options, rest, err := ssh.ParseAuthorizedKey([]byte(s))
	if err != nil || len(options) > 0 || len(bytes.TrimSpace(rest)) > 0 {
		return nil, errors.New("a commit key is one line of an SSH public key (ssh-ed25519 AAAA…) or an armoured OpenPGP public key")
	}
	if _, cert := k.(*ssh.Certificate); cert {
		return nil, errors.New("an SSH certificate is not a key: register the key itself")
	}
	return &Key{ID: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))), ssh: k}, nil
}

// Signer is the key among keys that made signature over signed, or nil:
// one of another key, of a form this doesn't read, or that doesn't match.
func Signer(signature string, signed []byte, keys []*Key) *Key {
	signature = strings.TrimSpace(signature)
	if strings.HasPrefix(signature, sshBegin) {
		return sshSigner(signature, signed, keys)
	}
	if strings.HasPrefix(signature, "-----BEGIN PGP SIGNATURE-----") {
		return pgpSigner(signature, signed, keys)
	}
	return nil
}

const magic = "SSHSIG"

// sshsig is the signature's blob after the magic (OpenSSH's
// PROTOCOL.sshsig).
type sshsig struct {
	Version   uint32
	PublicKey string
	Namespace string
	Reserved  string
	Hash      string
	Signature string
}

func sshSigner(signature string, signed []byte, keys []*Key) *Key {
	body, ok := strings.CutSuffix(strings.TrimPrefix(signature, sshBegin), sshEnd)
	if !ok {
		return nil
	}
	blob, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(body), ""))
	if err != nil {
		return nil
	}
	rest, ok := bytes.CutPrefix(blob, []byte(magic))
	var s sshsig
	if !ok || ssh.Unmarshal(rest, &s) != nil || s.Version != 1 || s.Namespace != "git" {
		return nil
	}
	i := slices.IndexFunc(keys, func(k *Key) bool { return k.ssh != nil && string(k.ssh.Marshal()) == s.PublicKey })
	if i < 0 {
		return nil
	}
	var sum []byte
	switch s.Hash {
	case "sha256":
		h := sha256.Sum256(signed)
		sum = h[:]
	case "sha512":
		h := sha512.Sum512(signed)
		sum = h[:]
	default:
		return nil
	}
	var sig ssh.Signature
	if ssh.Unmarshal([]byte(s.Signature), &sig) != nil || sig.Format == ssh.KeyAlgoRSA {
		return nil // ssh-rsa signs with SHA-1
	}
	data := append([]byte(magic), ssh.Marshal(struct{ Namespace, Reserved, Hash, Sum string }{s.Namespace, s.Reserved, s.Hash, string(sum)})...)
	if keys[i].ssh.Verify(data, &sig) != nil {
		return nil
	}
	return keys[i]
}

func pgpSigner(signature string, signed []byte, keys []*Key) *Key {
	block, err := armor.Decode(strings.NewReader(signature))
	if err != nil {
		return nil
	}
	raw, err := io.ReadAll(block.Body)
	if err != nil {
		return nil
	}
	p, err := packet.Read(bytes.NewReader(raw))
	sig, ok := p.(*packet.Signature)
	if err != nil || !ok {
		return nil
	}
	// The key is judged as of the signature, not of today, so the same
	// commit always gives the same answer. The project's own revocation
	// decides from when a key doesn't count (DES-0039).
	config := &packet.Config{Time: func() time.Time { return sig.CreationTime }}
	for _, k := range keys {
		if k.pgp == nil {
			continue
		}
		if _, err := openpgp.CheckDetachedSignature(openpgp.EntityList{k.pgp}, bytes.NewReader(signed), bytes.NewReader(raw), config); err == nil {
			return k
		}
	}
	return nil
}
