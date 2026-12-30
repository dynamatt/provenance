package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const statusEnum = "enum: ApprovalStatus\nvalues: [draft, approved]\n"

const requirement = `type: Requirement
id_prefix: REQ
fields:
  - name: title
    type: string
    title: true
    required: true
  - name: statement
    type: text
    body: true
  - name: status
    type: ApprovalStatus
    required: true
  - name: implements
    type: link
    target: [UserNeed]
    cardinality: many
    reverse_name: implemented_by
  - name: order
    type: number
  - name: failure_modes
    type: list
    fields:
      - name: severity
        type: link
        target: [SeverityLevel]
        cardinality: one
      - name: row_rating
        type: calculated
        formula: "severity.score * 2"
`

func TestLoad(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/enums/ApprovalStatus.yaml", statusEnum)
	write(t, root, "schema/Requirement.yaml", requirement)
	write(t, root, "schema/notes.txt", "ignored")

	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if e := s.Enums["ApprovalStatus"]; e == nil || strings.Join(e.Values, ",") != "draft,approved" {
		t.Errorf("enum = %+v", e)
	}
	req := s.Types["Requirement"]
	if req == nil || req.IDPrefix != "REQ" || req.File != "schema/Requirement.yaml" {
		t.Fatalf("type = %+v", req)
	}
	var names []string
	for _, f := range req.Fields {
		names = append(names, f.Name+":"+string(f.Kind))
	}
	if got := strings.Join(names, " "); got != "title:string statement:text status:enum implements:link order:number failure_modes:list" {
		t.Errorf("fields in order = %s", got)
	}
	if req.BodyField == nil || req.BodyField.Name != "statement" {
		t.Errorf("BodyField = %+v", req.BodyField)
	}
	status := req.Fields[2]
	if status.EnumName != "ApprovalStatus" {
		t.Errorf("status = %+v", status)
	}
	impl := req.Fields[3]
	if impl.Cardinality != "many" || impl.ReverseName != "implemented_by" || strings.Join(impl.Target, ",") != "UserNeed" {
		t.Errorf("implements = %+v", impl)
	}
	fm := req.Fields[5]
	if len(fm.Fields) != 2 || fm.Fields[1].Kind != Calculated || fm.Fields[1].Formula != "severity.score * 2" {
		t.Errorf("failure_modes sub-fields = %+v", fm.Fields)
	}
	if req.Fields[0].Line != 4 {
		t.Errorf("title line = %d, want 4", req.Fields[0].Line)
	}
}

