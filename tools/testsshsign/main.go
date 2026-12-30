// Command testsshsign signs commits for scripts/acceptance.sh, as git's
// gpg.ssh.program, on a machine that may have no ssh-keygen. Its key is made
// from the text of the key file, so it is a secret from nobody.
//
//	testsshsign -public <key file>             prints the public key
//	testsshsign -Y sign -n git -f <key file> <file>   writes <file>.sig
package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"testing"

	"github.com/dynamatt/provenance/internal/commitsig/commitsigtest"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "-public" {
		s, err := signer(args[1])
		if err != nil {
			return err
		}
		fmt.Println(s.Public)
		return nil
	}
	i := slices.Index(args, "-f")
	if i < 0 || i+1 >= len(args) || !slices.Contains(args, "sign") {
		return fmt.Errorf("unexpected arguments %q", args)
	}
	s, err := signer(args[i+1])
	if err != nil {
		return err
	}
	file := args[len(args)-1]
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return os.WriteFile(file+".sig", []byte(s.Sign(data)), 0o644)
}

func signer(path string) (commitsigtest.Signer, error) {
	seed, err := os.ReadFile(path)
	if err != nil {
		return commitsigtest.Signer{}, err
	}
	return commitsigtest.SSH(fatal{}, string(seed)), nil
}

// fatal stops the command where a test helper would fail its test.
type fatal struct{ testing.TB }

func (fatal) Helper()           {}
func (fatal) Fatal(args ...any) { log.Fatal(args...) }
