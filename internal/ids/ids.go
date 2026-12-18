// Package ids makes and checks entity IDs (DES-0007): the next number in
// a type's series, and whether an ID has its type's form, for new and
// rename.
package ids

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/schema"
)

// Next is the next free ID in t's series: its prefix and one more than
// the highest number any of taken has after that prefix, at least four
// digits (PREFIX-0001 when none has). Every type sharing the prefix
// numbers in one series, so taken holds every ID in the repository.
func Next(t *schema.Type, taken ...[]string) string {
	n := 0
	prefix := t.IDPrefix + "-"
	for _, list := range taken {
		for _, id := range list {
			digits, ok := strings.CutPrefix(id, prefix)
			if !ok || !allDigits(digits) {
				continue
			}
			if v, err := strconv.Atoi(digits); err == nil && v > n {
				n = v
			}
		}
	}
	return fmt.Sprintf("%s%04d", prefix, n+1)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Check reports an ID not of t's form: PREFIX-NNNN for auto IDs, a
// lower-case name for manual ones (DES-0007), never a file's identity
// (DES-0059).
func Check(t *schema.Type, id string) error {
	if t.ManualIDs {
		if !schema.ManualID.MatchString(id) || entity.IsIdentity(id) {
			return fmt.Errorf("%s is not a manual ID of a %s: lower-case letters, digits and hyphens, starting with a letter, and not twelve hex digits", id, t.Name)
		}
		return nil
	}
	if !regexp.MustCompile(`^` + regexp.QuoteMeta(t.IDPrefix) + `-[0-9]{4,}$`).MatchString(id) {
		return fmt.Errorf("%s is not %s-NNNN, the form of a %s ID", id, t.IDPrefix, t.Name)
	}
	return nil
}