func TestLoadWithoutSchemaFolder(t *testing.T) {
	s, err := Load(t.TempDir())
	if err != nil || len(s.Types) != 0 {
		t.Errorf("Load = %+v, %v", s, err)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		name, file, content, want string
	}{
		{"unknown type", "schema/R.yaml", "type: R\nfields:\n  - name: title\n    type: strnig\n",
			`schema/R.yaml:4: field "title": unknown type "strnig" (expected string, text, number, date, boolean, link, list, calculated, query, or an enum: ApprovalStatus)`},
		{"missing type name", "schema/R.yaml", "id_prefix: R\n", "schema/R.yaml:1: missing type name"},
		{"missing field type", "schema/R.yaml", "type: R\nfields:\n  - name: title\n", `schema/R.yaml:3: field "title": missing type`},
		{"unnamed field", "schema/R.yaml", "type: R\nfields:\n  - type: string\n", "schema/R.yaml:3: field without a name"},
		{"duplicate field", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: string}\n  - {name: a, type: number}\n",
			`schema/R.yaml:4: field "a" is declared twice (first at line 3)`},
		{"field named code_blocks", "schema/R.yaml", "type: R\nfields:\n  - {name: code_blocks, type: string}\n",
			`schema/R.yaml:3: field "code_blocks": code_blocks is the list every entity derives from its Markdown; choose another name`},
		{"reverse_name code_blocks", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: link, target: [R], cardinality: one, reverse_name: code_blocks}\n",
			`schema/R.yaml:3: field "a": reverse_name code_blocks is the list every entity derives from its Markdown; choose another name`},
		{"two body fields", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: text, body: true}\n  - {name: b, type: text, body: true}\n",
			`schema/R.yaml:4: field "b": only one field may set body: true ("a" already does)`},
		{"body not text", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: string, body: true}\n",
			`schema/R.yaml:3: field "a": body: true is only allowed on a top-level text field`},
		{"link without cardinality", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: link, target: [R]}\n",
			`schema/R.yaml:3: field "a": link cardinality must be one or many, got ""`},
		{"list without fields", "schema/R.yaml", "type: R\nfields:\n  - {name: rows, type: list}\n",
			`schema/R.yaml:3: field "rows": a list needs fields: for its rows, or of: naming its item type`},
		{"list with fields and of", "schema/R.yaml", "type: R\nfields:\n  - name: rows\n    type: list\n    of: string\n    fields:\n      - {name: x, type: string}\n",
			`schema/R.yaml:5: field "rows": a list takes fields: or of:, not both`},
		{"of on a non-list", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: string, of: number}\n",
			`schema/R.yaml:3: field "a": of: applies only to type: list`},
		{"unknown item type", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: list, of: strnig}\n",
			`schema/R.yaml:3: field "a": unknown list item type "strnig" (expected string, text, number, date, boolean, or an enum: ApprovalStatus, or a record: Equipment)`},
		{"list of links", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: list, of: link}\n",
			`schema/R.yaml:3: field "a": a list of links is declared as type: link with cardinality: many`},
		{"list of entities", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: list, of: R}\n",
			`schema/R.yaml:3: field "a": a list cannot hold R entities; link to them with type: link, target: [R], cardinality: many`},
		{"record as a field type", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: Equipment}\n",
			`schema/R.yaml:3: field "a": record Equipment holds a list's rows; declare type: list with of: Equipment`},
		{"bad record field", "schema/records/Part.yaml", "record: Part\nfields:\n  - {name: x, type: nope}\n",
			`schema/records/Part.yaml:3: field "x" in record "Part": unknown type "nope"`},
		{"body in a record", "schema/records/Part.yaml", "record: Part\nfields:\n  - {name: x, type: text, body: true}\n",
			`schema/records/Part.yaml:3: field "x" in record "Part": body: true is only allowed on a top-level text field`},
		{"missing record name", "schema/records/Part.yaml", "fields: []\n", "schema/records/Part.yaml:1: missing record name (record: <Name>)"},
		{"record named like builtin", "schema/records/Part.yaml", "record: date\n", "schema/records/Part.yaml:1: record date has the same name as a built-in field type"},
		{"record named like enum", "schema/records/Part.yaml", "record: ApprovalStatus\n", "schema/records/Part.yaml:1: record ApprovalStatus has the same name as the enum declared in schema/enums/ApprovalStatus.yaml"},
		{"duplicate record", "schema/records/Part.yaml", "record: Equipment\n", "schema/records/Part.yaml:1: record Equipment is already declared in schema/records/Equipment.yaml"},
		{"type named like record", "schema/S.yaml", "type: Equipment\n", "schema/S.yaml:1: type Equipment has the same name as the record declared in schema/records/Equipment.yaml"},
		{"bad sub-field", "schema/R.yaml", "type: R\nfields:\n  - name: rows\n    type: list\n    fields:\n      - {name: x, type: nope}\n",
			`schema/R.yaml:6: field "x" in list "rows": unknown type "nope"`},
		{"type is not a mapping", "schema/R.yaml", "- a\n", "schema/R.yaml: expected a mapping"},
		{"syntax error", "schema/R.yaml", "type: R\nfields: [\n", "schema/R.yaml:"},
		{"wrong value type", "schema/R.yaml", "type: R\nfields:\n  - {name: a, type: string, required: maybe}\n", "schema/R.yaml:3: cannot construct"},
		{"enum named like builtin", "schema/enums/E.yaml", "enum: string\nvalues: [a]\n", "schema/enums/E.yaml:1: enum string has the same name as a built-in field type"},
		{"type named like enum", "schema/S.yaml", "type: ApprovalStatus\n", "schema/S.yaml:1: type ApprovalStatus has the same name as the enum declared in schema/enums/ApprovalStatus.yaml"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, "schema/enums/ApprovalStatus.yaml", statusEnum)
			write(t, root, "schema/records/Equipment.yaml", "record: Equipment\nfields:\n  - {name: name, type: string}\n")
			write(t, root, tc.file, tc.content)
			_, err := Load(root)
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("err = %v\nwant prefix %s", err, tc.want)
			}
		})
	}
}

