// Command signmanifest signs a release's manifest (DES-0025) with the
// secret key in RELEASE_SIGNING_KEY, writing SHA256SUMS.minisig beside
// it, in minisign's format, its trusted comment naming the release:
//
//	RELEASE_SIGNING_KEY=… go run ./tools/signmanifest -release v1.2.0 dist/SHA256SUMS
//
// It refuses a key whose public half is not among the keys the binary
// trusts (-keys, default internal/artifact/keys), so a release never
// ships a signature its own binary can't check. The signature is
// deterministic: the same key, manifest and release give the same bytes.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dynamatt/provenance/internal/artifact"
)

func main() {
	release := flag.String("release", "", "the release `version` the manifest is of, such as v1.2.0")
	keys := flag.String("keys", "internal/artifact/keys", "`folder` of the public keys the binary trusts")
	flag.Parse()
	if err := run(*release, *keys, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "signmanifest:", err)
		os.Exit(2)
	}
}

func run(release, keys string, args []string) error {
	if release == "" || len(args) != 1 {
		return errors.New("usage: signmanifest -release <version> [-keys <folder>] <SHA256SUMS>")
	}
	secret := os.Getenv("RELEASE_SIGNING_KEY")
	if secret == "" {
		return errors.New("RELEASE_SIGNING_KEY is not set: a release is signed (DES-0025)")
	}
	sk, err := artifact.ParseSecretKey(secret)
	if err != nil {
		return err
	}
	id := artifact.KeyID(sk.ID)
	b, err := os.ReadFile(filepath.Join(keys, id+".pub"))
	if err != nil {
		return fmt.Errorf("key %s is not one the binary trusts: no %s: %w", id, filepath.Join(keys, id+".pub"), err)
	}
	pub, err := artifact.ParsePublicKey(string(b))
	if err != nil {
		return err
	}
	if !pub.Key.Equal(sk.Public().Key) {
		return fmt.Errorf("%s.pub is not RELEASE_SIGNING_KEY's public half", id)
	}
	manifest, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	if _, err := artifact.ParseManifest(manifest); err != nil {
		return err
	}
	out := filepath.Join(filepath.Dir(args[0]), artifact.SignatureName)
	if err := os.WriteFile(out, []byte(sk.Sign(manifest, artifact.Trusted(release))), 0o644); err != nil {
		return err
	}
	fmt.Printf("signed %s for %s with key %s\n", args[0], release, id)
	return nil
}
