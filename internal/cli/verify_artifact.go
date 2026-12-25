package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/artifact"
	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/version"
)

// runVerifyArtifact checks a binary against its release's signed manifest
// (DES-0025): this binary, or --path; the manifest downloaded for the
// release, or --manifest for a machine with no network; its signature
// against the release keys built in, or the one --key gives.
func runVerifyArtifact(c *cobra.Command, _ []string) error {
	name := commandName(c)
	str := func(f string) string { v, _ := c.Flags().GetString(f); return v }
	path, release, manifestPath, sigPath, keyArg := str("path"), str("release"), str("manifest"), str("signature"), str("key")
	asJSON, _ := c.Flags().GetBool("json")
	if sigPath != "" && manifestPath == "" {
		return exitcode.Usage(fmt.Errorf("%s: --signature goes with --manifest", name))
	}

	report := &artifactReport{File: path}
	fail := func(err error) error {
		if asJSON {
			report.Error = err.Error()
			writeJSON(c, report)
		}
		return exitcode.Failed(fmt.Errorf("%s: %w", name, err))
	}

	file := path
	if file == "" {
		report.File = "this binary"
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("%s: finding this binary: %w", name, err)
		}
		file = exe
	}
	sum, err := artifact.HashFile(file)
	if err != nil {
		return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
	}
	report.SHA256 = sum

	var manifest, sig []byte
	if manifestPath != "" {
		if sigPath == "" {
			sigPath = manifestPath + ".minisig"
		}
		if manifest, err = os.ReadFile(manifestPath); err != nil {
			return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
		}
		if sig, err = os.ReadFile(sigPath); errors.Is(err, os.ErrNotExist) {
			return fail(fmt.Errorf("no signature %s beside the manifest: a manifest is checked with its signature (--signature names it)", sigPath))
		} else if err != nil {
			return exitcode.Usage(fmt.Errorf("%s: %w", name, err))
		}
	} else {
		if release == "" {
			release = version.Version
		}
		if !releaseVersion.MatchString(release) {
			return fail(fmt.Errorf("%s is not a release version: this is a development build, which no release lists; name a release with --release, or give its manifest with --manifest", release))
		}
		var nf *artifact.NotFoundError
		manifest, err = artifact.Download(c.Context(), release, artifact.ManifestName)
		if errors.As(err, &nf) {
			return fail(fmt.Errorf("no release %s: %w", release, err))
		}
		if err != nil {
			return fmt.Errorf("%s: %w; with no network, give the manifest with --manifest", name, err)
		}
		sig, err = artifact.Download(c.Context(), release, artifact.SignatureName)
		if errors.As(err, &nf) {
			return fail(fmt.Errorf("%s's manifest is not signed: it was released before manifests were (DES-0025); check it with sha256sum -c SHA256SUMS", release))
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}

	var keys []artifact.PublicKey
	builtIn := keyArg == ""
	if builtIn {
		if keys, err = artifact.BuiltIn(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	} else {
		text := keyArg
		if b, err := os.ReadFile(keyArg); err == nil {
			text = string(b)
		}
		k, err := artifact.ParsePublicKey(text)
		if err != nil {
			return exitcode.Usage(fmt.Errorf("%s: --key %s: %w", name, keyArg, err))
		}
		keys = []artifact.PublicKey{k}
	}

	r, err := artifact.Check(sum, manifest, sig, keys, builtIn, release)
	if artifact.IsFailure(err) {
		return fail(err)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	report.Release, report.Key, report.BuiltInKey = r.Release, artifact.KeyID(r.Key.ID), r.BuiltIn
	if r.Entry == nil {
		return fail(fmt.Errorf("%s (sha256 %s) is not in %s's manifest", report.File, sum, r.Release))
	}
	report.Asset, report.Match = r.Entry.Name, true
	if asJSON {
		writeJSON(c, report)
		return nil
	}
	how := "given with --key"
	if r.BuiltIn {
		how = "built in"
	}
	out := c.OutOrStdout()
	fmt.Fprintf(out, "%s is %s of %s\n", report.File, r.Entry.Name, r.Release)
	fmt.Fprintf(out, "sha256:    %s\n", sum)
	fmt.Fprintf(out, "signed by: key %s (%s)\n", report.Key, how)
	return nil
}

// releaseVersion is a release's version, as the release workflow
// requires it: a local build's git describe, such as
// v0.10.0-alpha-2-gd44d270-dirty, is none.
var releaseVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$`)

// artifactReport is verify artifact's --json output.
type artifactReport struct {
	File       string `json:"file"`
	SHA256     string `json:"sha256"`
	Match      bool   `json:"match"`
	Release    string `json:"release,omitempty"`
	Asset      string `json:"asset,omitempty"`
	Key        string `json:"key,omitempty"`
	BuiltInKey bool   `json:"built_in_key,omitempty"`
	Error      string `json:"error,omitempty"`
}

func writeJSON(c *cobra.Command, v any) {
	enc := json.NewEncoder(c.OutOrStdout())
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
