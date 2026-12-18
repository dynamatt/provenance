package load

import (
	"strings"
	"testing"

	"github.com/dynamatt/provenance/internal/entity"
	"github.com/dynamatt/provenance/internal/history/historytest"
	"github.com/dynamatt/provenance/internal/repo"
)

// A file renamed by hand since HEAD gives its entity a new identity
// (DES-0059): a warning, unless it was renamed to its own identity's
// digits, as fmt does, or is a new entity.
func TestIdentityChanged(t *testing.T) {
	base := map[string]string{"schema/Doc.yaml": docSchema}
	r := historytest.New(t)
	r.Commit(historytest.Commit{Message: "add", Author: on(ann, 1), Files: with(base, map[string]string{
		"DOC/DOC-0001.md": doc("DOC-0001", "title: Pump\n", ""),
		"DOC/DOC-0002.md": doc("DOC-0002", "title: Valve\n", ""),
		"DOC/DOC-0003.md": doc("DOC-0003", "title: Seal\n", ""),
	})})
	r.Write(with(base, map[string]string{
		"DOC/pump.md": doc("DOC-0001", "title: Pump\n", ""), // by hand
		"DOC/" + entity.NameIdentity("DOC-0002") + ".md": doc("DOC-0002", "title: Valve\n", ""), // as fmt does
		"DOC/DOC-0003.md": doc("DOC-0003", "title: Seal\n", ""),
		"DOC/DOC-0004.md": doc("DOC-0004", "title: New\n", ""),
	}))
	res, err := Load(&repo.Repo{Root: r.Dir})
	if err != nil {
		t.Fatal(err)
	}
	got, err := res.IdentityChanged()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != "DOC/pump.md" || got[0].Check != "content/identity-changed" || !got[0].Warning ||
		!strings.Contains(got[0].Msg, "was in DOC/DOC-0001.md, identity "+entity.NameIdentity("DOC-0001")) {
		t.Errorf("got %+v, want one warning for DOC/pump.md", got)
	}
}
