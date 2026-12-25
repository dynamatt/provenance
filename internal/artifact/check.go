package artifact

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// ReleaseURL is where each release's files are downloaded from:
// <ReleaseURL>/<version>/SHA256SUMS. Tests point it elsewhere.
var ReleaseURL = "https://github.com/dynamatt/provenance/releases/download"

// ManifestName and SignatureName are the release files a check reads.
const (
	ManifestName  = "SHA256SUMS"
	SignatureName = "SHA256SUMS.minisig"
)

// Trusted is the trusted comment a release's manifest is signed with, so
// one release's manifest can't stand for another's.
func Trusted(release string) string { return "provenance " + release + " " + ManifestName }

// ReleaseOf is the release a trusted comment names, "" for another.
func ReleaseOf(trusted string) string {
	f := strings.Fields(trusted)
	if len(f) != 3 || f[0] != "provenance" || f[2] != ManifestName {
		return ""
	}
	return f[1]
}

// HashFile is the SHA-256 of the file at p, which is only read.
func HashFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Download is a release file from ReleaseURL.
func Download(ctx context.Context, release, name string) ([]byte, error) {
	url := strings.TrimSuffix(ReleaseURL, "/") + "/" + release + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, &NotFoundError{URL: url}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// NotFoundError is a release file the release doesn't have.
type NotFoundError struct{ URL string }

func (e *NotFoundError) Error() string { return e.URL + ": not found" }

// Result is what a check found.
type Result struct {
	SHA256 string
	// Release is the release whose manifest it was checked against, as
	// its signature names it.
	Release string
	// Entry is the manifest's line with the file's hash; nil when none.
	Entry *Entry
	// Key is the key that signed the manifest; BuiltIn when it is one the
	// binary holds rather than one given.
	Key     PublicKey
	BuiltIn bool
}

// Failure is a check that ran and failed: an expected failure, exit 1.
type Failure struct{ Msg string }

func (e *Failure) Error() string { return e.Msg }

func failf(format string, args ...any) error { return &Failure{Msg: fmt.Sprintf(format, args...)} }

// Check checks a file's hash sum against manifest and its signature sig:
// signed by one of keys, naming release (any, for ""), and listing sum.
// builtIn says keys are the binary's own. A failure is a *Failure.
func Check(sum string, manifest, sig []byte, keys []PublicKey, builtIn bool, release string) (*Result, error) {
	s, err := ParseSignature(string(sig))
	if err != nil {
		return nil, failf("%s: %v", SignatureName, err)
	}
	var key *PublicKey
	for i := range keys {
		if keys[i].ID == s.KeyID {
			key = &keys[i]
		}
	}
	if key == nil {
		var ids []string
		for _, k := range keys {
			ids = append(ids, KeyID(k.ID))
		}
		trusted := "none"
		if len(ids) > 0 {
			trusted = strings.Join(ids, ", ")
		}
		return nil, failf("%s is signed by key %s, which is not trusted (trusted: %s)", ManifestName, KeyID(s.KeyID), trusted)
	}
	if err := s.Verify(*key, manifest); err != nil {
		return nil, failf("%s: bad signature: %v", ManifestName, err)
	}
	signed := ReleaseOf(s.Trusted)
	switch {
	case signed == "":
		return nil, failf("%s's signature names no release (trusted comment %q)", ManifestName, s.Trusted)
	case release != "" && signed != release:
		return nil, failf("%s is %s's, not %s's", ManifestName, signed, release)
	}
	entries, err := ParseManifest(manifest)
	if err != nil {
		return nil, failf("%v", err)
	}
	return &Result{SHA256: sum, Release: signed, Entry: Find(entries, sum), Key: *key, BuiltIn: builtIn}, nil
}

// IsFailure reports whether err is a check that failed, not one that
// could not run.
func IsFailure(err error) bool {
	var f *Failure
	return errors.As(err, &f)
}
