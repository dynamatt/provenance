package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/dynamatt/provenance/internal/exitcode"
	"github.com/dynamatt/provenance/internal/version"
)

// Command surface from DES-0019. Help text is written for users of
// the tool; design-doc section references stay out of it.

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the local browser editor, rule-violation viewer and reports viewer",
		Long: `Start the local web server hosting the browser editor, rule-violation viewer and
reports/coverage viewer.

The server binds to localhost only and has no authentication. It is a single-user
editing surface and must not be exposed beyond the local machine.`,
		Args:        noArgs,
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
}

func newInitCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "init [path]",
		Short: "Start a new project from a starter template",
		Long: `Write a starter project into path (default: the current directory, created if
missing): schema/, rules/, a worked example of linked records, a plan document,
.component, a README and, from a release, a CI workflow that runs validate and
fmt --all --check. Every file is the project's to change or delete. The starter
validates with no errors or warnings.

Nothing is written if any of the starter's files is already there, or if path is
inside a Provenance repository. When path isn't in a git repository, init runs
git init (branch main) but never commits.

--code, required, and --name fill .component; the name defaults to the folder's
name, as written.

Exit codes: 0 written, 2 nothing written (a file in the way, an unknown
template, a missing or invalid code) or a tool error.`,
		Args: maxArgs(1),
		RunE: runInit,
	}
	c.Flags().String("template", "", "starter `name` (default: medical-device)")
	c.Flags().String("code", "", "component `code`, required: 1 to 8 upper-case letters and digits, such as NEURO")
	c.Flags().String("name", "", "component `name` (default: the folder's name)")
	return c
}

func newValidateCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "validate",
		Short: "Run the rule engine and report every violation",
		Long: `Check the repository and print every violation, errors and warnings: files that
cannot be loaded, the built-in checks, and every rule in rules/. Used locally, at the
merge gate and at release-tag time.

Each violation is reported at its file and line:

  path:line: error|warning [rule-id] message (ENTITY-ID)

Each --output names a report: text, json for tooling, junit or sarif so a git host
can show violations natively, or the project's own report from
templates/reports/<name>.tmpl (html/template when the name ends .html, otherwise
text/template). Repeat it to write several reports from one run. --output name=file
writes the report to file; --output name writes it to standard output. With no --output the text report
goes to standard output. Nothing is written unless every report renders. The exit
code is the only guaranteed CI contract; the reports are a convenience.

Exit codes: 0 no error-severity violations, 1 violations found, 2 tool or usage error.`,
		Args: noArgs,
		PreRunE: func(c *cobra.Command, _ []string) error {
			_, err := outputs(c)
			return err
		},
		RunE: runValidate,
	}
	c.Flags().String("path", "", "repository `path` to validate (default: the repository containing the current directory)")
	c.Flags().String("commits-from", "", "have rules on commits read the history of `rev` instead of HEAD: the branch's own last commit, where CI checks out a temporary merge")
	c.Flags().StringArray("output", nil, "report to write, as `name` or name=file: text, json, junit, sarif or a report template; repeatable (default: text to standard output)")
	return c
}

func newComponentCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "component",
		Short: "Add, update or remove component repositories (git submodules)",
		Long: `Manage component repositories composed into this one as git submodules under
SUBCOMPONENTS/. Each operation produces an ordinary, reviewable commit.`,
		RunE: group,
	}
	add := &cobra.Command{
		Use:   "add <url>",
		Short: "Register a component repository as a submodule",
		Long: `Register the component repository at url as a git submodule under SUBCOMPONENTS/,
checking its declared component code against the full transitive set of component
codes already composed into this repository.`,
		Args:        exactArgs("url"),
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
	add.Flags().String("path", "", "submodule `dir` under SUBCOMPONENTS/")
	update := &cobra.Command{
		Use:         "update <path>",
		Short:       "Move a pinned component to a different commit",
		Long:        `Update which commit the component submodule at path is pinned to.`,
		Args:        exactArgs("path"),
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
	remove := &cobra.Command{
		Use:         "remove <path>",
		Short:       "Remove a component submodule",
		Long:        `Remove the component submodule reference at path.`,
		Args:        exactArgs("path"),
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
	c.AddCommand(add, update, remove)
	return c
}

func newNewCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "new <Type> [id]",
		Short: "Write a new entity's file, with the next ID",
		Long: `Write a new entity of the given type: a file in canonical form holding its ID and
type, and its title with --title, in the type's folder (named for its ID prefix) or
--dir. The ID is the next free number in the type's series, or the one given; a type
whose IDs its authors write (ids: manual) needs one.

The file is named by twelve hex digits, its identity, which stays the same whatever
its ID becomes, so history follows it through a rename. Two people adding entities on
two branches get different file names, so git merges them without a conflict; a
duplicate ID is fixed with rename. The path written is printed.

Exit codes: 0 written; 2 an unknown type, an ID taken or not of the type's form, or a
tool error.`,
		Args: rangeArgs("Type", "id"),
		RunE: runNew,
	}
	c.Flags().String("dir", "", "write the file in `folder` instead of the type's")
	c.Flags().String("title", "", "the new entity's `title`")
	return c
}

func newRenameCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "rename <id> [<new-id>]",
		Short: "Rename an entity ID and rewrite every reference to it",
		Long: `Rewrite an entity's ID and every structured reference to it — its own id:, links in
frontmatter and list rows, [[ID]], [[ID#tag]] and ![[ID]] in Markdown, and condition
values in query blocks, rules and schema query fields — in place, in one change. The
files are written for you to review and commit; nothing is committed, and no file is
renamed, since a file's name gives the entity's identity, which stays the same.

<id> is the entity's ID, or its identity (its file's name) when two entities share the
ID. Give the new ID, or --next for the next free number in the type's series; with
--against <ref> it is free on that branch too, the one a pull request merges into.

Nothing changes, and what needs a decision is listed with exit 1, when the ID is
written in plain text (prose, comments, code): --include-text rewrites it, --skip-text
leaves it; or in a CSV file, which Provenance never writes: --include-csv rewrites it.

For an ID two entities share after a merge, each reference is renamed when it meant
this entity on the side of the merge that wrote it, by blame through the merge; one
written in the merge, after it or not yet committed is listed instead, and
--leave-ambiguous leaves it naming the other entity.

--check changes nothing and lists what would change.

Exit codes: 0 renamed, or nothing to change with --check; 1 something listed to decide,
or changes with --check; 2 tool or usage error, an unknown entity, or a new ID that is
taken or not of the type's form.`,
		Args: rangeArgs("id", "new-id"),
		RunE: runRename,
	}
	c.Flags().Bool("next", false, "use the next free ID in the type's series")
	c.Flags().String("against", "", "with --next, a branch or commit whose IDs are taken too")
	c.Flags().Bool("check", false, "change nothing; list what would change")
	c.Flags().Bool("include-text", false, "rewrite plain-text mentions too")
	c.Flags().Bool("skip-text", false, "leave plain-text mentions as they are")
	c.Flags().Bool("include-csv", false, "rewrite the ID in CSV files too")
	c.Flags().Bool("leave-ambiguous", false, "leave references whose merge side can't be told naming the other entity")
	return c
}

func newFmtCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "fmt [path...]",
		Short: "Write entity files in canonical form",
		Long: `Write the Markdown entity files under each path (default: the whole repository) in
canonical form: frontmatter keys in schema order, one field per line, lists in block
style, empty fields left out, text with line breaks as literal blocks. The body is kept
as written. Edits to different fields of a file in canonical form merge cleanly.

Only the files changed since HEAD (staged, unstaged or untracked) are formatted, so a
file nobody touched never changes by accident; --all formats every entity file. Each
file rewritten is printed. Nothing is written unless every value reads back the same
and formatting again changes nothing.

--check writes nothing and lists each file not in canonical form. fmt --all --check is
the merge gate's check; validate reports the same files as content/format warnings.

A file whose frontmatter does not parse, or whose type is not declared, is skipped and
reported; validate reports why.

Exit codes: 0 done, or every file canonical with --check; 1 files not canonical with
--check, or a file skipped; 2 tool or usage error.`,
		RunE: runFmt,
	}
	c.Flags().Bool("all", false, "format every entity file, not only those changed since HEAD")
	c.Flags().Bool("check", false, "list files not in canonical form instead of rewriting them")
	return c
}

func newDiffCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "diff [<old> [<new>]]",
		Short: "Show what changed in the design history file between two git refs",
		Long: `Compare the design history file at two git refs, entity by entity: what was
added, removed or retyped, and for a changed entity, each field that changed, its
text block by block and word by word. A value is compared as the schema types it, so
reformatting a file, as fmt does, is no change; a moved file is no change either.
Calculated fields and query fields' results are compared too, marked derived.
Files that are not entities (.component, schema/, rules/, templates/, assets/, and
the images entities show) are listed by path.

The refs are written as git's: with none, diff compares HEAD with the working
tree; with one, that ref with the working tree; with two, the first with the
second. old..new is old and new; old...new compares new with its merge base with
old, which is what a pull request from new into old changes. A ref is a branch,
tag, commit or any revision git resolves, such as HEAD~2. Each side is read from
git's objects with its own schema and templates; nothing is checked out.

A side that has problems loading is compared as far as it loads, and its problems
are listed first. --scope takes a query file, an entity file or an entity's ID, as export's does,
resolved at each side; an entity in either side's scope is compared.

Each --output names an output: text; html, one self-contained file showing each
page the change touched as the site renders it at each side, marked block by block
and word by word, with unchanged blocks folded; or a project's template
templates/diff/<name>.tmpl, which replaces a built-in of the same name. name=file
writes it to file, and with no --output the text goes to standard output. Nothing
is written unless every output renders.

Exit codes: 2 for a ref that doesn't resolve, or any other error; otherwise 0,
whether or not anything changed, unless --exit-code is given: then 1 when
anything did.`,
		Args: maxArgs(2),
		RunE: runDiff,
	}
	c.Flags().String("scope", "", "`path` to a query file or entity file, or an entity ID, that limits the entities compared")
	c.Flags().StringArray("output", nil, "output to write, as `name` or name=file: text, html or a template in templates/diff/; repeatable (default: text to standard output)")
	c.Flags().Bool("exit-code", false, "exit 1 when anything differs")
	return c
}

func newExportCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "export <format>",
		Short: "Export the design history file (website, pdf, docx)",
		Long: `Run the exporter for format: website, pdf, docx, or a project-added exporter.

--scope takes a path to a standalone query file (a YAML from/where document) or to an
entity file, or an entity's ID. Pointed at a Document entity, export renders that Document through its own
template rather than the generic per-type rendering of its scoped entities.

--out defaults to ./_site. A non-empty output folder is only cleared if it contains a
.provenance-export marker written by a previous export; otherwise export refuses, so it
can never delete a folder it did not create.

Exit codes: 0 output written, 2 anything else. Export never returns 1 — judging content
is validate's job.`,
		Args:        exactArgs("format"),
		Annotations: inDevelopment,
		RunE:        runExport,
	}
	c.Flags().String("scope", "", "`path` to a query file or entity file, or an entity ID, that limits what is exported")
	c.Flags().String("out", "_site", "output folder `path`")
	return c
}

func newReleaseCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "release",
		Short: "Run the release gate and create release tags",
		RunE:  group,
	}
	tag := &cobra.Command{
		Use:   "tag <name>",
		Short: "Run the release-tag gate and create the tag",
		Long: `Run the release-tag gate and, on pass, create the tag name capturing the full
transitive bill of materials.

The gate blocks on any error-severity violation. For a system composed of components, it
also requires every pinned component to point to a tagged release.

Exit codes: 0 tag created, 1 gate blocked, 2 tool or usage error.`,
		Args:        exactArgs("name"),
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
	c.AddCommand(tag)
	return c
}

func newPluginCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "plugin <name> [args...]",
		Short: "Invoke an installed plugin",
		Long: `Invoke an installed rendering, exporter or import plugin. Arguments after name are
passed to the plugin unchanged.`,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) == 0 {
				return exitcode.Usage(fmt.Errorf("%s: missing argument <name>", commandName(c)))
			}
			return nil
		},
		Annotations: notImplementedYet,
		RunE:        notImplemented,
	}
	// Flags after the plugin name belong to the plugin.
	c.Flags().SetInterspersed(false)
	return c
}

func newSignCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "sign [<id>...]",
		Short: "Sign entities, a removal or the project's configuration",
		Long: `Record an electronic signature: who signed, when, what it means and in which role,
over the content of the entities named, as committed at HEAD. One signature can cover
many entities, and each is then judged by itself: editing one leaves the others signed.

What is about to be signed is listed first, with what changed in each entity since it
was last signed. Then the signer's passphrase is asked for, every time, and the
timestamp authority .component names is asked for the time; only a hash is sent to it.
The signature is written to the ledger, .signatures/, as a new file for you to commit.

--changed-since <ref> signs the entities whose content differs from it there, those
removed since included. --removed approves the removal of
a signed entity. --configuration approves .component, schema/, rules/ and templates/, in
the role and with the meaning the schema gives. --withdraw <entry> withdraws an earlier
signature, for the entities named or all it covers; its entry stays.

The schema can say which entities each role signs, and when. An entity named that it
doesn't let the role sign is refused, and one --changed-since finds is left out, with
the reason. provenance sign roles lists the project's roles and meanings.

The signer is the one whose entity has the key's public half. The first signature in a
project approves its own signer.

The key is the one in your key folder that a signer of this project has, or --key. With
no terminal, the passphrase is the first line of standard input.

Exit codes: 0 signed; 1 refused, such as uncommitted changes, a role not held or nothing
to sign; 2 a wrong passphrase, no key, no answer from the timestamp authority, or a tool
or usage error.`,
		RunE: runSign,
	}
	c.Flags().String("meaning", "", "what the signature `means`, such as approved")
	c.Flags().String("role", "", "the `role` it is made in")
	c.Flags().String("changed-since", "", "sign the entities changed since this branch, tag or `commit`")
	c.Flags().StringArray("removed", nil, "approve the removal of the entity that had this `id` or identity; repeatable")
	c.Flags().Bool("configuration", false, "approve .component, schema/, rules/ and templates/")
	c.Flags().String("withdraw", "", "withdraw the `entry` whose hash starts so")
	c.Flags().String("key", "", "the key `file` to sign with")
	keygen := &cobra.Command{
		Use:   "keygen",
		Short: "Make a key to sign with, locked with a passphrase",
		Long: `Make a signing key, lock it with a passphrase, asked for twice, and print its public
half, to add to the approval keys of your signer entity.

The key file is written to your own configuration folder, or to --out, and never inside
a git repository. A forgotten passphrase can't be recovered: revoke the key on
your signer entity and make another. What it signed before still counts.

Exit codes: 0 written, 2 tool or usage error.`,
		Args: noArgs,
		RunE: runKeygen,
	}
	keygen.Flags().String("out", "", "write the key to this `file`")
	verify := &cobra.Command{
		Use:   "verify [<id>...]",
		Short: "Check every signature, and report what each covers",
		Long: `Check every entry of the signature ledger, or those covering the entities named, and
report for each thing it covers whether the signature counts, or why it doesn't: content
changed, removed, withdrawn, doesn't count or invalid.

It works offline: a signature's time is checked against the certificates in .component,
and nothing is read from git.

Exit codes: 0 every entry checked is valid; 1 one is not; 2 tool or usage error. An
entity changed since it was signed is unsigned, which is for the project's rules to
report, so it is not an error here.`,
		RunE: runSignVerify,
	}
	verify.Flags().Bool("json", false, "emit machine-readable JSON")
	roles := &cobra.Command{
		Use:   "roles",
		Short: "List the roles and meanings to sign with, and who holds each role",
		Long: `List each role of the project's signers: who holds it, and what it signs with which
meaning, as the schema has it. These are the values --role and --meaning take.

A role's holders are the signers approved for it, so one just added to a signer's entity
isn't listed until that entity is approved.

Exit codes: 0 listed; 2 tool or usage error, or a project whose schema has no signers.`,
		Args: noArgs,
		RunE: runSignRoles,
	}
	c.AddCommand(keygen, roles, verify)
	return c
}

func newVerifyCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "verify",
		Short: "Verify binary artifacts and repository content hashes",
		RunE:  group,
	}
	artifact := &cobra.Command{
		Use:   "artifact",
		Short: "Check a binary against the published release manifest",
		Long: `Hash a binary's raw bytes — this binary if --path is not given, or any file, such as an
independently rebuilt candidate — and check it against its release's manifest,
SHA256SUMS, whose signature is checked first. The file being checked is only read,
never executed, and sha256sum -c and minisign -V repeat the check.

The manifest and its signature, SHA256SUMS.minisig, are downloaded from the release
this binary is (--release names another). With no network, give them with --manifest
(the signature is read beside it, or from --signature).

The signature must be by a release key built into this binary, or by the key --key
gives, a minisign public key or the file holding one. An auditor who doesn't trust
the binary passes the key published on the website and in the source repository.

Exit codes: 0 hash listed in a correctly signed manifest; 1 not listed, a bad,
missing or untrusted signature, a manifest of another release, or a development
build; 2 tool or usage error, such as a download that failed.`,
		Args: noArgs,
		RunE: runVerifyArtifact,
	}
	artifact.Flags().String("path", "", "`file` to check instead of the running binary")
	artifact.Flags().String("release", "", "the release `version` to check against (default: this binary's)")
	artifact.Flags().String("manifest", "", "a release's SHA256SUMS `file`, instead of downloading it")
	artifact.Flags().String("signature", "", "with --manifest, its signature `file` (default: the manifest's path with .minisig)")
	artifact.Flags().String("key", "", "the release `key` to trust instead of those built in: a minisign public key, or its file")
	artifact.Flags().Bool("json", false, "emit machine-readable JSON")
	content := &cobra.Command{
		Use:   "content",
		Short: "Compute the whole-repository content hash",
		Long: `Compute the whole-repository design history file content hash at HEAD or at a given
commit. The value is suffixed -dirty if the working tree differs from HEAD.

With --expected, compare against a known value and exit 1 on mismatch instead of only
printing it.

Exit codes: 0 printed or matched, 1 mismatch against --expected, 2 tool or usage error.`,
		Args: noArgs,
		RunE: runVerifyContent,
	}
	content.Flags().String("commit", "", "compute the hash at this commit `hash` (default: HEAD)")
	content.Flags().String("expected", "", "expected content `hash`; exit 1 if it differs")
	c.AddCommand(artifact, content)
	return c
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the tool version, source commit and Go toolchain",
		Long: `Print the tool version, source commit and Go toolchain. Include this in bug reports.
Also available as --version.`,
		Args: noArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			_, err := fmt.Fprint(c.OutOrStdout(), version.String())
			return err
		},
	}
}