func TestListOf(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/enums/ApprovalStatus.yaml", statusEnum)
	write(t, root, "schema/records/Equipment.yaml", `record: Equipment
fields:
  - {name: name, type: string}
  - {name: parts, type: list, of: Part}
`)
	write(t, root, "schema/records/Part.yaml", "record: Part\nfields:\n  - {name: serial, type: string}\n")
	write(t, root, "schema/Evidence.yaml", `type: Evidence
fields:
  - {name: equipment_used, type: list, of: Equipment}
  - {name: standards, type: list, of: string}
  - {name: readings, type: list, of: number}
  - {name: reviews, type: list, of: ApprovalStatus}
`)
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	ev := s.Types["Evidence"]
	eq := ev.Field("equipment_used")
	if eq.Kind != List || eq.Record != "Equipment" || eq.Elem != nil || len(eq.Fields) != 2 || eq.Fields[0] != s.Records["Equipment"].Fields[0] {
		t.Errorf("equipment_used = %+v, want the Equipment record's rows", eq)
	}
	if parts := eq.Fields[1]; parts.Record != "Part" || len(parts.Fields) != 1 {
		t.Errorf("record field parts = %+v, want the Part record's rows", parts)
	}
	for name, want := range map[string]string{"standards": "string:", "readings": "number:", "reviews": "enum:ApprovalStatus"} {
		f := ev.Field(name)
		if f.Kind != List || f.Elem == nil || f.Fields != nil {
			t.Errorf("%s = %+v, want an item list", name, f)
			continue
		}
		if got := string(f.Elem.Kind) + ":" + f.Elem.EnumName; got != want || f.Elem.Name != name {
			t.Errorf("%s items = %s %q, want %s named %q", name, got, f.Elem.Name, want, name)
		}
	}
}

func TestRecordContainingItselfFails(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/records/A.yaml", "record: A\nfields:\n  - {name: bs, type: list, of: B}\n")
	write(t, root, "schema/records/B.yaml", "record: B\nfields:\n  - {name: as, type: list, of: A}\n")
	_, err := Load(root)
	want := `schema/records/B.yaml:3: field "as" in record "B": record A contains itself (A → B → A)`
	if err == nil || err.Error() != want {
		t.Errorf("err = %v\nwant %s", err, want)
	}
}

