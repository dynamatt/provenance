// Package ledger is the signature ledger (DES-0040): its entries, one file
// each in .signatures/, what makes one valid, and which count. Nothing
// here reads git: whether a signature counts depends on the ledger and the
// content signed alone.
package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Dir is the ledger's folder.
const Dir = ".signatures"

// signedPrefix begins the bytes a signature is over.
const signedPrefix = "provenance-signature-v1\n"

// Removed is the fingerprint of an item approving an entity's removal.
const Removed = "removed"

// File is an entry's file.
type File struct {
	Entry     Entry  `json:"entry"`
	Signature string `json:"signature"`
	Timestamp string `json:"timestamp"`
}

// Entry is what is signed.
type Entry struct {
	Component string   `json:"component"`
	Commit    string   `json:"commit"`
	Items     []Item   `json:"items"`
	Key       string   `json:"key"`
	Meaning   string   `json:"meaning"`
	Role      string   `json:"role"`
	Policy    *Policy  `json:"policy,omitempty"`
	Prev      []string `json:"prev"`
	Signer    Signer   `json:"signer"`
	Withdraws string   `json:"withdraws,omitempty"`
}

// Signer is who signed: the identity of their entity, and its ID and title
// for a reader.
type Signer struct {
	Identity string `json:"identity"`
	ID       string `json:"id"`
	Name     string `json:"name"`
}

// Item is one thing an entry covers: an entity, or the configuration.
type Item struct {
	Identity    string      `json:"identity,omitempty"`
	ID          string      `json:"id,omitempty"`
	Type        string      `json:"type,omitempty"`
	Fingerprint string      `json:"fingerprint,omitempty"`
	Signer      *SignerKeys `json:"signer,omitempty"`
	// Configuration is the configuration's fingerprint (DES-0062), and
	// Files its files.
	Configuration string       `json:"configuration,omitempty"`
	Files         []ConfigFile `json:"files,omitempty"`
}

// ConfigFile is a file of an approved configuration.
type ConfigFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// SignerKeys are what an entry approving a signer's entity approves.
type SignerKeys struct {
	ApprovalKeys []Key    `json:"approval_keys"`
	CommitKeys   []Key    `json:"commit_keys"`
	Roles        []string `json:"roles"`
}

// Key is a public key; Revoked is the day, YYYY-MM-DD in UTC, from which
// it doesn't count.
type Key struct {
	Key     string `json:"key"`
	Revoked string `json:"revoked,omitempty"`
}

// Policy is who approves signers, and who the configuration.
type Policy struct {
	ApprovedBy              RoleMeaning `json:"approved_by"`
	ConfigurationApprovedBy RoleMeaning `json:"configuration_approved_by"`
}

// RoleMeaning is a role and the meaning signed with.
type RoleMeaning struct {
	Role    string `json:"role"`
	Meaning string `json:"meaning"`
}

func (e *Entry) in(rm RoleMeaning) bool { return e.Role == rm.Role && e.Meaning == rm.Meaning }

// SignedBytes are the bytes e's signature is over.
func (e *Entry) SignedBytes() ([]byte, error) {
	if e.Prev == nil {
		e.Prev = []string{}
	}
	b, err := canonical(e)
	if err != nil {
		return nil, err
	}
	return append([]byte(signedPrefix), b...), nil
}

// imprint is the hash the timestamp is over: the signed bytes, then the
// signature.
func imprint(signed, sig []byte) []byte {
	h := sha256.New()
	h.Write(signed)
	h.Write(sig)
	return h.Sum(nil)
}

// Stamper gets a timestamp token over a SHA-256 hash.
type Stamper func(imprint []byte) (token []byte, err error)

// StampChecker checks a token over a SHA-256 hash and returns its time.
type StampChecker func(token, imprint []byte) (time.Time, error)

// Seal signs e with key, timestamps it, and returns the file's name in Dir
// and its bytes.
func Seal(e Entry, key ed25519.PrivateKey, stamp Stamper) (name string, data []byte, err error) {
	e.Key = PublicKey(key.Public().(ed25519.PublicKey))
	if err := e.check(); err != nil {
		return "", nil, err
	}
	signed, err := e.SignedBytes()
	if err != nil {
		return "", nil, err
	}
	sig := ed25519.Sign(key, signed)
	token, err := stamp(imprint(signed, sig))
	if err != nil {
		return "", nil, err
	}
	b64 := base64.StdEncoding.EncodeToString
	data, err = canonical(File{Entry: e, Signature: b64(sig), Timestamp: b64(token)})
	if err != nil {
		return "", nil, err
	}
	data = append(data, '\n')
	return Name(data), data, nil
}

// Name is the name of the file holding data: its SHA-256 and .json.
func Name(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) + ".json"
}

const keyPrefix = "ed25519:"

// PublicKey is how an approval key is written.
func PublicKey(k ed25519.PublicKey) string {
	return keyPrefix + base64.StdEncoding.EncodeToString(k)
}

// ParsePublicKey reads an approval key.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	b64, ok := strings.CutPrefix(s, keyPrefix)
	b, err := base64.StdEncoding.Strict().DecodeString(b64)
	if !ok || err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%q is not an approval key: ed25519: and the base64 of its 32 bytes, as sign keygen prints it", s)
	}
	return b, nil
}

// check reports an entry whose parts don't fit together.
func (e *Entry) check() error {
	switch {
	case e.Component == "" || e.Commit == "" || e.Role == "" || e.Meaning == "" || e.Signer.Identity == "":
		return errors.New("an entry names its component, commit, role, meaning and signer")
	case len(e.Items) == 0:
		return errors.New("an entry covers at least one thing")
	case !slices.IsSorted(e.Prev) || len(slices.Compact(slices.Clone(e.Prev))) != len(e.Prev):
		return errors.New("prev is not sorted")
	}
	seen := map[string]bool{}
	for _, it := range e.Items {
		if (it.Configuration != "") == (it.Identity != "") {
			return errors.New("an item is an entity or the configuration")
		}
		if it.Configuration != "" {
			if len(e.Items) != 1 || len(it.Files) == 0 || it.Signer != nil || it.Fingerprint != "" {
				return errors.New("a configuration is signed alone, with its files")
			}
			if e.Policy == nil && e.Withdraws == "" {
				return errors.New("an entry approving a configuration records its policy")
			}
			continue
		}
		if it.Fingerprint == "" || seen[it.Identity] || len(it.Files) > 0 {
			return fmt.Errorf("item %s: no fingerprint, or listed twice", it.Identity)
		}
		seen[it.Identity] = true
	}
	if e.Policy != nil && len(e.Prev) > 0 && e.Items[0].Configuration == "" {
		return errors.New("only a founding entry and one approving a configuration record a policy")
	}
	return nil
}
