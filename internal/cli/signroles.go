package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/query"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/schema"
	"github.com/dynamatt/provenance/internal/yamlnode"
)

// runSignRoles lists the roles and meanings of the project (DES-0041).
func runSignRoles(c *cobra.Command, _ []string) error {
	if err := signRoles(c.OutOrStdout()); err != nil {
		return fmt.Errorf("%s: %w", commandName(c), err)
	}
	return nil
}

func signRoles(out io.Writer) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return err
	}
	res, err := load.Load(rp)
	if err != nil {
		return err
	}
	if res.SchemaBroken {
		return res.Err()
	}
	sg := res.Schema.Signer
	if sg == nil {
		return fmt.Errorf("no type in %s/ is marked signer:, so nobody can sign", schema.Dir)
	}
	rows, err := query.ParseSigns(res.Schema)
	if err != nil {
		return fmt.Errorf("%s: %w", sg.Type.File, err)
	}
	holders, roles := roleHolders(res)
	meanings := res.Schema.Enums[sg.Meanings].Values
	for i, role := range roles {
		if i > 0 {
			fmt.Fprintln(out)
		}
		by := "nobody approved yet"
		if h := holders[role]; len(h) > 0 {
			by = strings.Join(h, ", ")
		}
		fmt.Fprintf(out, "%s\n  held by: %s\n", role, by)
		signs := false
		line := func(meaning, what string) {
			signs = true
			fmt.Fprintf(out, "  %s: %s\n", meaning, what)
		}
		if sg.Signs == nil {
			line(strings.Join(meanings, ", "), "any entity")
		}
		for _, row := range rows {
			if row.Role != role {
				continue
			}
			what := fromText(res.Schema, row)
			if row.Where != nil {
				what += fmt.Sprintf(", when the where: at %s:%d holds", sg.Type.File, row.Line)
			}
			line(row.Meaning, what)
		}
		if by := sg.ConfigurationApprovedBy; by.Role == role {
			line(by.Meaning, "the configuration (sign --configuration)")
		}
		if !signs {
			fmt.Fprintln(out, "  signs nothing")
		}
	}
	return nil
}

// fromText is what row selects from, as its schema file has it.
func fromText(s *schema.Schema, row query.Signs) string {
	for _, r := range s.Signer.Signs {
		if r.Query.Line != row.Line {
			continue
		}
		from := yamlnode.Lookup(r.Query, "from")
		if from.Value == "any" {
			return "any entity"
		}
		if len(from.Content) == 0 {
			return from.Value
		}
		var names []string
		for _, n := range from.Content {
			names = append(names, n.Value)
		}
		return strings.Join(names, ", ")
	}
	return ""
}

// roleHolders are the project's roles, in their enum's order, then any
// others used, and the signers approved for each, but for those whose
// approval keys are all revoked.
func roleHolders(res *load.Result) (holders map[string][]string, roles []string) {
	sg := res.Schema.Signer
	if e := res.Schema.Enums[sg.Type.Field(sg.Roles).Elem.EnumName]; e != nil {
		roles = slices.Clone(e.Values)
	}
	add := func(role string) {
		if !slices.Contains(roles, role) {
			roles = append(roles, role)
		}
	}
	add(sg.ApprovedBy.Role)
	add(sg.ConfigurationApprovedBy.Role)
	for _, r := range sg.Signs {
		add(r.Role)
	}
	holders = map[string][]string{}
	today := time.Now().UTC().Format(time.DateOnly)
	for _, e := range res.Entities {
		held := res.Ledger.SignerNow(e.Identity())
		if held == nil {
			continue
		}
		// One with commit keys only, such as a git host, holds its roles too.
		able := len(held.ApprovalKeys) == 0
		for _, k := range held.ApprovalKeys {
			able = able || k.Revoked == "" || k.Revoked > today
		}
		if !able {
			continue
		}
		name := e.ID
		if t := e.Title(); t != "" {
			name = fmt.Sprintf("%s (%s)", t, e.ID)
		}
		for _, role := range held.Roles {
			add(role)
			holders[role] = append(holders[role], name)
		}
	}
	return holders, roles
}
