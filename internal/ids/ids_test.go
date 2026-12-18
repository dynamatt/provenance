package ids

import (
	"testing"

	"github.com/dynamatt/provenance/internal/schema"
)

func TestNext(t *testing.T) {
	req := &schema.Type{Name: "Requirement", IDPrefix: "REQ"}
	for _, tc := range []struct {
		taken [][]string
		want  string
	}{
		{nil, "REQ-0001"},
		{[][]string{{"REQ-0001", "REQ-0007", "DES-0009", "REQ-x", "REQ-"}}, "REQ-0008"},
		{[][]string{{"REQ-0003"}, {"REQ-0012"}}, "REQ-0013"}, // free on both branches
		{[][]string{{"REQ-9999"}}, "REQ-10000"},
	} {
		if got := Next(req, tc.taken...); got != tc.want {
			t.Errorf("Next(%v) = %s, want %s", tc.taken, got, tc.want)
		}
	}
}

func TestCheck(t *testing.T) {
	req := &schema.Type{Name: "Requirement", IDPrefix: "REQ"}
	sev := &schema.Type{Name: "Severity", ManualIDs: true}
	for _, tc := range []struct {
		t  *schema.Type
		id string
		ok bool
	}{
		{req, "REQ-0001", true}, {req, "REQ-1", false}, {req, "DES-0001", false},
		{sev, "catastrophic", true}, {sev, "Major", false}, {sev, "abcdef012345", false}, {sev, "REQ-0001", false},
	} {
		if err := Check(tc.t, tc.id); (err == nil) != tc.ok {
			t.Errorf("Check(%s, %s) = %v", tc.t.Name, tc.id, err)
		}
	}
}
