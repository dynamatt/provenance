package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/dynamatt/provenance/internal/configuration"
	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/history"
	"github.com/dynamatt/provenance/internal/ledger"
	"github.com/dynamatt/provenance/internal/load"
	"github.com/dynamatt/provenance/internal/model"
	"github.com/dynamatt/provenance/internal/repo"
	"github.com/dynamatt/provenance/internal/signing"
	"github.com/dynamatt/provenance/internal/timestamp"
)

// runSign signs what its arguments and flags name (DES-0041): everything
// that can refuse it is checked, and the list shown, before the passphrase
// is asked for.
func runSign(c *cobra.Command, args []string) error {
	name := commandName(c)
	req, err := signRequest(c, args)
	if err != nil {
		return err
	}
	if err := sign(c, req); err != nil {
		var refusal *signing.Refusal
		if errors.As(err, &refusal) {
			return exitcode.Failed(fmt.Errorf("%s: %w", name, err))
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func signRequest(c *cobra.Command, args []string) (signing.Request, error) {
	r := signing.Request{Entities: args}
	f := c.Flags()
	r.Meaning, _ = f.GetString("meaning")
	r.Role, _ = f.GetString("role")
	r.ChangedSince, _ = f.GetString("changed-since")
	r.Removed, _ = f.GetStringArray("removed")
	r.Configuration, _ = f.GetBool("configuration")
	r.Withdraw, _ = f.GetString("withdraw")
	set := r.ChangedSince != "" || len(r.Removed) > 0
	switch {
	case r.Configuration && (set || len(args) > 0 || r.Withdraw != ""):
		return r, usagef(c, "--configuration is signed by itself")
	case r.Withdraw != "" && set:
		return r, usagef(c, "--withdraw takes the entities to withdraw it for, or none for all it covers")
	case !set && len(args) == 0 && !r.Configuration && r.Withdraw == "":
		return r, usagef(c, "nothing named to sign: give IDs, --changed-since, --removed, --configuration or --withdraw")
	case !r.Configuration && r.Withdraw == "" && (r.Meaning == "" || r.Role == ""):
		return r, usagef(c, "--meaning and --role are required: what the signature means, and the role it is made in (provenance sign roles lists them)")
	}
	return r, nil
}

func sign(c *cobra.Command, req signing.Request) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return err
	}
	h, err := history.Open(rp.Root)
	if err != nil {
		return err
	}
	defer h.Close()
	if req.ChangedSince != "" {
		if req.ChangedSince, err = h.Resolve(req.ChangedSince); err != nil {
			return exitcode.Usage(err)
		}
	}
	p, err := signing.Open(rp, h)
	if err != nil {
		return err
	}
	path, _ := c.Flags().GetString("key")
	keyFile, public, err := findKey(rp, p, path)
	if err != nil {
		return err
	}
	ts := rp.Component.Timestamp
	if ts.URL == "" || ts.Roots == "" {
		return fmt.Errorf("%s names no timestamp authority: give timestamp: with its url: and roots:, its root certificates in PEM", repo.ComponentFile)
	}
	roots, err := timestamp.Roots(ts.Roots)
	if err != nil {
		return fmt.Errorf("%s: timestamp: roots: %w", repo.ComponentFile, err)
	}
	e, err := p.Prepare(req, public)
	if err != nil {
		return err
	}
	out := c.OutOrStdout()
	if err := p.Review(out, e); err != nil {
		return err
	}
	if len(p.Skipped) > 0 {
		fmt.Fprintf(out, "\nleft out:\n  %s\n", strings.Join(p.Skipped, "\n  "))
	}

	fmt.Fprintln(out)
	pass, err := newPrompt(c).passphrase("Passphrase, to sign: ")
	if err != nil {
		return err
	}
	key, err := ledger.OpenKey(keyFile, pass)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	file, data, left, err := p.Seal(e, key, func(imprint []byte) ([]byte, error) {
		token, err := timestamp.Request(client, ts.URL, imprint, roots)
		if err != nil {
			return nil, fmt.Errorf("timestamp from %s: %w", ts.URL, err)
		}
		return token, nil
	}, req.ChangedSince != "")
	if err != nil {
		return err
	}
	full := filepath.Join(rp.Root, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return err
	}
	if len(left) > 0 {
		fmt.Fprintf(out, "left unsigned, because this signature changes what it shows: %s; sign that once this is committed\n", strings.Join(left, ", "))
	}
	fmt.Fprintf(out, "signed: %s\ncommit it for the signature to count for everyone\n", file)
	return nil
}

// keyDir is the folder of the user's own key files.
func keyDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "provenance", "keys"), nil
}

