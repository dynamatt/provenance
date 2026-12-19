// Command releasekey makes a release key (DES-0025): it writes the public
// half to the keys built into the binary, internal/artifact/keys/<ID>.pub,
// and prints the secret half once, on standard output, for the release
// workflow's RELEASE_SIGNING_KEY secret. Nothing else keeps the secret.
//
//	go run ./tools/releasekey | gh secret set RELEASE_SIGNING_KEY --env release
//
// -dir writes the public half elsewhere: the release workflow makes a
// throwaway key so, to check its signing steps on every run.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dynamatt/provenance/internal/artifact"
)

func main() {
	dir := flag.String("dir", "internal/artifact/keys", "folder to write the public key `file` <ID>.pub in")
	flag.Parse()
	if err := run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "releasekey:", err)
		os.Exit(2)
	}
}

func run(dir string) error {
	var sk artifact.SecretKey
	if _, err := rand.Read(sk.ID[:]); err != nil {
		return err
	}
	sk.Seed = make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(sk.Seed); err != nil {
		return err
	}
	pub := sk.Public()
	p := filepath.Join(dir, artifact.KeyID(pub.ID)+".pub")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(pub.String()), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "releasekey: wrote %s; the secret key, printed once, follows on standard output\n", p)
	fmt.Println(sk.String())
	return nil
}