func TestFacetsFromRecordRows(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/records/Mode.yaml", `record: Mode
fields:
  - {name: control, type: link, target: [Protocol], cardinality: one, reverse_name: verifies}
`)
	write(t, root, "schema/Risk.yaml", "type: Risk\nfields:\n  - {name: modes, type: list, of: Mode}\n")
	write(t, root, "schema/Protocol.yaml", "type: Protocol\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Types["Protocol"].Facets
	if len(f) != 1 || f[0].Name != "verifies" || f[0].Sources[0].Type.Name != "Risk" || f[0].Sources[0].List.Name != "modes" {
		t.Fatalf("Protocol facets = %+v", f)
	}

	// A clash is reported where the link is declared: in the record.
	write(t, root, "schema/Protocol.yaml", "type: Protocol\nfields:\n  - {name: verifies, type: string}\n")
	_, err = Load(root)
	if err == nil || !strings.HasPrefix(err.Error(), `schema/records/Mode.yaml:3: field "control": reverse_name "verifies" repeats`) {
		t.Errorf("err = %v", err)
	}
}

func TestDuplicateTypeAcrossFiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/A.yaml", "type: Requirement\n")
	write(t, root, "schema/B.yaml", "type: Requirement\n")
	_, err := Load(root)
	if err == nil || err.Error() != "schema/B.yaml:1: type Requirement is already declared in schema/A.yaml" {
		t.Errorf("err = %v", err)
	}
}

func TestFacetsFromReverseNames(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/Requirement.yaml", `type: Requirement
fields:
  - {name: implements, type: link, target: [UserNeed], cardinality: many, reverse_name: implemented_by}
  - {name: verified_by, type: link, target: [Protocol, Nowhere], cardinality: many, reverse_name: verifies}
  - {name: parent, type: link, target: [Requirement], cardinality: one}
`)
	write(t, root, "schema/Design.yaml", `type: Design
fields:
  - {name: implements, type: link, target: [UserNeed], cardinality: many, reverse_name: implemented_by}
`)
	write(t, root, "schema/Risk.yaml", `type: Risk
fields:
  - name: modes
    type: list
    fields:
      - {name: control, type: link, target: [Protocol], cardinality: one, reverse_name: controls}
`)
	write(t, root, "schema/UserNeed.yaml", "type: UserNeed\n")
	write(t, root, "schema/Protocol.yaml", "type: Protocol\n")

	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	facets := func(typ string) string {
		var out []string
		for _, f := range s.Types[typ].Facets {
			var srcs []string
			for _, src := range f.Sources {
				name := src.Type.Name + "." + src.Field.Name
				if src.List != nil {
					name = src.Type.Name + "." + src.List.Name + "[]." + src.Field.Name
				}
				srcs = append(srcs, name)
			}
			out = append(out, f.Name+"<-"+strings.Join(srcs, "+"))
		}
		return strings.Join(out, " ")
	}
	if got := facets("UserNeed"); got != "implemented_by<-Design.implements+Requirement.implements" {
		t.Errorf("UserNeed facets = %s", got)
	}
	if got := facets("Protocol"); got != "controls<-Risk.modes[].control verifies<-Requirement.verified_by" {
		t.Errorf("Protocol facets = %s", got)
	}
	if got := facets("Requirement"); got != "" {
		t.Errorf("a link without reverse_name gave facets: %s", got)
	}
}

func TestReverseNameRepeatingATargetFieldFails(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/Requirement.yaml", `type: Requirement
fields:
  - {name: verified_by, type: link, target: [Protocol], cardinality: many, reverse_name: verifies}
`)
	write(t, root, "schema/Protocol.yaml", `type: Protocol
fields:
  - {name: verifies, type: link, target: [Requirement], cardinality: many}
`)
	_, err := Load(root)
	want := `schema/Requirement.yaml:3: field "verified_by": reverse_name "verifies" repeats the field verifies declared on Protocol (schema/Protocol.yaml:3); declare a link once, on its source side`
	if err == nil || err.Error() != want {
		t.Errorf("err = %v\nwant %s", err, want)
	}
}

func TestReadCollectsEveryProblem(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/enums/Bad.yaml", "values: [a]\n")
	write(t, root, "schema/A.yaml", `type: A
id_prefix: A
fields:
  - name: x
    type: strnig
  - name: ok
    type: string
  - name: y
    type: link
`)
	write(t, root, "schema/B.yaml", "type: [\n")
	write(t, root, "schema/C.yaml", "type: C\nid_prefix: C\n")

	s, problems, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range problems {
		got = append(got, p.Error())
	}
	want := []string{
		"schema/enums/Bad.yaml:1: missing enum name (enum: <Name>)",
		"schema/B.yaml:1: did not find expected node content",
		`schema/A.yaml:5: field "x": unknown type "strnig" (expected string, text, number, date, boolean, link, list, calculated, query)`,
		`schema/A.yaml:8: field "y": link cardinality must be one or many, got ""`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// What could be read is kept: A without its two broken fields, and C.
	if a := s.Types["A"]; a == nil || len(a.Fields) != 1 || a.Fields[0].Name != "ok" {
		t.Errorf("A = %+v", s.Types["A"])
	}
	if s.Types["C"] == nil {
		t.Error("C missing")
	}
	// Load fails with the first problem.
	if _, err := Load(root); err == nil || err.Error() != want[0] {
		t.Errorf("Load err = %v", err)
	}
}

func TestKeyProblems(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/A.yaml", `type: A
id_prefix: A
inherits: B
fields:
  - name: x
    type: string
    default: hi
    formula: "1 + 1"
  - name: y
    type: link
    target: [A]
    cardinality: one
    colour: red
`)
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range s.KeyProblems {
		got = append(got, p.Error())
	}
	want := []string{
		`schema/A.yaml:3: type A: unknown key "inherits" (expected type, extends, abstract, id_prefix, ids, pages, source, signer, fields)`,
		`schema/A.yaml:7: field "x": unknown key "default": fields have no defaults; a field that must have a value says required: true`,
		`schema/A.yaml:8: field "x": formula applies only to a calculated field`,
		`schema/A.yaml:13: field "y": unknown key "colour" (expected name, type, required, title, friendly_name, help, body, target, cardinality, reverse_name, reverse_friendly_name, formula, fields, of, column)`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A type read from a CSV file (DES-0053).
func TestSource(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/Complaint.yaml", `type: Complaint
id_prefix: CPL
source:
  csv: data/complaints.csv
  id: Complaint No
  delimiter: ";"
  separator: "|"
fields:
  - name: received
    type: date
    column: Date Received
  - name: product
    type: string
`)
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	src := s.Types["Complaint"].Source
	want := Source{CSV: "data/complaints.csv", ID: "Complaint No", Delimiter: ';', Separator: "|", Line: 4}
	if *src != want {
		t.Errorf("source: %+v", src)
	}
	if f := s.Types["Complaint"].Field("received"); f.ColumnName() != "Date Received" {
		t.Errorf("column: %q", f.ColumnName())
	}
	if f := s.Types["Complaint"].Field("product"); f.ColumnName() != "product" {
		t.Errorf("column: %q", f.ColumnName())
	}
	if len(s.SourceTypes()) != 1 || len(s.KeyProblems) != 0 {
		t.Errorf("source types %v, key problems %v", s.SourceTypes(), s.KeyProblems)
	}
	write(t, root, "schema/Table.yaml", "type: Table\nid_prefix: TAB\nsource: {csv: t.csv, id: id}\nfields: []\n")
	s, _ = Load(root)
	if src := s.Types["Table"].Source; src.Delimiter != ',' || src.Separator != ";" {
		t.Errorf("defaults: %+v", src)
	}
}

func TestSourceErrors(t *testing.T) {
	head := "type: T\nid_prefix: T\n"
	cases := []struct{ name, schema, want string }{
		{"not a mapping", head + "source: t.csv\n", `schema/T.yaml:3: type T: source must be a mapping with csv: and id:`},
		{"no csv", head + "source: {id: id}\n", `schema/T.yaml:3: type T: source: csv: names the file, a path from the repository root`},
		{"outside", head + "source: {csv: ../t.csv, id: id}\n", `schema/T.yaml:3: type T: source: csv: "../t.csv" must be a path from the repository root, written plainly (../t.csv)`},
		{"not plain", head + "source: {csv: ./t.csv, id: id}\n", `schema/T.yaml:3: type T: source: csv: "./t.csv" must be a path from the repository root, written plainly (t.csv)`},
		{"no id", head + "source: {csv: t.csv}\n", `schema/T.yaml:3: type T: source: id: names the column holding each row's ID`},
		{"delimiter", head + "source: {csv: t.csv, id: id, delimiter: '\"'}\n", `schema/T.yaml:3: type T: source: delimiter: "\"" must be one character, not a quote or a line break`},
		{"separator", head + "source: {csv: t.csv, id: id, separator: ','}\n", `schema/T.yaml:3: type T: source: separator: "," must not be blank, hold a line break or the delimiter`},
		{"body", head + "source: {csv: t.csv, id: id}\nfields:\n  - {name: notes, type: text, body: true}\n", `schema/T.yaml:5: field "notes": a row read from a CSV file has no Markdown body; leave out body: true`},
		{"rows", head + "source: {csv: t.csv, id: id}\nfields:\n  - {name: steps, type: list, fields: [{name: n, type: number}]}\n", `schema/T.yaml:5: field "steps": a list of rows has no form in a CSV cell; a type with a source can list only values (of: a built-in type or an enum)`},
		{"calculated column", head + "source: {csv: t.csv, id: id}\nfields:\n  - {name: c, type: calculated, formula: \"1\", column: C}\n", `schema/T.yaml:5: field "c": a calculated field is never read from the file, so it has no column`},
		{"column twice", head + "source: {csv: t.csv, id: id}\nfields:\n  - {name: a, type: string}\n  - {name: b, type: string, column: a}\n", `schema/T.yaml:6: field "b": column "a" is already read by field "a"`},
		{"ID column", head + "source: {csv: t.csv, id: id}\nfields:\n  - {name: id, type: string}\n", `schema/T.yaml:5: field "id": column "id" is the ID column (source id:)`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, "schema/T.yaml", c.schema)
			_, problems, err := Read(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(problems) != 1 || problems[0].Error() != c.want {
				t.Errorf("got %v, want %s", problems, c.want)
			}
		})
	}
}