// outside fails for a path inside a git repository, where a key would be
// committed sooner or later.
func outside(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		abs = filepath.Join(real, filepath.Base(abs))
	}
	if history.InRepository(filepath.Dir(abs)) {
		return fmt.Errorf("%s is inside a git repository: keep the key outside any", path)
	}
	return nil
}

// findKey is the key file to sign with, and its public key: path's, or the
// one of the user's keys a signer of the project has.
func findKey(rp *repo.Repo, p *signing.Project, path string) (file []byte, public string, err error) {
	read := func(path string) ([]byte, string, error) {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, "", err
		}
		pub, err := ledger.KeyFilePublic(b)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", path, err)
		}
		return b, pub, nil
	}
	if path != "" {
		if err := outside(path); err != nil {
			return nil, "", err
		}
		return read(path)
	}
	dir, err := keyDir()
	if err != nil {
		return nil, "", err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, "", err
	}
	var found, other []string
	for _, f := range files {
		b, pub, err := read(f)
		if err != nil {
			return nil, "", err
		}
		if p.Owner(pub) == nil {
			other = append(other, pub)
			continue
		}
		found = append(found, f)
		file, public = b, pub
	}
	switch {
	case len(found) == 1:
		return file, public, nil
	case len(found) > 1:
		return nil, "", fmt.Errorf("%d of your keys are on signers of this project; name one with --key: %s", len(found), strings.Join(found, ", "))
	case len(other) > 0:
		return nil, "", fmt.Errorf("no committed signer of %s has a key of yours (%s): add the key to your signer entity and commit it", rp.Component.Code, strings.Join(other, ", "))
	}
	return nil, "", fmt.Errorf("no key in %s: make one with provenance sign keygen, or name its file with --key", dir)
}

// prompt reads passphrases: from the terminal without showing them, or a
// line each of standard input when it is no terminal.
type prompt struct {
	c     *cobra.Command
	lines *bufio.Reader
}

func newPrompt(c *cobra.Command) *prompt {
	return &prompt{c: c, lines: bufio.NewReader(c.InOrStdin())}
}

func (p *prompt) passphrase(ask string) ([]byte, error) {
	var b []byte
	var err error
	if f, ok := p.c.InOrStdin().(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		fmt.Fprint(p.c.ErrOrStderr(), ask)
		b, err = term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(p.c.ErrOrStderr())
	} else {
		b, err = p.lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			err = nil
		}
		b = bytes.TrimRight(b, "\r\n")
	}
	if err != nil {
		return nil, fmt.Errorf("reading the passphrase: %w", err)
	}
	if len(b) == 0 {
		return nil, errors.New("no passphrase given")
	}
	return b, nil
}

// runKeygen makes a key file (DES-0039).
func runKeygen(c *cobra.Command, _ []string) error {
	if err := keygen(c); err != nil {
		return fmt.Errorf("%s: %w", commandName(c), err)
	}
	return nil
}

func keygen(c *cobra.Command) error {
	path, _ := c.Flags().GetString("out")
	if path != "" {
		if err := outside(path); err != nil {
			return err
		}
	}
	p := newPrompt(c)
	pass, err := p.passphrase("Passphrase for the new key: ")
	if err != nil {
		return err
	}
	again, err := p.passphrase("The same again: ")
	if err != nil {
		return err
	}
	if !bytes.Equal(pass, again) {
		return errors.New("the two passphrases differ; no key was made")
	}
	file, public, err := ledger.NewKey(pass)
	if err != nil {
		return err
	}
	if path == "" {
		dir, err := keyDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, ledger.KeyFileName(public))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := outside(path); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(file); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(c.ErrOrStderr(), "wrote %s\nadd this public key to the approval keys of your signer entity:\n", path)
	fmt.Fprintln(c.OutOrStdout(), public)
	return nil
}

// verified is an entry as sign verify reports it.
type verified struct {
	Entry     string         `json:"entry"`
	Valid     bool           `json:"valid"`
	Counts    bool           `json:"counts"`
	Reason    string         `json:"reason,omitempty"`
	Signer    string         `json:"signer,omitempty"`
	Name      string         `json:"name,omitempty"`
	Time      string         `json:"time,omitempty"`
	Meaning   string         `json:"meaning,omitempty"`
	Role      string         `json:"role,omitempty"`
	Commit    string         `json:"commit,omitempty"`
	Withdraws string         `json:"withdraws,omitempty"`
	Items     []verifiedItem `json:"items"`
}

type verifiedItem struct {
	ID       string `json:"id,omitempty"`
	Identity string `json:"identity,omitempty"`
	// Status is counts, content changed, withdrawn, doesn't count,
	// withdraws or invalid.
	Status string `json:"status"`
}

