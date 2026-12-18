package load

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/refs"
	"github.com/dynamatt/provenance/internal/repo"
)

// Two branches each add DOC-0002 and a reference to it, and merge
// (DES-0008): each reference means its own side's entity; one written
// after the merge, or not yet committed, is ambiguous. On the merge, the
// duplicate-id problem names both sides and the command for the branch's.
func TestAttribute(t *testing.T) {
	const ours, theirs = "aaaaaaaaaaaa", "bbbbbbbbbbbb"
	base := map[string]string{
		"schema/Doc.yaml":     docSchema,
		"DOC/000000000001.md": doc("DOC-0001", "title: Pump\n", "Pump.\n"),
	}
	r := historytest.New(t)
	c1 := r.Commit(historytest.Commit{Message: "base", Author: on(ann, 1), Files: base})
	mainFiles := with(base, map[string]string{
		"DOC/" + ours + ".md": doc("DOC-0002", "title: Valve\n", "Valve.\n"),
		"DOC/000000000003.md": doc("DOC-0003", "title: Uses valve\n", "Needs [[DOC-0002]].\n"),
	})
	c2 := r.Commit(historytest.Commit{Message: "main", Author: on(ann, 2), Parents: []string{c1}, Files: mainFiles})
	branchFiles := with(base, map[string]string{
		"DOC/" + theirs + ".md": doc("DOC-0002", "title: Seal\n", "Seal.\n"),
		"DOC/000000000004.md":   doc("DOC-0004", "title: Uses seal\n", "Needs [[DOC-0002]].\n"),
	})
	c3 := r.Commit(historytest.Commit{Message: "branch", Author: on(bea, 3), Parents: []string{c1}, Files: branchFiles})
	merged := with(mainFiles, branchFiles)
	c4 := r.Commit(historytest.Commit{Message: "merge", Author: on(ann, 4), Parents: []string{c2, c3}, Files: merged})

	res, err := Load(&repo.Repo{Root: r.Dir})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	for _, p := range res.Problems {
		if p.Check == "content/duplicate-id" {
			msgs = append(msgs, p.Msg)
		}
	}
	if err := res.MergedDuplicates(); err != nil {
		t.Fatal(err)
	}
	want := "rename the branch's: provenance rename " + theirs + " --next"
	for _, p := range res.Problems {
		if p.Check == "content/duplicate-id" && !strings.Contains(p.Msg, want) {
			t.Errorf("duplicate-id on the merge: %q, want it to end %q (was %q)", p.Msg, want, msgs)
		}
	}

	afterMerge := with(merged, map[string]string{
		"DOC/000000000005.md": doc("DOC-0005", "title: Later\n", "Needs [[DOC-0002]].\n"),
	})
	r.Commit(historytest.Commit{Message: "later", Author: on(ann, 5), Parents: []string{c4}, Files: afterMerge})
	r.Write(with(afterMerge, map[string]string{
		"DOC/000000000001.md": doc("DOC-0001", "title: Pump\n", "Pump.\n\nSee [[DOC-0002]].\n"),
	}))

	res, err = Load(&repo.Repo{Root: r.Dir})
	if err != nil {
		t.Fatal(err)
	}
	found, err := refs.Find(refs.Files{FS: res.Repo.Files(), Schema: res.Schema, Parsed: append(slices.Clone(res.Parsed), res.Duplicates...)}, "DOC-0002")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ident           string
		mine, ambiguous string
	}{
		{theirs, "DOC/000000000004.md:6 link, DOC/" + theirs + ".md:2 id", "DOC/000000000001.md:8 link, DOC/000000000005.md:6 link"},
		{ours, "DOC/000000000003.md:6 link, DOC/" + ours + ".md:2 id", "DOC/000000000001.md:8 link, DOC/000000000005.md:6 link"},
	} {
		mine, ambiguous, err := res.Attribute("DOC-0002", tc.ident, found)
		if err != nil {
			t.Fatal(err)
		}
		if got := list(mine); got != tc.mine {
			t.Errorf("%s's: %s, want %s", tc.ident, got, tc.mine)
		}
		if got := list(ambiguous); got != tc.ambiguous {
			t.Errorf("%s ambiguous: %s, want %s", tc.ident, got, tc.ambiguous)
		}
	}
}

func list(rs []refs.Ref) string {
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("%s:%d %s", r.Path, r.Line, r.Kind))
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}
