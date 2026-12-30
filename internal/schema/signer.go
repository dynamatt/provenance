package schema

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/dynamatt/provenance/internal/yamlnode"
)

// Signer is the signer: mark of the type whose entities sign (DES-0039):
// which of the project's own fields hold a signer's keys and roles, and
// which roles and meanings approve signers and the configuration.
type Signer struct {
	Type         *Type
	ApprovalKeys KeyList
	CommitKeys   KeyList
	// Roles names a field listing the roles a signer holds.
	Roles string
	// Meanings names the enum of what a signature can mean.
	Meanings string
	// ApprovedBy approves signers, and ConfigurationApprovedBy the
	// configuration (DES-0062).
	ApprovedBy, ConfigurationApprovedBy RoleMeaning
	// Signs says which entities each role may sign with which meaning; nil
	// when the schema has no signs:, so that any role signs any entity.
	Signs []Signs
	// SignsLine is the line of signs:.
	SignsLine int
	Line      int
}

// KeyList names a list field of keys, and its sub-fields: the public key,
// and the date it is revoked from.
type KeyList struct{ Field, Key, Revoked string }

// Signs is a row of signs:, a role and a meaning, and the query selecting
// what may be signed so (query.Signs reads its from: and where:).
type Signs struct {
	RoleMeaning
	Query *yaml.Node
}

// RoleMeaning is a role, and the meaning signed with.
type RoleMeaning struct{ Role, Meaning string }

// SignaturesName is the list every entity derives from the ledger, one row
// per counting signature of its content (DES-0040), newest first.
const SignaturesName = "signatures"

// CommitInHistory is the signatures field read from git's history.
const CommitInHistory = "commit_in_history"

func signatures(signers []string) *Field {
	return &Field{Name: SignaturesName, Kind: List, Fields: []*Field{
		{Name: "signer", Kind: Link, Cardinality: "one", Target: signers, Targets: signers},
		{Name: "date", Kind: Date},
		{Name: "time", Kind: String},
		{Name: "meaning", Kind: String},
		{Name: "role", Kind: String},
		{Name: "commit", Kind: String},
		{Name: CommitInHistory, Kind: Boolean},
	}}
}

// CommitsName and RemovedName are what a rule's from: may name besides the
// project's types: the repository's commits (DES-0061), and the entities
// that were signed and are gone (DES-0040). A type's name is written in
// CamelCase, so neither hides one.
const (
	CommitsName = "commits"
	RemovedName = "removed"
)

// Derived returns what from: name selects that is no type of the project,
// as a type whose fields are what a rule can read of it; nil for any other
// name.
func (s *Schema) Derived(name string) *Type {
	if s.Types[name] != nil {
		return nil
	}
	switch name {
	case CommitsName:
		signers := s.SignerTypes()
		return &Type{Name: name, Derived: true, Fields: []*Field{
			{Name: "commit", Kind: String},
			{Name: "date", Kind: Date},
			{Name: "author", Kind: String},
			{Name: "author_email", Kind: String},
			{Name: "committer", Kind: String},
			{Name: "committer_email", Kind: String},
			{Name: "subject", Kind: String},
			{Name: "message", Kind: String},
			{Name: "parents", Kind: Number},
			{Name: "signer", Kind: Link, Cardinality: "one", Target: signers, Targets: signers},
		}}
	case RemovedName:
		return &Type{Name: name, Derived: true, Fields: []*Field{
			{Name: "identity", Kind: String},
			{Name: "id", Kind: String},
			{Name: "type", Kind: String},
			s.Builtin(SignaturesName),
		}}
	}
	return nil
}

// Builtin is Builtin with what depends on the schema: the types a
// signature's signer may be.
func (s *Schema) Builtin(name string) *Field {
	if name == SignaturesName {
		return signatures(s.SignerTypes())
	}
	return Builtin(name)
}

// SignerTypes are the names of the types whose entities sign, the marked
// type and its subtypes; none in a schema that marks none.
func (s *Schema) SignerTypes() []string {
	if s.Signer == nil {
		return nil
	}
	return s.Expand([]string{s.Signer.Type.Name})
}