// runSignVerify reports every entry of the ledger and what it covers now
// (DES-0041).
func runSignVerify(c *cobra.Command, args []string) error {
	name := commandName(c)
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	rp, err := repo.Open(cwd)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	res, err := load.Load(rp)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if res.SchemaBroken {
		return fmt.Errorf("%s: %w", name, res.Err())
	}
	report, bad, err := verifyLedger(res, args)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	out := c.OutOrStdout()
	if asJSON, _ := c.Flags().GetBool("json"); asJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(map[string]any{"version": 1, "entries": report}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	} else {
		for _, v := range report {
			if v.Name != "" {
				fmt.Fprintf(out, "%s  %s  %s (%s)  %s as %s\n", v.Entry[:min(12, len(v.Entry))], v.Time, v.Name, v.Signer, v.Meaning, v.Role)
			} else {
				fmt.Fprintf(out, "%s\n", v.Entry)
			}
			if v.Reason != "" {
				fmt.Fprintf(out, "  %s: %s\n", map[bool]string{true: "doesn't count", false: "INVALID"}[v.Valid], v.Reason)
			}
			for _, it := range v.Items {
				id := it.ID
				if id == "" {
					id = "the configuration"
				}
				fmt.Fprintf(out, "  %s: %s\n", id, it.Status)
			}
		}
		fmt.Fprintf(out, "%d entries, %d invalid\n", len(report), bad)
	}
	if bad > 0 {
		return exitcode.Failed(fmt.Errorf("%s: %d of %d entries invalid", name, bad, len(report)))
	}
	return nil
}

func verifyLedger(res *load.Result, ids []string) (report []verified, bad int, err error) {
	config, _, err := configuration.Of(res.Repo.Files())
	if err != nil {
		return nil, 0, err
	}
	by := map[string]*model.Entity{}
	wanted := map[string]bool{}
	for _, e := range res.Entities {
		by[e.Identity()] = e
	}
	for _, id := range ids {
		identity := ""
		for _, e := range res.Entities {
			if e.ID == id || e.Identity() == id {
				identity = e.Identity()
			}
		}
		for i, it := range res.Ledger.Entities() {
			if identity == "" && (it.ID == id || i == id) {
				identity = i
			}
		}
		if identity == "" {
			return nil, 0, fmt.Errorf("no entity %s, and no signature covers one", id)
		}
		wanted[identity] = true
	}
	report = []verified{}
	for _, r := range res.Ledger.Records {
		v := verified{Entry: r.Hash, Valid: r.Invalid == "", Counts: r.Counts(), Reason: r.Invalid + r.Discounted, Items: []verifiedItem{}}
		if r.Entry != nil {
			e := r.Entry
			v.Signer, v.Name, v.Meaning, v.Role, v.Commit, v.Withdraws = e.Signer.ID, e.Signer.Name, e.Meaning, e.Role, e.Commit, e.Withdraws
			if !r.Time.IsZero() {
				v.Time = r.Time.Format(time.RFC3339)
			}
			if len(wanted) > 0 && !slices.ContainsFunc(e.Items, func(it ledger.Item) bool { return wanted[it.Identity] }) {
				continue
			}
			for _, it := range e.Items {
				if len(wanted) > 0 && !wanted[it.Identity] {
					continue
				}
				s := verifiedItem{ID: it.ID, Identity: it.Identity}
				if m := by[it.Identity]; m != nil {
					s.ID = m.ID
				}
				if s.Status, err = itemStatus(res, r, it, by[it.Identity], config); err != nil {
					return nil, 0, err
				}
				v.Items = append(v.Items, s)
			}
		}
		if !v.Valid {
			bad++
		}
		report = append(report, v)
	}
	return report, bad, nil
}

func itemStatus(res *load.Result, r *ledger.Record, it ledger.Item, m *model.Entity, config string) (string, error) {
	key := it.Identity
	if it.Configuration != "" {
		key = "configuration"
	}
	switch {
	case r.Invalid != "":
		return "invalid", nil
	case r.Discounted != "":
		return "doesn't count", nil
	case r.Entry.Withdraws != "":
		return "withdraws", nil
	case r.Withdrawn(key) != nil:
		return "withdrawn", nil
	case it.Configuration != "":
		if it.Configuration == config {
			return "counts", nil
		}
		return "content changed", nil
	case it.Fingerprint == ledger.Removed:
		if m == nil {
			return "counts, removed", nil
		}
		return "content changed", nil
	case m == nil:
		return "removed", nil
	case slices.Contains(res.Unsettled, m.ID):
		return "doesn't count", nil
	}
	if fp, err := res.Fingerprint(m); err != nil || fp != it.Fingerprint {
		return "content changed", nil
	}
	return "counts", nil
}
