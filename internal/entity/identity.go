package entity

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
)

// IdentityLen is the number of hex digits in an identity (DES-0059).
const IdentityLen = 12

// identitySalt starts the hash of a file name that isn't an identity, so
// the scheme can change without one name meaning two identities.
const identitySalt = "provenance-identity-v1"

// Identity is the entity's identity (DES-0059): what history, export
// stamps and diff follow, whatever its ID.
func (e *Entity) Identity() string { return Identity(e.Path, e.ID) }

// Identity is the identity of the entity with ID id read from the file p
// (DES-0059). A Markdown file's name, without .md, is its entity's
// identity when it is twelve lower-case hex digits; any other name's
// identity is the start of the hash of it. A file of another source, such
// as a CSV file, holds many entities: each one's identity is its ID.
func Identity(p, id string) string {
	base := path.Base(p)
	if !strings.EqualFold(path.Ext(base), ".md") {
		return id
	}
	stem := base[:len(base)-len(".md")]
	if IsIdentity(stem) {
		return stem
	}
	return NameIdentity(stem)
}

// NameIdentity is the identity of a file named name, without .md, that
// isn't itself an identity: the first twelve hex digits of the SHA-256 of
// provenance-identity-v1, a NUL byte and name.
func NameIdentity(name string) string {
	sum := sha256.Sum256([]byte(identitySalt + "\x00" + name))
	return hex.EncodeToString(sum[:])[:IdentityLen]
}

// NewIdentity names a new entity's file (DES-0059): the first twelve hex
// digits of the SHA-256 of the component code, a NUL byte and the file's
// contents, so the same file in the same component is named alike.
func NewIdentity(code string, contents []byte) string {
	h := sha256.New()
	h.Write([]byte(code))
	h.Write([]byte{0})
	h.Write(contents)
	return hex.EncodeToString(h.Sum(nil))[:IdentityLen]
}

// IsIdentity reports whether s is twelve lower-case hex digits.
func IsIdentity(s string) bool {
	if len(s) != IdentityLen {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