// signer reads a type's signer: mark, once its fields are resolved.
func (l *loader) signer(t *Type, n *yaml.Node) {
	s := l.Schema
	fail := func(n *yaml.Node, format string, args ...any) {
		l.keep(&Error{Path: t.File, Line: n.Line, Msg: fmt.Sprintf("type %s: signer: ", t.Name) + fmt.Sprintf(format, args...)})
	}
	if s.Signer != nil {
		fail(n, "%s (%s:%d) is already the signer type; a project has one", s.Signer.Type.Name, s.Signer.Type.File, s.Signer.Line)
		return
	}
	keys := []string{"approval_keys", "commit_keys", "roles", "meanings", "approved_by", "configuration_approved_by", "signs"}
	if n.Kind != yaml.MappingNode {
		fail(n, "a mapping with %s", strings.Join(keys[:6], ", "))
		return
	}
	s.checkKeys(t.File, n, fmt.Sprintf("type %s: signer", t.Name), keys)
	ok := true
	bad := func(n *yaml.Node, format string, args ...any) { ok = false; fail(n, format, args...) }
	// words reads a mapping of words, every one of them needed.
	words := func(key string, names ...string) (m *yaml.Node, out []string) {
		out = make([]string, len(names))
		m = yamlnode.Lookup(n, key)
		if m == nil || m.Kind != yaml.MappingNode {
			at := n
			if m != nil {
				at = m
			}
			bad(at, "%s is needed, a mapping with %s", key, strings.Join(names, " and "))
			return nil, out
		}
		s.checkKeys(t.File, m, fmt.Sprintf("type %s: signer: %s", t.Name, key), names)
		for i, name := range names {
			v := yamlnode.Lookup(m, name)
			if v == nil || v.Kind != yaml.ScalarNode || v.Value == "" || v.Tag == "!!null" {
				bad(m, "%s names no %s", key, name)
				return nil, out
			}
			out[i] = v.Value
		}
		return m, out
	}
	list := func(key string) KeyList {
		m, w := words(key, "field", "key", "revoked")
		k := KeyList{w[0], w[1], w[2]}
		if m == nil {
			return k
		}
		f := t.Field(k.Field)
		if f == nil || f.Kind != List || f.Elem != nil {
			bad(m, "%s: %s has no list of rows named %q", key, t.Name, k.Field)
			return k
		}
		sub := func(name string, kinds ...Kind) {
			for _, sf := range f.Fields {
				if sf.Name == name && slices.Contains(kinds, sf.Kind) {
					return
				}
			}
			bad(m, "%s: a row of %s has no %s field %q", key, k.Field, kinds[0], name)
		}
		sub(k.Key, String, Text)
		sub(k.Revoked, Date)
		return k
	}
	sg := &Signer{Type: t, Line: n.Line, ApprovalKeys: list("approval_keys"), CommitKeys: list("commit_keys")}
	if ok && sg.ApprovalKeys.Field == sg.CommitKeys.Field {
		bad(n, "approval_keys and commit_keys are the same field; a key has one use")
	}
	word := func(key, what string) *yaml.Node {
		v := yamlnode.Lookup(n, key)
		if v != nil && v.Kind == yaml.ScalarNode && v.Value != "" && v.Tag != "!!null" {
			return v
		}
		at := n
		if v != nil {
			at = v
		}
		bad(at, "%s is needed, naming %s", key, what)
		return nil
	}
	var roles, meanings []string // the values of each enum
	if r := word("roles", "the field that lists a signer's roles"); r != nil {
		sg.Roles = r.Value
		f := t.Field(sg.Roles)
		if f == nil || f.Kind != List || f.Elem == nil || (f.Elem.Kind != String && f.Elem.Kind != Enum) {
			bad(r, "%s has no list of roles named %q (type: list, of: string or an enum)", t.Name, sg.Roles)
		} else if e := s.Enums[f.Elem.EnumName]; e != nil {
			roles = e.Values
		}
	}
	if m := word("meanings", "the enum of what a signature can mean"); m != nil {
		sg.Meanings = m.Value
		if e := s.Enums[sg.Meanings]; e == nil {
			bad(m, "meanings: no enum is named %q", sg.Meanings)
		} else {
			meanings = e.Values
		}
	}
	// known checks a role and a meaning against their enums.
	known := func(m *yaml.Node, key string, w []string) RoleMeaning {
		if m != nil && roles != nil && !slices.Contains(roles, w[0]) {
			bad(m, "%s: %q is not a role (values: %s)", key, w[0], strings.Join(roles, ", "))
		}
		if m != nil && meanings != nil && !slices.Contains(meanings, w[1]) {
			bad(m, "%s: %q is not a value of %s (values: %s)", key, w[1], sg.Meanings, strings.Join(meanings, ", "))
		}
		return RoleMeaning{w[0], w[1]}
	}
	by := func(key string) RoleMeaning {
		m, w := words(key, "role", "meaning")
		return known(m, key, w)
	}
	sg.ApprovedBy, sg.ConfigurationApprovedBy = by("approved_by"), by("configuration_approved_by")
	if m := yamlnode.Lookup(n, "signs"); m != nil {
		sg.SignsLine = m.Line
		if m.Kind != yaml.SequenceNode || len(m.Content) == 0 {
			bad(m, "signs is a list, each row with role, meaning, from and an optional where")
		} else {
			for _, row := range m.Content {
				role, meaning := yamlnode.Lookup(row, "role"), yamlnode.Lookup(row, "meaning")
				if role == nil || meaning == nil || role.Kind != yaml.ScalarNode || meaning.Kind != yaml.ScalarNode {
					bad(row, "signs: a row names a role and a meaning, and what may be signed so with from and an optional where")
					continue
				}
				s.checkKeys(t.File, row, fmt.Sprintf("type %s: signer: signs", t.Name), []string{"role", "meaning", "from", "where"})
				sg.Signs = append(sg.Signs, Signs{known(row, "signs", []string{role.Value, meaning.Value}), row})
			}
		}
	}
	if ok {
		s.Signer = sg
	}
}