func TestSourceKeyProblems(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/T.yaml", "type: T\nid_prefix: T\nsource: {csv: t.csv, id: id, sheet: 1}\nfields:\n  - {name: a, type: string}\n")
	write(t, root, "schema/U.yaml", "type: U\nid_prefix: U\nfields:\n  - {name: a, type: string, column: A}\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range s.KeyProblems {
		got = append(got, p.Error())
	}
	want := []string{
		`schema/T.yaml:3: type T: source: unknown key "sheet" (expected csv, id, delimiter, separator)`,
		`schema/U.yaml:4: field "a": column applies only to a field of a type with a source`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// pages: false on any type, Markdown or CSV-backed (DES-0054).
func TestPages(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/A.yaml", "type: A\nid_prefix: A\npages: false\nfields: []\n")
	write(t, root, "schema/B.yaml", "type: B\nid_prefix: B\nfields: []\n")
	write(t, root, "schema/C.yaml", "type: C\nid_prefix: C\npages: false\nsource: {csv: c.csv, id: id}\nfields: []\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if s.Types["A"].Pages || !s.Types["B"].Pages || s.Types["C"].Pages {
		t.Errorf("pages: A %v, B %v, C %v", s.Types["A"].Pages, s.Types["B"].Pages, s.Types["C"].Pages)
	}
	write(t, root, "schema/A.yaml", "type: A\nid_prefix: A\npages: no\nfields: []\n")
	if _, problems, _ := Read(root); len(problems) != 1 || problems[0].Error() != "schema/A.yaml:3: type A: pages: must be true or false" {
		t.Errorf("problems: %v", problems)
	}
	write(t, root, "schema/A.yaml", "type: A\nid_prefix: A\nsource: {csv: a.csv, id: id, pages: false}\nfields: []\n")
	s, _ = Load(root)
	if len(s.KeyProblems) != 1 || !strings.Contains(s.KeyProblems[0].Msg, `unknown key "pages"`) {
		t.Errorf("pages under source: %v", s.KeyProblems)
	}
}

// A field's name and a link's reverse_name are lower-case snake_case, as a
// template reads them (DES-0030).
func TestNameForm(t *testing.T) {
	for _, c := range []struct{ field, want string }{
		{"{name: verifiedBy, type: string}", `field "verifiedBy": a field's name is lower-case snake_case`},
		{"{name: verified__by, type: string}", `field "verified__by": a field's name is lower-case snake_case`},
		{"{name: _x, type: string}", `field "_x": a field's name is lower-case snake_case`},
		{"{name: 2nd, type: string}", `field "2nd": a field's name is lower-case snake_case`},
		{"{name: Title, type: string}", `field "Title": a field's name is lower-case snake_case`},
		{"{name: x, type: link, target: [T], cardinality: one, reverse_name: X}", `field "x": reverse_name "X" is not lower-case snake_case`},
		{"{name: level_2, type: number}", ""},
		{"{name: resolved, type: boolean}", ""},
	} {
		root := t.TempDir()
		write(t, root, "schema/T.yaml", "type: T\nid_prefix: T\nfields:\n  - "+c.field+"\n")
		_, problems, err := Read(root)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case c.want == "" && len(problems) > 0:
			t.Errorf("%s: %v", c.field, problems)
		case c.want != "" && (len(problems) != 1 || !strings.Contains(problems[0].Msg, c.want)):
			t.Errorf("%s: got %v, want %s", c.field, problems, c.want)
		}
	}
}

// title: true marks the one string field that is an entity's title;
// friendly_name labels a field on the built-in pages (DES-0010).
func TestTitleAndFriendlyName(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/T.yaml", "type: T\nid_prefix: T\nfields:\n  - {name: label, type: string, title: true}\n  - {name: due_date, type: date, friendly_name: Due date}\n  - {name: note, type: text}\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	tt := s.Types["T"]
	if tt.TitleField == nil || tt.TitleField.Name != "label" {
		t.Errorf("title field: %+v", tt.TitleField)
	}
	if got := tt.Field("due_date").Label(); got != "Due date" {
		t.Errorf("friendly name: %q", got)
	}
	if got := tt.Field("note").Label(); got != "note" {
		t.Errorf("label without friendly_name: %q", got)
	}
	for _, c := range []struct{ fields, want string }{
		{"  - {name: a, type: string, title: true}\n  - {name: b, type: string, title: true}\n", `field "b": only one field may set title: true ("a" already does)`},
		{"  - {name: a, type: text, title: true}\n", `field "a": title: true is only allowed on a top-level string field`},
		{"  - {name: rows, type: list, fields: [{name: a, type: string, title: true}]}\n", `title: true is only allowed on a top-level string field`},
	} {
		write(t, root, "schema/T.yaml", "type: T\nid_prefix: T\nfields:\n"+c.fields)
		_, problems, err := Read(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(problems) != 1 || !strings.Contains(problems[0].Msg, c.want) {
			t.Errorf("got %v, want %s", problems, c.want)
		}
	}
}

func TestReverseFriendlyName(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schema/R.yaml", "type: R\nid_prefix: R\nfields: []\n")
	write(t, root, "schema/V.yaml", "type: V\nid_prefix: V\nfields:\n"+
		"  - {name: verifies, type: link, target: [R], cardinality: many, reverse_name: verified_by, reverse_friendly_name: Verified by}\n"+
		"  - {name: also, type: link, target: [R], cardinality: one, reverse_name: verified_by}\n"+
		"  - {name: cites, type: link, target: [R], cardinality: one, reverse_name: cited_by}\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range s.Types["R"].Facets {
		got[f.Name] = f.Label()
	}
	// A label given by one of the links sharing a reverse_name labels the
	// facet; without one, the facet shows its name as written.
	if got["verified_by"] != "Verified by" || got["cited_by"] != "cited_by" {
		t.Errorf("facet labels %v", got)
	}
	for _, c := range []struct{ fields, want string }{
		{"  - {name: a, type: link, target: [R], cardinality: one, reverse_friendly_name: A}\n", `field "a": reverse_friendly_name labels the reverse_name, and there is none`},
		{"  - {name: a, type: link, target: [R], cardinality: one, reverse_name: by, reverse_friendly_name: A}\n  - {name: b, type: link, target: [R], cardinality: one, reverse_name: by, reverse_friendly_name: B}\n",
			`field "b": reverse_friendly_name "B" differs from "A", given by the field a of V for the same reverse_name by`},
	} {
		write(t, root, "schema/V.yaml", "type: V\nid_prefix: V\nfields:\n"+c.fields)
		_, problems, err := Read(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(problems) != 1 || !strings.Contains(problems[0].Msg, c.want) {
			t.Errorf("got %v, want %s", problems, c.want)
		}
	}

	write(t, root, "schema/V.yaml", "type: V\nid_prefix: V\nfields:\n  - {name: a, type: string, reverse_friendly_name: A}\n")
	s2, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.KeyProblems) != 1 || !strings.Contains(s2.KeyProblems[0].Msg, `field "a": reverse_friendly_name applies only to a link or query field`) {
		t.Errorf("key problems %v", s2.KeyProblems)
	}
}
