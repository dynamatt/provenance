package entity

import "testing"

func TestIdentity(t *testing.T) {
	named := NameIdentity("REQ-0005")
	if !IsIdentity(named) {
		t.Fatalf("NameIdentity = %q, not twelve hex digits", named)
	}
	for _, tc := range []struct{ path, id, want string }{
		{"REQ/REQ-0005.md", "REQ-0005", named},
		{"elsewhere/REQ-0005.md", "REQ-0099", named},        // whatever the folder or ID
		{"REQ/" + named + ".md", "REQ-0005", named},         // fmt's rename keeps it
		{"REQ/3f9a1c07b2e4.md", "REQ-0001", "3f9a1c07b2e4"}, // a hex name is the identity
		{"REQ/3F9A1C07B2E4.md", "REQ-0001", NameIdentity("3F9A1C07B2E4")},
		{"data/complaints.csv", "CPL-2026-0141", "CPL-2026-0141"}, // a row's is its ID
	} {
		if got := Identity(tc.path, tc.id); got != tc.want {
			t.Errorf("Identity(%q, %q) = %q, want %q", tc.path, tc.id, got, tc.want)
		}
	}
	// Pinned: changing the scheme changes every repository's identities.
	if named != "2b54afe2cb3f" {
		t.Fatalf("NameIdentity(REQ-0005) = %q, want 2b54afe2cb3f", named)
	}
}

func TestNewIdentity(t *testing.T) {
	a := NewIdentity("EX", []byte("---\nid: REQ-0006\n"))
	if a != NewIdentity("EX", []byte("---\nid: REQ-0006\n")) || !IsIdentity(a) {
		t.Fatalf("NewIdentity = %q, want the same twelve hex digits each time", a)
	}
	if a == NewIdentity("OTHER", []byte("---\nid: REQ-0006\n")) {
		t.Error("the component code is not part of a new identity")
	}
}
