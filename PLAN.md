# Implementation Plan

> **Status: approved by Matt (2026-09-26).** This file is the plan: tasks,
> checkboxes and plan changes, all reviewed through pull requests. It began
> as an export of the Notion
> [Implementation Plan](https://app.notion.com/p/3e74f3521211810ba328edefa07e8528),
> retired 2026-10-05 and kept for history only.

## Progress

- [x] S0.1 Go module and command skeleton
- [x] S0.2 Build tooling and example-repo fixture
- [x] S0.3 CLAUDE.md, PLAN.md and website CLI reference
- [x] S0.4 Design reconciliation
- [x] S1.1 GitHub Actions CI workflow
- [x] S1.2 Reproducible-build check
- [x] E1.1 Exporter interface and output folder
- [x] E1.2 Entity discovery and parsing
- [x] E1.3 Schema loading, default entity pages, golden test
- [x] E1.4 Links, reverse links and list fields
- [x] E1.5 Markdown and wikilinks
- [x] E1.6 Project templates and template functions
- [x] E1.7 Query engine spike (decision task)
- [x] E1.8 Query blocks
- [x] E1.9 Calculated fields
- [x] E1.9a Multi-type query blocks
- [x] E1.9b Per-query templates
- [x] E1.10 `--scope` and Document export
- [x] E1.11 Git context and content hash
- [x] E1.12 Captions, cross-reference numbering and images
- [ ] E1.13 Bundled Mermaid and offline guarantee — *deferred 2026-10-04*
- [x] E1.13a Reference lists
- [x] E1.13b Citation templates
- [ ] E1.14 Epic close-out: docs and first binary release
- [x] E2.1 Validate design decisions
- [x] E2.2 `validate` command, report model and load errors
- [x] E2.3 Schema conformance (built-in)
- [x] E2.4 Content and links (built-in)
- [x] E2.5 Grammar: sub-queries, `value_of`, `missing`, `not_in`
- [x] E2.6 Grammar: `aggregation` and `duplicated`
- [x] E2.7 Grammar: transitive links and `code_blocks`
- [x] E2.8 Rule files
- [x] E2.9 Report formats
- [x] E2.10 Report templates
- [x] E2.11 Epic close-out: gate in CI, docs, release
- [x] E3.1 One loader
- [x] E3.2 Sources and content files
- [x] E3.3 Values and positions from the source
- [x] E3.4 Entity-level history
- [x] E3.5 Problems and checks
- [x] E3.6 Epic close-out
- [x] E4.1 Canonical form
- [x] E4.2 The formatter
- [x] E4.3 `provenance fmt`
- [x] E4.4 The gate
- [x] E4.5 Epic close-out
- [x] E5.1 Starter design
- [x] E5.2 The medical-device starter
- [x] E5.3 `provenance init`
- [x] E5.4 Getting started from `init`
- [x] E5.5 Epic close-out
- [x] E6.1 Design
- [x] E6.2 Complaints in the example
- [x] E6.3 The CSV source
- [x] E6.4 CSV checks
- [x] E6.5 Row pages
- [x] E6.6 Row history
- [x] E6.7 Epic close-out
- [x] E7.1 Design
- [x] E7.2 Tags and references in the example
- [x] E7.3 Page pipeline
- [x] E7.4 Parsing
- [x] E7.5 Numbering and resolution
- [x] E7.6 Checks
- [x] E7.7 Epic close-out
- [x] E8.1 Design
- [x] E8.2 Reports and evidence in the example
- [x] E8.3 Inheritance in the schema and model
- [x] E8.4 Templates
- [x] E8.5 One program for derived values
- [x] E8.6 Query fields
- [x] E8.7 Export
- [x] E8.8 Checks
- [x] E8.9 Epic close-out
- [x] E9.1 Design
- [x] E9.2 Loading a ref
- [x] E9.3 The comparison and `diff`
- [x] E9.4 Diff templates
- [x] E9.5 The rendered diff
- [x] E9.6 The example's pull-request summary
- [x] E9.7 Epic close-out
- [x] E10.1 Design and git's behaviour
- [x] E10.2 The example's approvals and justifications
- [x] E10.3 Changes by value
- [x] E10.4 `changes` and `last_changed`
- [x] E10.5 The scenarios
- [x] E10.6 History it can't read
- [x] E10.7 Epic close-out
- [x] E11.1 Design
- [x] E11.2 Identity
- [x] E11.3 New entities and ID schemes
- [x] E11.4 The reference index
- [x] E11.5 `rename`
- [x] E11.6 Epic close-out
- [x] E12.1 Design
- [x] E12.2 Signed manifest
- [x] E12.3 `verify artifact`
- [x] E12.4 Epic close-out
- [x] E13.1 Design
- [x] E13.2 Fingerprint
- [x] E13.3 Filtered rows in formulas
- [x] E13.4 Signers and keys
- [x] E13.5 Ledger and `sign`
- [x] E13.6 Timestamps
- [x] E13.7 Commits in rules
- [x] E13.8 Signed commits
- [x] E13.9 GPG commit signatures
- [x] E13.10 Approved configuration
- [x] E13.11 Signing many entities
- [x] E13.12 Signatures as facts; the example signed
- [ ] E13.13 Epic close-out

## Shape of the plan

- **Stage 0 — Skeleton CLI.** Every command from DES-0019 exists as a
  stub with its real flags and help text.
- **Stage 1 — CI.** GitHub Actions runs tests, lint, a reproducible-build check,
  and acceptance commands against the pinned example repo.
- **Epics — one per command.** Epic 1 is `export website`. Each task adds
  something visible to the same generated site, so progress can be checked by
  running the command and looking at the output.
- **Later epics** are outlined only; each gets detailed planning when the
  previous epic closes, using what was learned.

## Rules for Claude Code

1. **One epic = one branch; one task = one PR into it.** Each epic has a
   branch `epic/<id>-<slug>` (e.g. `epic/E2-validate`), cut from `main`, in
   every repository the epic touches: `provenance`, `provenance-ddf`,
   `provenance-example` and `provenance-website`. Each task is a branch
   `task/<id>-<slug>` cut from the epic branch, and its PRs target the epic
   branch in each repository. Don't start the next task until the previous
   one is merged into the epic branch. A task's PR ticks the task off in
   this plan's checklist, so the tick merges with the work, not in a PR
   of its own. While the epic is open, the example
   pin may point at a commit on the example's epic branch (`make
   bump-example EXAMPLE_BRANCH=epic/<id>-<slug>`). The epic merges into
   `main` once, at its close-out, in each repository, with the pin moved to
   the example's `main`. Plan-only changes go to `main`
   directly.
2. **Every task ends with something Matt can run.** The PR description has a
   *Check it yourself* block with exact commands and the expected result.
   Commands in this plan assume `make build` has produced `bin/provenance`,
   `alias prov=<path-to>/provenance/bin/provenance`, and a working directory
   inside a `provenance-example` checkout.
3. **Every task adds automated checks:** Go unit tests, plus a step in
   `scripts/acceptance.sh` that runs the new behaviour against the example repo.
   CI runs both.
4. **The example repo is the fixture.** CI checks out
   `dynamatt/provenance-example` at the commit pinned in
   `testdata/example-repo.ref`. If a feature isn't exercised by the example
   repo, the task first adds content to `provenance-example` (its own PR), then
   bumps the pin. Synthetic fixtures are for edge cases only, never instead of
   the example.
5. **Design drift is written back, not left in code.** If implementation needs
   behaviour the design docs don't specify, contradicts them, or settles
   something marked OPEN, the same PR (a) updates the design in
   `provenance-ddf` (its requirement and design elements; the Notion design
   pages are retired) marking the item DECIDED with a date, and (b) updates `provenance-website` where the change
   is user-visible (CLI reference, architecture page). The PR description lists
   these under *Design changes*. If the change is more than a clarification,
   stop and ask Matt before implementing.
6. **Determinism.** No map-iteration order, wall-clock timestamps or absolute
   paths in any output. Running the same command twice on the same commit
   produces byte-identical results.
7. **Exit code contract from day one** (DES-0018): `0` success, `1`
   expected failure reported, `2` tool/usage error.

## Decisions

**All proposals below approved by Matt, 2026-09-26.** S0.4 records them in the
design docs; the Datalog engine is still settled by spike E1.7.

| Decision | Proposal | Needed by |
| --- | --- | --- |
| CLI framework | `cobra` — nested subcommands (`sign verify`, `component add`, `verify artifact`), consistent help, can generate the website's CLI reference. Alternative: stdlib `flag` with hand-rolled dispatch (zero dependencies, more code to own). | S0.1 |
| Stub behaviour | Unimplemented commands print `<command>: not implemented yet` to stderr and exit `2`. | S0.1 |
| Version command | Add `provenance version` / `--version` (version, commit, Go toolchain). Not in Detailed Design §2 today; needed for bug reports and later by `verify artifact`. | S0.1 |
| Product docs timing | Requirements Spec §7b schedules product docs *after* core build. This plan starts a CLI reference section on the Hugo site now (Hugo already satisfies "off-the-shelf docs tool"). Update §7b to match. | S0.3 |
| Default `--out` | `./_site`. Export only cleans a non-empty output folder if it contains a `.provenance-export` marker it wrote itself; otherwise it refuses (exit 2), so it can never delete a user's folder. | E1.1 |
| Fallback rendering | When a type has no project template, export uses a built-in generic template (field table in schema order + body). Not currently in the design. | E1.3 |
| Template naming and data model | `templates/<TypeName>.tmpl`. Fields exposed to templates as PascalCase accessors (`.Title`, `.Statement`, `.Implements`), as the example's illustrative Requirement template already assumes — rather than `.Fields.title`. | E1.6 |
| Datalog engine | Resolved by spike task E1.7. Hard requirement: stratified aggregation (Detailed Design §5). Leaning hand-rolled semi-naive evaluator if no library supports that cleanly — small, auditable, fully owned. | E1.7 |
| Git access | `go-git` (pure Go) rather than shelling out to `git`: keeps the host's git version out of the validated configuration and the binary self-contained. Revisit only if performance on large histories is a real problem. | E1.11 |

## Design inconsistencies found while planning

Resolved by taking the most recent decision, judged from the design docs' own
narrative (later passes explicitly note what they superseded). S0.4 has applied
the edits to the design pages.

- **Template HTML constraint — RESOLVED: deferred.** High-Level Design §4.6 is
  marked "NARROWED, then deferred" and Detailed Design §7 calls the constrained
  vocabulary "the idea explored earlier", so both postdate the Requirements
  Spec §7 sentence. v1 templates may use unconstrained HTML. *Fix:*
  Requirements Spec §7 — replace "is built for the website exporter regardless"
  with the deferral and its deferred bill.
- **Query-block example — RESOLVED: word operators.** High-Level Design §4.3a
  itself records that the grammar was "consolidated to one grammar (Detailed
  Design §6) once noticed"; its example block just wasn't updated. *Fix:*
  High-Level Design §4.3a example → `operator: equals`, and replace the stale
  `component`/`COMP-04F2` filter with the `status: approved` example used in
  DOC-0001.
- **`--scope` grammar — RESOLVED: path only.** Detailed Design §2 says a
  compact CLI string syntax "was considered and dropped", which is the later
  decision. *Fix:* Detailed Design §6 opening — describe `--scope` as a path to
  a query file or entity, and the HTTP API as `where=` JSON /
  `POST /api/query`, dropping `q=`.
- **Reference Count `direction` — RESOLVED: removed.** Detailed Design §6
  explicitly says it "narrows what Requirements Spec §6 originally specified".
  *Fix:* Requirements Spec §6 — drop `direction` from the parameter list and
  example; note that incoming checks use the link's `reverse_name`.
- **Gate output formats — RESOLVED (Matt, 2026-09-26).** Add
  `validate --format json|junit|sarif` to Detailed Design §2, keeping exit
  codes as the only guaranteed contract.
- **Export exit codes — RESOLVED (Matt, 2026-09-26).** `0` written, `2` for
  anything else; export never returns `1`, because judging content is
  `validate`'s job.

## Stage 0 — Skeleton CLI

### S0.1 Go module and command skeleton

**Deliverables:** `go.mod` (`github.com/dynamatt/provenance`, pinned `go` and
`toolchain` directives); `cmd/provenance/main.go`; `internal/cli/` registering
every command and subcommand from Detailed Design §2 with its real arguments,
flags and help text, each returning a not-implemented error; central exit-code
handling in one package; `provenance version`.

**Tests:** every command exists; flags parse; stubs exit 2; unknown flags and
missing arguments exit 2.

**Check it yourself:**

```bash
go build -o bin/provenance ./cmd/provenance
prov --help                      # lists every command from Detailed Design §2
prov export --help               # shows <format>, --scope, --out
prov export website; echo $?     # "export: not implemented yet" then 2
prov version
```

### S0.2 Build tooling and example-repo fixture

**Deliverables:** `Makefile` with `build` (`CGO_ENABLED=0`, `-trimpath`, fixed
`-ldflags` with version injected), `test`, `lint` (`gofmt`, `go vet`,
`staticcheck`), `acceptance`, `example` and `ci` (all of the above).
`testdata/example-repo.ref` holding a `provenance-example` commit SHA;
`make example` clones it into `.cache/example` at that SHA; `make bump-example`
moves the pin to `main`. First `scripts/acceptance.sh`: runs `--help` and
`version` inside the example checkout.

**Check it yourself:**

```bash
make ci                                   # passes
make build && sha256sum bin/provenance
cp -r . /tmp/prov2 && (cd /tmp/prov2 && make build && sha256sum bin/provenance)   # same hash
```

### S0.3 CLAUDE.md, PLAN.md and website CLI reference

**Deliverables (provenance):** `CLAUDE.md` (layout, make targets, the rules
above, links to this project's Notion design pages and the example/website
repos); `PLAN.md` (export of this page); `tools/gendocs` that writes one
Markdown page per command from the CLI definitions, so reference docs can't
drift from `--help`.

**Deliverables (provenance-website):** `content/docs/cli/` generated from
`gendocs`, with each command marked *Not yet implemented* until its epic lands;
replace the nav's placeholder "Docs" link (currently pointing at
`provenance/tree/main/docs`); update README's "Known placeholders". Markdown
lint stays green.

**Check it yourself:** `hugo server` in the website repo → `/docs/cli/` lists
every command with its flags.

### S0.4 Design reconciliation — DONE 2026-09-26

Applied the fixes from *Design inconsistencies* and the approved *Decisions* to
the Notion design pages (each change marked DECIDED 2026-09-26). No code.

**Check it yourself:** Notion page history shows each change, dated and marked
DECIDED.

## Stage 1 — CI

### S1.1 GitHub Actions CI workflow

**Deliverables:** `.github/workflows/ci.yml` on push and pull request:
`setup-go` from `go.mod`, `make lint test build`, `make example`,
`make acceptance`; binary uploaded as an artifact with its SHA-256 in the job
summary. An `actionlint` job, matching the website repo.

**Check it yourself:** open a PR → green check. Push a commit that breaks a
unit test → red. Push one that breaks an acceptance step → red, and the log
names the failing command.

### S1.2 Reproducible-build check

Detailed Design §4 requires "a CI job that proves it". Doing it now, before
there's a frontend bundle, is cheap and catches regressions from the first line
of real code.

**Deliverables:** job that builds linux/amd64, darwin/arm64 and windows/amd64
on two different runners with different checkout paths, then compares
SHA-256s; publishes the hashes in the job summary; fails on any difference.
Build recipe documented in `docs/building.md`.

**Check it yourself:** job summary shows matching hash pairs. Locally, add a
timestamp to `-ldflags`, rebuild twice → hashes differ (then revert).

## Epic 1 — `export website`

**Goal:** `provenance export website` produces the full DHF static site for
`provenance-example`: every entity, links and reverse links, Documents rendered
from live query blocks and wikilinks, calculated fields, git provenance stamps,
bundled diagrams, zero network access, byte-for-byte deterministic.

**Why first:** it pulls in almost the whole core (parsing, schema, graph, query
engine, templates, content hash) that every later command reuses, and its
output is easy to eyeball.

**Standing acceptance for every E1 task:** exporting twice gives an empty
`diff -r`; the golden-site test (from E1.3) passes, and the PR shows the golden
diff so the rendering change can be reviewed directly.

### E1.1 Exporter interface and output folder

**Deliverables:** exporter interface (entity graph + templates in → output
folder out) with a registry, so formats aren't special-cased (Requirements
Spec §7). `website` registered; `pdf` and `docx` recognised but report "not
available in this release" and exit 2; unknown formats exit 2. Repo-root
discovery (walk up to `.component`); `.component` loaded. `--out` handling per
Detailed Design §2. Writes `index.html` showing the component name and code.

**Check it yourself:**

```bash
prov export website && open _site/index.html   # "NeuroPulse Implantable Stimulator System (NEURO)"
prov export pdf; echo $?                        # not available in this release, 2
mkdir notmine && touch notmine/x && prov export website --out notmine; echo $?   # refuses, 2
```

### E1.2 Entity discovery and parsing

**Deliverables:** repository walk skipping configuration folders (`schema/`,
`rules/`, `templates/`, `.signatures/`, `assets/`, `.git`, the output folder);
any `.md` with YAML frontmatter containing `id` and `type` is an entity,
everything else (e.g. `README.md`) is ignored. Parser keeps the raw file bytes
(needed for the content hash in E1.11). Duplicate IDs fail with exit 2 naming
both files, since links can't be rendered unambiguously. `index.html` lists all
entities grouped by type.

**Check it yourself:** index lists USR-0001–0002, REQ-0001–0003, DES-0001,
SEV-0001–0003, OCC-0001–0003, RSK-0001, VER-0001–0002, EVD-0001–0002, ECO-0001
and DOC-0001. Copy `REQ/REQ-0001.md` to `REQ/copy.md` → exit 2 naming both
paths.

### E1.3 Schema loading, default entity pages, golden test

**Deliverables:** parse `schema/*.yaml` and `schema/enums/*.yaml` into the
Detailed Design §5 type model (`string`, `text`, `number`, `date`, `boolean`,
named enums, `link`, `list`, `calculated`, `body: true`). Map frontmatter and
body onto typed values. Only problems that prevent loading fail export
(exit 2); rule-level checks belong to `validate` (Epic 2). Built-in fallback
template → one page per entity (`_site/entities/<ID>.html`). Golden-site
snapshot of the example export in `testdata/golden/`, with
`make golden-update`.

**Check it yourself:** REQ-0001's page shows status `approved`, order `1`, and
the shall-statement from the body. Change a field's `type` in
`schema/Requirement.yaml` to `strnig` → exit 2 naming the file and field.

### E1.4 Links, reverse links and list fields

**Deliverables:** `link` fields render as hyperlinks; incoming facets are
derived from `reverse_name` and shown on target pages; unresolved targets
render with a visible *unresolved* marker (not an error — Reference Validity is
Epic 2). `list` fields render as tables.

**Check it yourself:** REQ-0001's page shows *verified by: VER-0001* even
though REQ-0001's file never mentions it (the link is declared on the protocol,
the later artefact; changed 2026-09-28, Matt). EVD-0001 shows its equipment
table. Change a link to `REQ-9999` → marked unresolved, exit 0.

### E1.5 Markdown and wikilinks

**Deliverables:** `goldmark` with a `markdown` template function (Detailed
Design §7); a wikilink extension for `[[ID]]`, `[[ID|label]]`, `[[ID#field]]`
and `![[ID]]` (High-Level Design §4.3a). Embeds render the target through its
type template. Embed cycles fail with exit 2 naming the cycle, rather than
publishing a broken document.

**Check it yourself:** DOC-0001 (still on the fallback template) shows
`[[REQ-0001]]` as a link, `[[REQ-0002#title]]` replaced by REQ-0002's title as a
link, and REQ-0003 embedded in full. Add `![[DOC-0001]]` to DOC-0001 → exit 2
with the cycle path.

### E1.6 Project templates and template functions

**Deliverables:** load `templates/<TypeName>.tmpl` (`html/template`), falling
back to the built-in template. **Site-level overrides (added 2026-09-27,
Matt):** `templates/style.css` (stylesheet), `templates/_layout.tmpl` (page
layout wrapping every page) and `templates/_index.tmpl` (the site's main page)
each replace the built-in one independently; any not provided falls back to
the built-in. The underscore prefix keeps them from colliding with a type
template, since CamelCase type names cannot start with `_`. A project template
that fails to parse or execute exits 2 naming the file and line. The layout and
index data contracts are recorded in Detailed Design §7. Template functions:
`markdown` and link helpers. **Relative heading depth (changed 2026-09-28,
Matt):** templates and Markdown write ordinary `<h1>`–`<h6>`, and the engine
shifts headings by render depth after rendering, keeping attributes (Detailed
Design §7). There is no `heading N` function. Data model per Detailed Design
§7. **Example-repo PR:** rename `Requirement.tmpl.illustrative` →
`Requirement.tmpl`, rewritten to plain `<h1>`/`<h2>` and link helpers; add a
`templates/style.css`, `templates/_layout.tmpl` and `templates/_index.tmpl` so
the example exercises every override; update `templates/README.md` and the
README's "nothing in templates is functional" note; bump the pin. The built-in
fallbacks keep unit-test coverage.

**Check it yourself:** REQ pages use the project template ("Implements"
heading); DES pages still use the fallback. REQ-0003 embedded in DOC-0001
renders its headings deeper than on its own page. Every page carries the
example's layout and stylesheet, and the index is the example's own. Delete
`templates/style.css`, re-export → the built-in stylesheet comes back while the
layout stays the example's. Break a `{{` in `templates/_layout.tmpl` → exit 2
naming the file and line.

### E1.7 Query engine spike (decision task)

**Deliverables:** timeboxed comparison of candidate Datalog engines (existing
Go libraries vs a hand-rolled semi-naive evaluator), each implementing three
fixed cases: DOC-0001's query block, one Query Assertion using `via:`, and
`MAX(failure_modes[].row_rating)` (stratified aggregation). Benchmarked on a
synthetic 10k-entity graph. High-Level Design §4.5 and the Detailed Design §5
engine-choice note updated to DECIDED.

**Check it yourself:** read the comparison in the PR and the Notion update;
`go test ./internal/query/...` runs the three cases for the chosen engine.

### E1.8 Query blocks

**Deliverables:** the Detailed Design §6 condition grammar as one shared module
(word operators, implicit AND, `any_of`, `{field: …}` values, list sub-fields),
compiled to Datalog. Fenced `query` blocks in bodies resolved live with `from`,
`where`, `order_by` and `render: full | field:<name> | id`. Errors point at the
file and block and list valid operators.

**Check it yourself:** DOC-0001's *Requirements* section lists approved
requirements ordered by `order`. Set REQ-0002 to `draft` (uncommitted) and
re-export → it disappears. Change a block's operator to `"="` → exit 2 listing
valid operators.

### E1.9 Calculated fields

**Deliverables:** Excel-style formula parser (Detailed Design §5) compiled to
Datalog built-ins: arithmetic, comparison, `AND`/`OR`/`NOT`, `IF`, `MAX`,
`MIN`, `SUM`, `COUNT`, `AVG`, `ISBLANK`, dot access across a `link`, `[]` list
extraction, `calculated` sub-fields inside `list` rows.

**Check it yourself:** RSK-0001 shows `row_rating` for each failure mode and
`overall_risk_rating` equal to the largest — check by hand from the linked
SEV/OCC scores. Change an OCC score → both update.

### E1.9a Multi-type query blocks (added 2026-10-03, Matt)

**Deliverables:** a query block's `from` takes one type or a list of types
(Requirements Spec §4a), and results of every type sort together by
`order_by`, then ID. Decide how a field present on only some of the selected
types behaves and record it in Detailed Design §6. Proposal: a name used in
`where`, `order_by` or `render: field:` must exist on at least one selected
type, with the same field type wherever it is declared (otherwise exit 2
naming the types); on an entity whose type lacks it, the field is empty,
exactly like an unset field (`exists` fails, `not_equals` holds, it sorts
last, `render: field:` marks it *empty*). Embeds, heading shifts and cycle
detection are unchanged. **Example-repo PR:** add DOC-0002 *Risk Management
Summary* with a block `from: [Risk, Requirement]` ordered by `order`; bump
the pin. **Website:** the query-block page documents the list form.

**Check it yourself:** DOC-0002 interleaves RSK-0001 and the requirements by
`order` (ties by ID). Add `where: {field: hazard, operator: exists}` → only
RSK-0001, since Requirement has no `hazard`. Misspell it `hazrd` → exit 2
naming Risk and Requirement.

### E1.9b Per-query templates (added 2026-10-03, Matt)

**Deliverables:** named presentation templates (Requirements Spec §7).
Proposal, to record in Detailed Design §7: `templates/<name>.tmpl` where
`<name>` is lower-case kebab-case (`requirement-checklist`), so it cannot
collide with a CamelCase type template or an `_`-prefixed site override. A
named template receives the same entity data as a type template and works
the same way (functions, heading shift, embeds), and is parsed up front like
every template. Query-block keys: `template: <name>` for every result, and
`templates: {<Type>: <name>, …}` per type, unlisted types keeping their
default. Exit 2 at the block's file and line for an unknown template, a
`templates` key that is not one of the block's `from` types, `template` and
`templates` together, or either with `render: id` or `field:`. A named
template that fails to execute is reported at its own file and line, as type
templates are. Choosing a template for `![[ID]]` embeds is out of scope;
raise it if the example needs it. **Example-repo PR:** add
`templates/requirement-checklist.tmpl` and `templates/risk-summary.tmpl`,
used by DOC-0002 through `templates:`; DOC-0001 keeps the default
Requirement template; bump the pin. **Website:** publish the query-block
page's *Custom templates* section and the `template`/`templates` keys
(drafted by Matt, 2026-10-03), checked against what shipped.

**Check it yourself:** DOC-0002 shows requirements as checklist rows and
RSK-0001 as a summary, while DOC-0001 still shows full requirements. Rename
`templates/risk-summary.tmpl` → exit 2 naming DOC-0002's line and the
missing template. Remove `templates:` → every result uses its type's
default.

### E1.10 `--scope` and Document export

**Deliverables:** scope resolution (Detailed Design §2): an entity file
resolves via the dependency walk (itself plus everything pulled in by query
blocks and embeds); a Document scope renders that Document through its own
template as the site's main page; a standalone `from`/`where` YAML file scopes
to its result set. References to out-of-scope entities render as the plain
citable ID (Requirements Spec §7). The dependency walk is a reusable
function — E1.11's `last_changed_sha` needs it. **Example-repo PR:** add
`scopes/approved-requirements.yaml`.

**Check it yourself:**

```bash
prov export website --scope DOC/DOC-0001.md --out _doc          # _doc/index.html is the SRS
prov export website --scope REQ/REQ-0001.md --out _req          # only REQ-0001; "USR-0001" as plain text
prov export website --scope scopes/approved-requirements.yaml --out _q
```

### E1.11 Git context and content hash

**Deliverables:** git access via `go-git` (Detailed Design §2). **Content
hash**: the exact byte set, file ordering and path encoding written into
Detailed Design §4 as a precise algorithm (this is the audit-critical
definition and the one `verify content` will check); `-dirty` suffix when the
working tree differs from HEAD. **`last_changed_sha`** per Detailed Design §4's
three rules, using the E1.10 walk. **Revision history** from git log and tags
(Requirements Spec §7). Template context gets `git_sha`, `content_hash`,
`last_changed_sha`; the fallback template shows them in a footer. Also wires
`verify content` (same function — a small piece of the `verify` epic pulled
forward so the footer can be cross-checked).

**Check it yourself:**

```bash
prov export website && prov verify content    # footer hash == printed hash
echo " " >> DES/DES-0001.md                   # uncommitted edit
prov verify content                           # ...-dirty
```

Then commit an edit to REQ-0001 → DOC-0001's `last_changed_sha` moves; commit
an edit to DES-0001 (not pulled into DOC-0001) → it doesn't.

### E1.12 Captions, cross-reference numbering and images

**Deliverables:** two-pass render — number captions in document order per
render, then resolve inline references to them as "Figure N". **Captions at
the point of use (changed 2026-10-04, Matt, from review):** a caption belongs
to where a figure, table or equation is used, not to the asset, so it is a
` ```caption ` block (kind, id, Markdown text) right after the image, table,
embed or fenced block it captions, referred to with `[[#id]]`.
**Caption kinds fixed (decided 2026-10-04, Matt, from review):** figure,
table (captioned above) and equation, with no configuration file; how a
caption looks is the stylesheet's concern (Requirements Spec §7). **Images (added
2026-10-04, Matt):** image files (SVG, PNG, JPEG, GIF, WebP) referenced from
Markdown are copied into the site; a URL or a missing file exits 2.
Equations render with E1.13's bundled renderers. **Example-repo PR:** images
in each format in `assets/`, two captioned figures and a captioned table in
DOC-0001, a captioned photo in EVD-0001.

**Check it yourself:** DOC-0001 shows "Figure 1" under the control loop and
in the sentence referencing it, "Table 1" above the limits table. Caption a
second image above the first → numbers move, text follows.

### E1.13 Bundled Mermaid and offline guarantee

**Deferred (2026-10-04, Matt):** picked up when
diagrams are needed. Until then `mermaid` blocks export as their marked
source (validate's BlockLanguage rule reports them), and E1.14 does not wait
for it.

**Deliverables:** Mermaid JS checked in under an embedded asset folder with a
pinned version and SHA-256 verified at build; copied into the site; `mermaid`
fences render client-side. Acceptance step fails if any `src`/`href` in the
output loads an asset from a remote host. Reproducible-build job stays green
(the asset is a checked-in file, not a bundler output). draw.io stays deferred
until the example repo has a draw.io asset. **Example-repo PR:** add a Mermaid
diagram to DES-0001.

**Check it yourself:** turn networking off, open
`_site/entities/DES-0001.html` → diagram renders.

### E1.13a Reference lists (added 2026-10-04, Matt; revised 2026-10-05)

**Deliverables:** a document lists every reference it makes, internal and
external (`provenance-ddf` USR-0022, REQ-0127..0134, DES-0046, DES-0047),
without its author adding anything to the Markdown: like revision history,
the list is the template's. External sources are ordinary entities of a
project-defined type (e.g. `Reference`, `REF-0001`), cited with `[[ID]]`;
there is no new link syntax.

- **Citations** are the `[[ID]]`, `[[ID|label]]` and `[[ID#field]]`
  wikilinks in Markdown rendered on the page, including inside embeds and
  query results rendered in full. Not citations: `![[ID]]` embeds, link
  fields rendered with `link`, and `[[#id]]` or a reference to a captioned
  entity numbered on the page. An entity cited twice is listed once.
- **Two renders per page.** The first collects the citations; the second
  renders with them known. Output is the second render's.
- **`.Citations`** on the page's own entity, in its type template: the cited
  entities as entity maps, in order of first citation, each with
  `.CitationIndex` (1-based position among all) and `.TypeCitationIndex`
  (position among cited entities of its type). It is empty when the entity
  is embedded or shown by a query, so a list in `Document.tmpl` appears once
  per page. The layout receives the same `.Citations` (empty on the site
  index, which is about no entity), so a project may list references on every page from
  `_layout.tmpl` instead; a unit test covers this, the example does not use
  it. Built-in templates show no list, so existing output is unchanged.
- Out of scope: the plain ID, with title. Missing: marked *unresolved*.
  Neither fails export (Reference Validity is `validate`'s job).

**Example-repo PR:** `schema/Reference.yaml` (title, author, publisher, year,
identifier, url, accessed); `REF/` with ISO 14971:2019, IEC 60601-1 and one
journal paper; cite them in DOC-0001's prose and in REQ-0003 (which DOC-0001
embeds, so collection through embeds is exercised); a new
`templates/Document.tmpl` (the built-in page plus a *References* section at
the end: *Internal* lists cited Documents, *External* cited `Reference`
entities, each only when it has entries (changed 2026-10-06, Matt); DOC-0001
cites DOC-0002); bump the pin. **DDF:** add the
section to its own `Document.tmpl` once this ships.

**Check it yourself:** DOC-0001 ends with *References* split into
*Internal* (DOC-0002) and *External* (the three
`REF-` entities), each in first-citation order, with nothing added to its
Markdown; the citation inside the embedded REQ-0003 is listed. Cite REF-0002
again earlier in DOC-0001 → it moves up. REQ-0003's own page has no list
(Requirement.tmpl doesn't add one). Export with `--scope` on DOC-0001 →
out-of-scope entries show as plain IDs.

### E1.13b Citation templates (added 2026-10-04, Matt; revised 2026-10-07)

**Deliverables:** how an inline citation renders is the project's too
(REQ-0132). `templates/_cite.tmpl` (site override) renders every `[[ID]]`
and `[[ID|label]]`, receiving the cited entity as in `.Citations`, with
`.CitationIndex`, `.TypeCitationIndex` and `.CitationLabel` (the label, or
empty), from E1.13a's first render, so it can render by type or by field.
`.CitationLabel`, not `.Label`: entity maps carry a key per field, and the
example's SeverityLevel and OccurrenceLevel already declare `label`; the
three keys are reserved (decided 2026-10-07, Matt). `[[ID#field]]` and
`[[#id]]` keep their current rendering. The file's final line break is not
part of the citation. The site index has no citations and renders them as
today. `_cite.tmpl` is an input of every page that cites anything, and with
it the cited entities are too. Without `_cite.tmpl`, citations render
exactly as today, so existing golden output is unchanged. Record in DES-0046
and the template files design (DES-0031).

**Example-repo PR:** `templates/_cite.tmpl` rendering a `Reference` as a
bracketed number linked to its own page, not to its list entry, so it works
on pages without a list (decided 2026-10-07, Matt), with a label as a
locator (`[[REF-0001|clause 7]]` → `[3, clause 7]`), and anything else as
its linked ID or label; DOC-0001 cites ISO 14971 by clause; bump the pin.

**Check it yourself:** DOC-0001 shows `[1]`, `[2]`, `[3, clause 7]` where it
cites the `REF-` entities, matching the *External* list, and IDs everywhere
else. REQ-0003's own page shows `[1]` for REF-0002. Delete `_cite.tmpl` →
citations show IDs again, output otherwise unchanged.

### E1.14 Epic close-out: docs and first binary release

**Deliverables:** website `export` reference page complete (usage, scope
files, template authoring (type templates, named presentation templates,
citation templates (`_cite.tmpl`, `.CitationLabel`) and `.Citations`, and the stylesheet, layout and index
overrides) and template functions, context
variables);
architecture page updated where implementation refined the design; example-repo
README updated for what now works. GitHub release `v0.1.0-alpha` built by CI
with a `SHA256SUMS` manifest (format recorded in DES-0025 — it's what
`verify artifact` will check later).

**Check it yourself:** download the release binary on a second machine,
`sha256sum` matches `SHA256SUMS`, and `export website` on the example repo
matches the golden site.

## Epic 2 — `validate`

> **Status: decisions agreed with Matt 2026-10-11.** Nothing below is started
> until the plan PR is merged.

**Goal:** `provenance validate` is the merge gate (REQ-0054). It loads the
repository, runs the built-in checks and every rule in `rules/`, and reports
every violation (REQ-0038) with its file and line, in text, JSON, JUnit or
SARIF (REQ-0059), or through a project's own report template. It exits `1`
while any error-severity violation exists and `0` otherwise, warnings
included (REQ-0055). The example repository runs it as a required check on
its pull requests, from a released binary (REQ-0060).

**A rule is a query.** A rule file is a query block's `from` and `where`
with a `severity` and a `message`; every entity, row or link the query
matches is a violation. There are no hard-coded rule types: what the
library of rule types did is done by extending the shared condition grammar
(DES-0015), so query blocks, `--scope` files and rules all gain it, and a
rule's violations are exactly what its query shows when embedded in a
document.

**Why next:** it is the product's reason to exist at the merge gate, and it
reuses almost all of Epic 1: entity loading, the schema, the typed model,
the condition grammar and Datalog engine, and the dependency walk that
already finds every wikilink, query block, caption and image.

**Standing acceptance for every E2 task:**

- `validate` on the clean pinned example exits `0`, and its text report is
  byte-identical to `testdata/validate/clean.txt`. The warnings it prints
  are part of that file, so a new warning shows in the PR diff.
- Each new check is proven in `scripts/acceptance.sh`. The step breaks one
  example entity in the checkout, expects exit `1` and the exact report
  line, then restores the file. This is the pattern E1.8 used for query
  errors.
- Running it twice gives byte-identical reports. Violations are sorted by
  file, line, rule ID and message, never by map order.

### Decisions (agreed with Matt 2026-10-11)

| # | Decision | Agreed |
| --- | --- | --- |
| D1 | A field's `default:` (OPEN since Detailed Design §5) | **Removed from the schema DSL.** The file is the whole record: an omitted field is blank everywhere (export, queries, rules, editor). A field that must have a value says `required: true`. `default:` becomes an unknown schema key. The example's ten defaults go; the fields they were on become `required: true` (every example entity already sets them). |
| D2 | Load errors (unparsable frontmatter, missing `id`/`type`, a duplicate ID, an unknown type, a broken schema or rule file) | **Violations, not tool errors:** reported with file and line, exit `1`. Exit `2` is kept for the tool and its invocation (bad flags, unreadable repository, I/O). A broken schema skips every rule, because rules are checked against it, and the report says so; a broken rule file skips only itself. `export` keeps exiting `2` on the same problems. |
| D3 | Checks that need no rule file | **Built in, IDs under `schema/…`, `content/…` and `links/…`, not configurable.** Errors: schema conformance, ID format, everything that would stop `export`, a block this version can only show as source (DES-0036), and link integrity (unresolved links and inline references, a target type outside the field's `target:`, `[[ID#field]]` naming a field the target lacks), which replaces the Reference Validity rule type. Warnings, against clutter: an unused enum, record or entity type (no entities and no link field targeting it), an unused named template, a `_`-prefixed template that is no site override, a type template naming no declared type. |
| D4 | Rules are queries (replaces the fixed rule-type library; REQ-0035 reworded) | **A rule file is `severity`, `message`, `from` and `where`; every match is a violation.** The grammar gains (D5): sub-queries on list and link fields, `value_of` and outer references, `missing`, `not_in`, sub-queries on `from` (*revised 2026-10-15: replaces `duplicated`*), `aggregation`, transitive links, and a derived `code_blocks` list. REQ-0035 becomes "the rule language shall be built into the binary; projects configure rules in it and cannot extend it." REQ-0041–0047, REQ-0049 and REQ-0052 are reworded from rule types to what the language can express; REQ-0050 moves to the built-in checks (D3). Blanks never match a comparison, so a rule that must catch missing data says so with `missing`. |
| D5 | The condition grammar (DES-0015) | A test is `field`, `operator` and `value` (a literal) or `value_of` (a field). Inside a sub-query, names are the item's; `^name` is the enclosing entity's field (`^^` two levels out). A list or link field may instead take `where:` (tested on each row or linked entity; `transitive: true` follows a link to any depth) and optionally `aggregation: {type: count\|sum\|min\|max\|avg, field: …}`, whose single value `operator` and `value`/`value_of` then test, with the formula language's blank semantics (DES-0012). `{list, subfield}` and `{via, field}` are removed in favour of sub-queries; conditions inside one sub-query are about one item. Nested `any_of` is allowed everywhere. New operators: `missing`, `not_in`. A sub-query may take `from: <types>` instead of `field`, holding when some entity of those types matches; with `^` it compares an entity with others no link reaches (*revised 2026-10-15: replaces `duplicated`, whose comparison set the query now states*). `code_blocks` is a derived list on every entity with `language` (`none` for a bare fence) and its line. |
| D6 | A rule file's name and ID | **The file name is the ID:** `rules/<id>.yaml`, lower-case kebab-case; a rule file has no `id:` key. |
| D7 | Rules this version can't check (Signature Presence, Content Frozen After Release) | **Removed from the example and the DDF until the `sign` and `release tag` epics,** which define the facts (signatures, released content) they query. REQ-0048 and REQ-0051 stay as they are. |
| D8 | Where a violation is placed | The matched field's line; a `missing` field or absent aggregated field at the entity's `id:` line; a matched list row at the row; a matched link target at the line in the *source* entity where that link value is written; an `aggregation` at its field; a sub-query on `from` at the entity's `id:` line, naming the entities found (*revised 2026-10-15*); a cycle on each member's link field; an `any_of` at its first matching test in file order; a rule-file problem at its line in the rule file. A rule's violations are always in the matched entity's own file. |
| D9 | Report formats | **text:** `path:line: error\|warning [rule-id] message (ENTITY-ID)`, a line for skipped rules, then `N errors, M warnings`. **json:** `version: 1`, `violations[]` (`rule`, `severity`, `message`, `entity`, `path`, `line`), `summary` (`errors`, `warnings`, `rules_skipped`). **junit:** one test case per rule and built-in check; errors fail it, warnings go to `system-out`. **sarif:** 2.1.0, one run, a rules entry per rule and built-in check, one result per violation, repository-relative locations. No timestamps, no absolute paths. Field names are recorded in the DDF; only the exit code is guaranteed (DES-0018). |
| D10 | Custom reports | **`validate --output <name>`** renders `templates/reports/<name>.tmpl` (`html/template` when the name ends `.html`, otherwise `text/template`) with `.Violations`, `.Rules` (every rule and built-in check, with its violations, so passing ones can be listed), `.Summary` and the git stamps. The exit code is unchanged. |
| D11 | Where reports go | **`--output <name>[=<file>]`, repeatable**, names a format (`text`, `json`, `junit`, `sarif`) or a report template (D10) and writes it to the file, creating its folders and never emptying one, or to standard output when no file is given. One run writes every report: at most one goes to standard output, no file twice, and nothing is written unless all render. With no `--output`, text goes to standard output. A report template can't take a format's name. A report goes into the exported site by running `export` first (it empties its folder) and then `validate --output <name>=_site/…`. (*Revised 2026-10-25: replaces `--format`, `--report` and `--out`, which took several runs for several reports.*) |

Not in this epic: composed-graph validation across components (REQ-0025,
the `component` epic); live feedback in the editor (REQ-0053, `serve`);
`fmt --check` at the gate (the `fmt` epic); a validation page built by
`export` itself; stricter reviewers for schema and rules (REQ-0034, a host
setting, documented in E2.11).

**Order:** the built-in checks first (E2.2–E2.4), then the grammar
(E2.5–E2.7), then rule files (E2.8), so the gate never reads a rule written
in grammar it doesn't have. Until E2.8 the example's rule files are not read;
each grammar task proves itself through query blocks in a review document
the example gains in E2.5.

### E2.1 Validate design decisions

**Deliverables:** the decisions above written into `provenance-ddf`, each
marked DECIDED 2026-10-11:

- DES-0010: no `default:`.
- DES-0015: the grammar (D5).
- DES-0016: rule files as queries (D4, D6), with one worked rule per former
  rule type.
- DES-0018: the load-error exit code (D2).
- REQ-0035, REQ-0041–0047, REQ-0049, REQ-0050, REQ-0052 reworded (D4).
- A new design element for the built-in checks (D3), the violation
  placement (D8), the report formats (D9) and report templates (D10, D11).
- The DDF's own `rules/` rewritten in the new form: the two Signature
  Presence rules and `released-requirement-frozen` removed (D7),
  `cross-references-resolve` removed (D3).

`internal/schema`'s `Default` field is removed (`default:` is then an
unknown key; reporting it is E2.3's). No `validate` behaviour yet: like S0.4,
this task is design only.

**Website PR:** the schema page loses `default`; the query and condition
pages describe the grammar as decided, marked as arriving in E2.5–E2.7.

**Example-repo PR:**
- Remove every `default:`; add `required: true` where one was.
- Rewrite every rule file in the new form, without `id:`.
- Remove `requirement-approval-signed`, `content-frozen-requirement` and
  `cross-references-resolve`.
- Bump the pin.

**Check it yourself:** read the DDF diff, then
`prov export website && diff -r _site ../provenance/testdata/golden` shows
only the commit and content-hash stamps.

### E2.2 `validate` command, report model and load errors

**Deliverables:**
- `validate` is implemented. Its stub annotation is removed and `make docs`
  is run.
- An `internal/validate` package: `Violation{Rule, Severity, Message,
  Entity, Path, Line}`, sorting, the text report (D9) and the exit code.
  Loading collects every problem instead of stopping at the first (D2):
  - every entity file that fails to parse;
  - every duplicate ID, with both files;
  - every unknown type;
  - every schema file problem.

  A schema problem that leaves the graph unusable skips the rules, with a
  report line saying so. `export` keeps its current behaviour and messages.
- `--path` and `--out` (D11) work.
- The clean example's report is checked in as `testdata/validate/clean.txt`.
  At this stage it holds only the summary line.

**Check it yourself:** `prov validate` → `0 errors, 0 warnings`, exit 0.
Break two entities' frontmatter and give a third a duplicate ID →
`prov validate` lists all three with file and line, exit 1.
`prov validate --out v/report.txt` writes the same report there.
`prov validate --format xml` → exit 2.

### E2.3 Schema conformance (built-in)

**Deliverables:** the built-in checks on schema and entity files (D3), each
with its own rule ID:
- `schema/unknown-key`: a schema key the DSL doesn't have, `default:`
  included (D1).
- `schema/unknown-field`: a frontmatter key the type doesn't declare.
- `schema/invalid-value`: the model's existing *Invalid* values, such as
  "not a date".
- `schema/enum-value`: a value its enum doesn't list, with the allowed
  values.
- `schema/required`: `required: true` not set.
- `schema/id-format`: an ID that isn't `<id_prefix>-NNNN` for its type
  (REQ-0013).
- `schema/calculated-set`: a calculated field written in the file.
- `schema/list-row`: a list row with an unknown sub-field.
- Warnings: `schema/unused-enum`, `schema/unused-record`,
  `schema/unused-type` (no entities and no link field targeting it).

**Example-repo PR:** none needed; the example is conformant, which the
clean report proves.

**Check it yourself:** in the example:
- add `colour: red` to REQ-0001 → `REQ/REQ-0001.md:<line>: error
  [schema/unknown-field] …`;
- set its `status: aproved` → `[schema/enum-value]` listing the allowed
  values;
- delete its `title:` → `[schema/required]`;
- add `default: draft` back to a schema field → `[schema/unknown-key]`;
- add `schema/enums/Unused.yaml` → `warning [schema/unused-enum]`, exit 0.

Each other step exits 1.

### E2.4 Content and links (built-in)

**Deliverables:** `validate` reports, per file and line, everything that
makes `export website` exit 2, so passing the gate means the site can be
built, plus link integrity and template clutter (D3):
- `content/query`: a query block that can't be run.
- `content/caption`: a misplaced or malformed caption, or a duplicate
  caption ID in a document.
- `content/image`: a missing image, a URL, or a path outside the repository.
- `content/embed-cycle`: an entity that embeds itself.
- `content/template`: a template that doesn't parse, a field name collision,
  or a query naming a template that doesn't exist.
- `content/unrendered-block`: a block in a language this version renders
  only as source (`mermaid`, `drawio`, while E1.13 is deferred; DES-0036),
  so a diagram is never published as its source text.
- `links/unresolved`: a link field value, `[[ID]]`, `[[ID|…]]`,
  `[[ID#field]]` or `![[ID]]` naming no entity, including inside query
  results.
- `links/target-type`: a link whose target's type isn't in the field's
  `target:` list.
- `links/unknown-field`: `[[ID#field]]` naming a field the target's type
  lacks.
- Warnings: `content/template-name` (a type template naming no declared
  type), `content/unused-template` (a named template no query block
  chooses), `content/unknown-override` (a `_`-prefixed template that is no
  site override).

The checks reuse the export's own code paths (the dependency walk and
template parsing), not a second implementation. Every problem is reported,
not just the first; export stays fail-fast.

**Check it yourself:** in DOC-0001:
- change a query operator to `"="`,
- point an image at `../assets/missing.png`, and
- change a `[[REQ-0002]]` to `[[REQ-0999]]`, and
- add a `mermaid` block.

`prov validate` lists all four with their lines, and `prov export website`
still stops at the first. Set REQ-0001's `implements: [REQ-0002]` →
`[links/target-type]` (a Requirement isn't a UserNeed).

### E2.5 Grammar: sub-queries, `value_of`, `missing`, `not_in`

**Deliverables:** the core of D5 in `internal/query`, for query blocks and
`--scope` files alike:
- `where:` on a list field (each row) and a link field (each linked entity,
  forward or incoming facet), nested to any depth; `^name` for an
  enclosing entity's field.
- `value_of` in place of `value: {field: …}`.
- `missing` and `not_in`.
- `from: any`, every entity type (D5).
- `{list, subfield}`, `{via, field}` and the implicit same-row rule
  (`condition.go`'s "tests on the same list within one all-of group read
  the same row") removed. Nested `any_of` allowed everywhere.
- Every match carries what matched it: the entity, and the row or link
  value with its line, ready for D8.

**Example-repo PR:**
- The existing query blocks that use the old forms are rewritten.
- A new review document, DOC-0003 *Design review checklist*, with one query
  block per check the example's rules make, each expected to show no
  results today. This task adds the ones the grammar can now express:
  calibration not current (per row), evidence of a stale protocol version
  (across `tests`), a Risk that needs a risk-benefit analysis, a change
  type outside the approved set, a requirement implementing a deprecated
  need, and a superseded requirement not deprecated.
- Bump the pin and the golden site.

**Check it yourself:**
- Move one equipment row's `calibration_due_date` before `execution_date`
  in EVD-0001 → `prov export website` shows that evidence in DOC-0003's
  calibration table.
- Set EVD-0002's `protocol_version` below VER-0002's `current_version` → it
  appears in the stale-evidence table.

### E2.6 Grammar: `aggregation` and sub-queries on `from`

**Deliverables:**
- `aggregation: {type: count|sum|min|max|avg, field: …}` on a list or link
  sub-query, sharing the calculated-field aggregates and their blank
  semantics (DES-0012).
- `{from: <types>, where: …}`: some entity of those types (or `any`)
  matches, with `^` reading the entity being tested; aggregation counts
  them. *Revised 2026-10-15 (Matt): replaces `duplicated`.* Duplicate
  titles are another requirement with `title` equal to `^title` and a
  different `id`.

**Example-repo PR:** DOC-0003 gains unverified requirements (`count` of
`verified_by` below 1), protocols verifying no requirement, and duplicate
requirement titles. Bump the pin.

**Check it yourself:**
- Remove VER-0002's `verifies:` → the protocol and the requirement it
  verified both appear in DOC-0003.
- Give REQ-0003 REQ-0002's title → both appear in the duplicates table.

### E2.7 Grammar: transitive links and `code_blocks`

**Deliverables:**
- `transitive: true` on a link sub-query: the link followed to any depth,
  terminating on cycles (REQ-0040).
- `code_blocks`: a derived list on every entity, `language` (`none` for a
  bare fence) and the block's line, from the same Markdown walk export uses.

**Example-repo PR:** DOC-0003 gains decomposition cycles and blocks in a
language the project doesn't use. Bump the pin.

**Check it yourself:**
- Set REQ-0002's `parent_requirement: REQ-0003` (REQ-0003 already refines
  REQ-0002) → both appear in the cycles table.
- Add a `python` block to DES-0001 → it appears in the block-language table.

### E2.8 Rule files

**Deliverables:**
- Discovery and checking of `rules/*.yaml` (D4, D6): the file name is the
  ID, `severity` is `error` or `warning` (REQ-0037), `message`, `from` and
  `where` parsed by the same code as a query block, against the schema.
  Problems are `rules/…` violations at the rule file's line; a broken rule
  file skips only itself.
- Evaluation: every match is a violation, placed per D8.
- The clean report is unchanged: the example's rules find nothing.

**Check it yourself:** every break from E2.5–E2.7, now through the gate:
- Remove RSK-0001's `risk_benefit_analysis` → `error
  [risk-benefit-required]` at its `id:` line.
- Move one equipment row's `calibration_due_date` before `execution_date`
  → `[equipment-calibration-current]` at that row.
- Remove VER-0002's `verifies:` → `[protocol-verifies-requirement]` on
  VER-0002 and `warning [requirement-verified]` on the requirement. Exit 1,
  because one of the two is an error.
- Set REQ-0002's `parent_requirement: REQ-0003` → a cycle on both.
- Set a rule's `severity: fatal` → `rules/requirement-verified.yaml:<line>:
  error [rules/severity] …`.
- Add `id: requirement-verified` to that file → `[rules/unknown-key]`.

### E2.9 Report formats

**Deliverables:** `--format json|junit|sarif` per D9.
- Golden files for each format, from the clean example and from one broken
  example.
- The SARIF output is checked against the 2.1.0 JSON schema in a unit
  test. The schema is checked in, so the test needs no network.
- The JUnit output is checked against the XSD that GitHub's and GitLab's
  test reporters accept.

**Check it yourself:** break two entities, then
`prov validate --format sarif --out v.sarif` and upload it with
`gh api … code-scanning/sarifs`, or open it in the SARIF viewer. Both
violations appear at their lines.

### E2.10 Report templates

**Deliverables:** `validate --output <name>` per D10 and D11: the template data,
`html/template` or `text/template` by name, a report template that doesn't
parse or names a missing field reported as `content/template`, and
`templates/reports/` excluded from the unused-template warning. `--output`
replaces E2.9's `--format` and `--out`, so one run writes every report.

**Example-repo PR:** two report templates: `pr-summary.md` (Markdown, for a
pull-request comment) and `validation.html` (a page listing every rule,
passed or not, with its violations). Bump the pin.

**Check it yourself:**
`prov export website && prov validate --output
validation.html=_site/validation.html` → open it beside the site: every rule
listed as passed. Break VER-0002's `verifies:` and rerun → the two
violations, linked to their entities; exit 1. `prov validate --output text
--output sarif=v.sarif --output pr-summary.md=summary.md` writes all three
from one run.

### E2.11 Epic close-out: gate in CI, docs, release

**Deliverables:**
- **Website:** the `validate` reference page gets the built-in checks, the
  rule file format with the example's rules as worked examples (one per
  former rule type), the report formats and report templates, and how to
  require the check on GitHub and GitLab. That includes branch protection
  on `schema/` and `rules/` for stricter review (REQ-0034).
- **Release:** `v0.2.0-alpha`, published with E1.14's workflow.
- **Example-repo PR:** the *Validate* workflow (added in E2.10, built
  from source) downloads the pinned release binary instead and checks it
  against `SHA256SUMS`. It runs `validate --output text --output sarif=…
  --output pr-summary.md="$GITHUB_STEP_SUMMARY"`, one run for the log,
  code scanning and the run's summary. This is the thin wrapper
  (REQ-0060), with no host API beyond uploading the report. It becomes a
  required check.
- **DDF PR:** the same gate on `provenance-ddf`, whose own rules then run on
  every change. Any violations this finds are fixed or listed in the PR.
  (*Decided 2026-10-25:* they are listed, and the gate is not required.
  All 175 come from the DDF's own assurance rules, since only 11 of its 135
  requirements have an assurance activity and none has a record. Writing
  that assurance is later work; until then the check shows red.)
- **Website:** the built-in checks are generated into the `validate`
  reference page by `tools/gendocs`, from the same list the reports use.

**Order:** close-out PRs into the provenance and website epics; their
epics merge into `main`; tag `v0.2.0-alpha`, whose release is the first one
published (the `v0.1.0-alpha` tag predates the release workflow); then the
example and DDF PRs pin that release and their epics merge; then the
example's Validate check is made required on `main`.

**Check it yourself:** open a pull request on `provenance-example` that
deletes VER-0002's `verifies:` → the check fails and shows the violation
on the changed file. Revert → it passes.

## Epic 3 — Architecture groundwork

> **Status: closed 2026-10-28.** Decisions G1–G6 agreed with Matt
> 2026-10-25 (plan PR #49); G7 and G8 built in E3.4 and E3.5. No release
> of its own: it ships with the next epic's.

**Goal:** loading, validation and history stop assuming that an entity is
a Markdown file, so the CSV-backed types epic, and every command after it
(`fmt`, `report`, `diff`, `rename`, the editor), add a source of entities
instead of patching each layer. The query layer already copes: the typed
model, the Datalog facts and the template data treat a row like anything
else. What doesn't, checked against the code at the end of Epic 2:

- **Two loading pipelines.** `export` loads in `cli/export.go` (discover,
  schema, model, graph, stopping at the first problem); `validate.Run`
  loads again its own way (`entity.Scan`, `schema.Read`, its own
  unknown-type pass, then `model.Build` and the graph, collecting every
  problem). Discovery runs before the schema in both, so a type the
  schema backs with a file can't be found. `history` walks the files a
  third time (`contentFiles`) for the dirty check, and re-parses every
  commit's `.md` blobs to learn which types it touched (`changes`).
- **Values and positions come from YAML nodes.** `model.Build` decodes
  every value from the frontmatter's `yaml.Node`s by their YAML tags
  (`model.value`), and line numbers come from the same nodes:
  `entity.IDLine`, `model.TextFileLine`, validate's conformance checks
  (`validate/schema.go`), its unknown-type check. A row has no nodes.
- **A path stands for an entity.** `validate` finds the entity of an
  export problem by its path (`byPath` in `validate.go`); page inputs
  and `history.Inputs` are paths and types; a commit records paths. Every
  row of a CSV shares one path.

Rule files, query blocks and the schema are YAML whatever the entity
source, so their YAML positions stay as they are.

**Standing acceptance for every E3 task:** output doesn't change. The
golden site, `testdata/validate/*` and every acceptance step pass as they
are, with no example-repo change and no pin bump. Each task adds unit
tests, including through the test source (G6), and redraws the DDF's
architecture diagrams (DES-0050 packages, DES-0051 loading pipeline,
from `tools/diagrams.py`) where it changes what they show.

**Decisions (for Matt):**

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| G1 | How problems are reported | **The loader collects every problem, as `validate` does today; `export` reports the first,** in today's order and wording. | One pipeline. Export's messages are what users and the acceptance script see, so they must not move. |
| G2 | Where it lives | **A package `internal/load`.** `load.Repo(root)` returns the repository, schema, typed entities, graph and the problems, each named by the built-in check it is reported under, with its path, line and entity (*revised 2026-10-25: not a closed list of kinds that `validate` maps, so a new problem needs no change elsewhere*). `export.Input` is built from the result. | Callers stop sequencing packages themselves, and the CLI shrinks to flags and output. |
| G3 | What a source is | **An interface the loader runs after the schema:** it lists the files it reads (the content files for the dirty check), loads them into entities with problems, and parses one file's bytes (for a commit's blobs). The first is the Markdown walker, which ignores the schema and still runs when the schema is broken, so load errors keep being reported then. | A CSV source finds its files from the schema, so the schema has to come first. One place answers "is this file content?" and "what entities does it hold?". |
| G4 | Who decodes values and positions | **The source.** Each entity carries a record, an interface with its value for a field and the position of the entity, a field, a list row or a cell. The Markdown record keeps the YAML nodes (which `fmt` needs) and the YAML-tag typing that `model.value` does today; a CSV record would type a cell by its field (C5). `model.Build` and validate's conformance checks use only the interface, and the shared typing rules (date form, enum values, link IDs) stay in `model`. | The alternative, every source producing YAML nodes, would make a CSV cell pretend to be YAML: its tags would be guesses, and conformance would report YAML problems for a file that isn't YAML. |
| G5 | What history records | **Each commit records the entity IDs it changed beside its paths,** found by parsing both sides of each changed file through its source and comparing entities by ID. `history.Inputs` gains `Entities`; a page's inputs name the entities it shows, and paths only for files that aren't entities (schema, templates, assets, `.component`). An export problem and a violation carry their entity directly. A file moved without changing still counts as changed, as today. | For a Markdown file an entity and its path change together, so output doesn't change; a CSV dump re-exported every month then changes only the rows that differ (C7). Whether a move is a change is the CSV epic's to revisit with DES-0023. |
| G6 | How the seam is proved | **A test-only second source** that builds entities from a Go table, with positions of its own, run through the loader, `validate`, `export` and history in unit tests. No CSV code in this epic. | Shows the layers no longer assume Markdown before the CSV epic depends on it, without designing CSV ahead of its decisions. |
| G7 | Who reads history (*proposed 2026-10-25; built in E3.4 on Matt's go-ahead*) | **`load`, after the sources, when first asked:** `Result.History()` reads the entity-level log (G5), the dirty state and the content hash once, and everything that stamps output uses it, so `cli` stops opening git itself (`gitContext` for export, `stamps` for validate's reports). A shallow clone is an error, exit 2, when something needs commits the clone cut off; today export on a shallow clone stops with `export: object not found`, which doesn't say why. The graph gets no history facts yet: what a rule can ask of history is the History-in-rules epic's (below). | REQ-0051 and REQ-0115 already ask for rules over history, and REQ-0039 lets a rule depend only on the entity graph, so history has to reach the graph, and that has to go through the loader, which alone knows the sources that parse a commit's files. Reading it only when asked keeps `validate` at the gate, which checks out one commit, working until a rule needs history. |
| G8 | Problems and checks after loading (*agreed 2026-10-25*, from the DES-0050 diagram) | **One problem type, and the exporter's check through its interface.** `website.Problem` becomes `load.Problem` with its entity, so `validate.go`'s `byPath` goes. `Check` joins the `export.Exporter` interface and `validate` runs it on every registered exporter, not on `website.New()`. An exporter always collects its problems and `export` stops at the first, as with loading (G1), so the `check == nil` branches in `website.run` go. The graph is built only by `load` (`Input.Graph` is required). What templates see of an entity (`EntityData`, `UnresolvedEntity`, `ReportFuncs`) moves out of `export/website` into a package both the site and validate's reports import. The Markdown parse that finds a text value's embeds, query blocks, images and citations comes through the record (G4), so `query` stops importing `markdown` and `assets`. | `validate` imports the website exporter four ways, so a second exporter (PDF) would not be checked at the gate, and report templates depend on the site's package. The dependency walk assuming every text value is Markdown would be wrong for a CSV cell, which renders without wikilinks or embeds (C3). |

Not in this epic: the page pipeline (the first task of Section and item
references) and one Datalog program for derived values (the first task
of Query fields), written in those epics; stamps in the golden site that
change with every pin bump; replacing `validate`'s format `switch` with a
table.

**Order:** the loader first (E3.1), since the other tasks change what it
calls; then sources (E3.2), then values and positions (E3.3), then
history (E3.4), which needs both, then problems and checks (E3.5), which
needs E3.4's entity on every problem.

### E3.1 One loader

**Deliverables:**
- `internal/load` per G1–G2: repository, schema, entities, model, graph,
  collecting every problem as `validate` does now.
- `export` (`cli/export.go`'s `load`) and `validate.Run` use it. `validate`
  reports each problem under its check; the website check (`Check`)
  receives the loaded input as it does now.
- `load` has unit tests for each problem and for its order.

**Check it yourself:** `make ci` passes with no golden or acceptance
change. `git grep -n 'entity.Discover\|entity.Scan\|schema.Load\|schema.Read' internal/cli internal/validate`
→ nothing.

### E3.2 Sources and content files

**Deliverables:**
- The `Source` interface per G3, and the Markdown source: today's walker,
  moved behind it.
- The Markdown source returns `load.Problem`s, each with its check,
  message and the error export reports, so `entity.Scanned`'s `Problems`
  (an `[]error` of two concrete types) and `Partial` go, with the type
  switch in `load` that tells them apart.
- The schema loads before sources; the Markdown source runs with a broken
  schema too.
- The dirty check lists content files through the loader (the sources'
  files, `.component` and the configuration folders), replacing
  `history.contentFiles`. A commit's types come from parsing its blobs
  through the source of each path, replacing the `.md` test in
  `changes`.
- The test source (G6), with tests that its entities load, are selected
  by queries and rules, and are listed as content.

**Check it yourself:** `make ci` passes unchanged. `go test ./internal/load
-run Source -v` → the test source's entities load beside Markdown ones.
In the example checkout, edit a schema file → `export` marks pages
`-dirty`, as before.

### E3.3 Values and positions from the source

**Deliverables:**
- The record interface per G4. `entity.Entity` keeps ID, type and path,
  and its record; `Front`, `Body` and `BodyLine` move into the Markdown
  record.
- `model.Build` decodes values through the record; `model.TextFileLine`,
  `entity.IDLine` and validate's conformance and unknown-type checks use
  its positions.
- `git grep yamlnode` outside the Markdown source, the schema, rule files
  and query blocks → nothing.
- The record parses a text value for what it refers to (G8), and the
  dependency walk uses that: `query` no longer imports `markdown` or
  `assets`. The test source's text values refer to nothing.
- Unit tests: every conformance problem in `testdata/violations` is placed
  as before, and the test source's problems are placed at its own
  positions.

**Check it yourself:** `make ci` passes unchanged: every violation keeps
its line. `go test ./internal/validate -run TestSource -v` → a test-source
entity with a wrong value is reported at its record's position.

### E3.4 Entity-level history

**Deliverables:**
- History per G5: each commit's changed entity IDs, `Inputs.Entities`, and
  page inputs naming entities.
- If G7 is agreed: `Result.History()`; export's stamps and validate's
  report stamps come from it, and `gitContext` and `stamps` leave `cli`.
  A shallow clone fails with exit 2 when history it cut off is needed,
  naming `fetch-depth: 0`.
- DES-0023 says a page's inputs are entities and files, if its wording
  needs it (a clarification: last-changed commits don't change).
- Unit tests on an in-memory git history: a file holding two test-source
  entities, where a commit changing one changes only that entity's
  last-changed commit.

**Check it yourself:** `make ci` passes unchanged: every page keeps its
last-changed commit and revision history. `go test ./internal/history -run
Entities -v` → only the edited entity's last-changed commit moves.
`git clone --depth 1 file://$PWD/.cache/example /tmp/shallow && cd /tmp/shallow && provenance export website`
→ exit 2, naming `fetch-depth: 0`.

### E3.5 Problems and checks

**Deliverables:**
- Per G8: one problem type, with its entity, and `byPath` gone; `Check`
  on the `export.Exporter` interface, run by `validate` on every
  registered exporter; the website exporter always collecting, and its
  graph fallback gone; template data and functions in their own package.
- Unit tests: an exporter registered in a test is checked by `validate`;
  a test-source entity's export problem names the entity.

**Check it yourself:** `make ci` passes unchanged.
`go list -deps ./internal/validate | grep export/website` → nothing.

### E3.6 Epic close-out

**Deliverables:** `CLAUDE.md`'s *Where things are* lists `internal/load`
and the sources; the CSV-backed types epic is revised against what
landed (its tasks 3 and 6 build on E3.2–E3.5); DES-0050 and DES-0051
match the code. No release of its own: it
ships with the next epic's.

**Check it yourself:** read the CSV epic's rough shape; each task names
the groundwork it builds on.

## Epic 4 — `fmt`

> **Status: closed 2026-11-01.** Decisions F1–F9 agreed 2026-10-29 and
> written into DES-0038 (E4.1); E4.2–E4.5 built together in one PR per
> repository, at Matt's request. The release is deferred to Epic 5's
> close-out (Matt, 2026-11-01).

**Goal:** every entity file has one canonical serialization, so edits to
different fields merge cleanly (REQ-0103), the editor (DES-0037) has a
form to save in (REQ-0098), and a merge gate can fail a file that isn't
in it (REQ-0104). DES-0038 says only "stable key order, one field per line,
blocks never reflowed"; this epic settles the rest and writes it back.

What the content looks like today, across the example and the DDF (306
entity files): 206 write link lists inline (`implements: [USR-0001]`), 6
have list rows in block style, 8 have block text (6 folded `>`, 2 literal
`|`), 17 quote a scalar, none have comments, none have CRLF. Keys are
mostly in schema order already. Epic 3 left the Markdown record holding the
frontmatter's YAML nodes for this (G4).

**Standing acceptance for every E4 task:** `make ci` passes; formatting a
file changes no value, except F4's folded text, and formatting twice
changes nothing.

**Decisions (agreed 2026-10-29):**

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| F1 | What `fmt` rewrites | **The frontmatter of Markdown entity files.** The body's bytes are kept, except that the file gets LF line endings and exactly one final newline. Schema, rule and template files are not formatted, and rows of a CSV never are (C3). A canonical Markdown body is the editor epic's, after its round-trip spike (DES-0037). | The frontmatter is where merges conflict today, and its form is ours to define. Reformatting prose would be "reflowing blocks", which DES-0038 rules out, and Markdown's canonical form depends on what the editor can round-trip. |
| F2 | Key order | **`id`, `type`, then the type's fields in schema order.** A key the schema doesn't declare (a validate error) is kept after them, in the order written: `fmt` never drops a value or a comment; a comment moves with its key. | Schema order is the order the site shows fields in, and what most files already use, so the first `fmt` run is a small diff. |
| F3 | Layout | **One field per line, two-space indents. Lists in block style, one `- ` per item:** links, items and rows alike, a row's sub-fields in schema order, one per line. **Empty fields are left out:** a declared field or row sub-field with no value, an empty list or an empty string is removed; a key the schema doesn't declare is kept, empty or not. (*Revised 2026-10-29: was inline lists, `[A, B]`, and empty keys kept.*) | A list edited at different places merges, and a diff shows the one link added or removed; inline, any two edits to one list conflict. An omitted field is blank everywhere it is read (DES-0010), so removing an empty one changes nothing but the file's length. |
| F4 | Text with line breaks | **A value with line breaks is a literal block (`\|`, or `\|-` without a final newline), its lines as written; one without is on one line.** `fmt` never chooses where a line breaks. A folded `>` value in a `text` field becomes a literal block keeping the author's line breaks: the value changes (the breaks were spaces), and so does the HTML (a newline inside the paragraph where there was a space), but a browser shows the paragraph the same: a line break inside a Markdown paragraph is a soft break. In a `string` field, a folded value is written on one line. | A folded block is the only YAML form that reflows, and choosing its breaks is reflowing. Literal blocks merge line by line. 8 files today. |
| F5 | Scalars | **Plain, unless YAML would read a different value:** then double-quoted (`"yes"` in a string field, `"#3"`). Dates plain (`2026-10-28`); booleans `true` and `false`; numbers in their shortest decimal form (`2.5`, `1000`). | One way to write each value, and no quotes where none are needed. |
| F6 | Safety | **`fmt` re-reads every file it would write, through the same source, and writes nothing unless every value is unchanged** (a removed empty field read as blank, F4's text values compared as they render) **and formatting again changes nothing.** F4's text values are compared with each line break inside a paragraph read as a space. A file that fails this is an error, exit 2, naming the file and field. | A formatter that silently changes a design record's content would be worse than none. |
| F7 | The gate | **A built-in validate check, `content/format` (warning),** so a non-canonical file shows in the text report, SARIF and report templates like any other violation, and validate still exits 0 for it; validate always checks every file. `fmt --all --check` runs the same check alone and exits 1. **The repository chooses its gate:** validate alone reports formatting without blocking a merge; adding a `fmt --all --check` step blocks it. | Formatting is how a record is written, not what it says, so it shouldn't stop a merge unless the team wants it to. Both reports come from one check, so they never disagree. REQ-0104 is met by the `fmt --all --check` step. |
| F8 | Files `fmt` can't read | **Skipped and reported, exit 1, the rest formatted.** A file whose frontmatter doesn't parse, or whose type isn't declared, can't be put in schema order; validate already reports it. | Formatting the readable files shouldn't wait on a broken one. |
| F9 | Which files | **Only the entity files changed since `HEAD`** (staged, unstaged or untracked), within the paths given; a deleted file is skipped and a renamed one counts at its new path. **`--all` formats every entity file** under the paths. `--check` takes the same set, so `fmt --check` suits a pre-commit hook and `fmt --all --check` the merge gate. Whole files are formatted, not changed lines. | A file nobody touched shouldn't change by accident: a rewrite shows in that entity's history (E3.4) as an edit by whoever ran `fmt`. Rewriting every file, after a schema reorders a type's fields (F2) or a release changes the canonical form, is a deliberate `fmt --all` in a commit of its own. |

**Order:** the design first (E4.1), then the formatter as a function of a
record (E4.2), then the command (E4.3), then the gate, with the example
and the DDF formatted before the check turns on (E4.4).

### E4.1 Canonical form

**Deliverables:**
- DES-0038 rewritten with F1–F9 as decided, with an example file before
  and after, marked DECIDED with the date.
- REQ-0104 reworded so the gate is the repository's choice (F7):
  `fmt --all --check` fails a non-canonical file, validate warns.

**Check it yourself:** read DES-0038 in the DDF's export.

### E4.2 The formatter

**Deliverables:**
- The Markdown record formats itself against its type
  (`entity.Markdown`), F1–F5, as a pure function from file bytes and
  schema to file bytes.
- F6's checks: the formatted file re-read through the source, every value
  compared with the original's (F4's text values with soft breaks read
  as spaces), and formatting it again changes nothing.
- Unit tests: one table case per rule in F1–F5, comments moving with
  their key, and unknown keys kept. Acceptance: every entity file of the
  example formatted with no value changed but F4's.

**Check it yourself:** `go test ./internal/entity -run Format -v`.

*As built:* F1–F5 are `entity.Format` (`Markdown.Format`), which reads
each value through `entity.written`, as the model does. F6 is
`canon.Format`: a file already canonical is returned as it is; any other
is re-read through `entity.ParseFile` and `model.Build`, every typed value
compared (`model.Value.Blank` for removed empty fields), no comment lost,
and formatted again. Validate's check and `fmt` both call it on the
entities load has already parsed. `fmt` uses `load.Read`, which stops
before typing and the graph, and only `History.Dirty`; HEAD's content
hash is read only when asked for. On the DDF, `fmt --all --check` takes
30 ms and validate 200 ms (from 106 ms and 277 ms before review).

### E4.3 `provenance fmt`

**Deliverables:**
- `fmt [path...]` formats the Markdown entity files under each path
  (default the whole repository) that are changed since `HEAD`, or all
  of them with `--all` (F9), writing only files that change, and prints
  each one it rewrote. `--check` writes nothing and lists each file not
  in canonical form, exit 1. F8 for files it can't read.
- Which files are changed comes from `internal/history`'s dirty state,
  not a second status walk.
- The `notImplementedYet` annotation goes; `make docs` regenerates the
  CLI reference in `provenance-website`.
- Acceptance: a scrambled copy of an example file is restored byte for
  byte; `--check` lists it, exit 1; a scrambled file committed is left
  alone by `fmt` and `fmt --check`, and listed by `fmt --all --check`;
  `fmt --all` on the example as it is (formatted in E4.4) changes
  nothing.

**Check it yourself:** in the example checkout, reorder REQ-0001's keys,
`provenance fmt --check` → it is listed, exit 1; `provenance fmt` →
`git diff` is empty. Reorder them again and commit:
`provenance fmt --check` → exit 0, nothing listed;
`provenance fmt --all --check` → it is listed, exit 1.

### E4.4 The gate

**Deliverables:**
- `content/format` in validate (F7), a warning, with its case in
  `testdata/violations`.
- The example repository formatted (its own PR, then `make bump-example`)
  and the DDF formatted, both before the check is on, so neither
  validate report gains a warning.
- A `provenance fmt --all --check` step in the example's and the DDF's
  Validate workflows, after `validate`, so both gates block a
  non-canonical file (F7's blocking option, exercised end to end).
- The golden site and `testdata/validate/*` unchanged but for the stamps
  the pin bump moves.

**Check it yourself:** `make ci` passes; in the example checkout, reorder
a key → `provenance validate` reports `warning [content/format]` at
that file, exit 0; `provenance fmt --all --check` lists it, exit 1. A
PR to the example that reorders a key fails its Validate workflow at the
`fmt` step.

### E4.5 Epic close-out

**Deliverables:** a "Formatting" concept page on the website (what
canonical means, changed files by default and `--all`, `fmt --all --check`
at the gate, F4's text rule); the epic merged into
`main` in each repository; release `v0.3.0-alpha`, which also carries
Epic 3.

**Check it yourself:** the release's `SHA256SUMS` verifies; the
downloaded binary's `fmt --all --check` passes on the example.

*Deferred:* the release moved to E5.5 (Matt, 2026-11-01). Until it is
out, the example's and the DDF's Validate workflows run `v0.2.0-alpha`,
whose `fmt` is a stub, so their `fmt --all --check` step fails.

## Epic 5 — `init`

> **Status: closed 2026-11-01**, released as `v0.4.0-alpha`. Decisions
> I1–I10 agreed 2026-11-01 (I7 revised to run `git init`) and written into
> DES-0052; E5.1–E5.5 built together in one PR per repository, at Matt's
> request.

**Goal:** a team starts a design history file with one command.
`provenance init` writes a medical-device starter (REQ-0003, REQ-0004):
the types REQ-0004 lists, each field's help citing its clause (REQ-0005),
the rules a design review checks, and a small worked trace to copy. A
fresh `init` passes `validate` with no errors or warnings, exports, and
is in canonical form.

What exists: the `init [path] --template` stub (DES-0019); the example's
schema (16 types, 89 fields, 22 of them with help, 4 citing a clause);
its 12 rules; and the DDF's paraphrased clauses of 21 CFR 820, ISO 13485
and 21 CFR 11 (`CLS/`). Nothing in the design says what a starter holds
or how `init` behaves.

**Standing acceptance for every E5 task:** `make ci` passes; a fresh
`init` validates with `0 errors, 0 warnings`, exports, and passes
`fmt --all --check`.

**Decisions (agreed 2026-11-01):**

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| I1 | Where starters live | **`starters/<name>/` in this repository, embedded in the binary (`go:embed`).** One, `medical-device`, the default. `--template` names a built-in starter; an unknown name exits 2 listing them. Starters from plugins come with REQ-0070's plugin epic. | The binary's hash then covers the starter it writes, so a validated binary scaffolds a known project (USR-0011). |
| I2 | Types | **REQ-0004's: UserNeed, Requirement, Design, Risk, VerificationProtocol, VerificationEvidence, ValidationEvidence, ChangeRequest; plus Reference (DES-0047) and Document** (plans and matrices built from query blocks). Not the example's device-specific types (BuildStandard, Component, TestEquipment, Definition, Severity/OccurrenceLevel). Risk scores severity and probability as numbers 1–5, with a calculated `risk_index`. | REQ-0004's list, plus the two types every DHF uses for citing and assembling. The example's other types are NeuroPulse's own choices, which a team adds when it needs them (REQ-0003: a starter is theirs to change). |
| I3 | Clause citations (REQ-0005) | **Every field's `help` ends with its clause, e.g. `(ISO 13485:2016 §7.3.3; 21 CFR 820.10)`**: ISO 13485 for design control, ISO 14971:2019 for risk, the QMSR's 21 CFR 820 where it adds to 13485. A unit test fails a starter field without one. | REQ-0005 says each field; a test keeps it so as the starter changes. Citing 13485 first follows the QMSR, which incorporates it. |
| I4 | Worked content | **One small trace, every entity `draft` and titled "Example: …":** USR-0001 → REQ-0001 → DES-0001, verified by VER-0001 with evidence EVD-0001, validated by VAL-0001, with RSK-0001 mitigated by REQ-0001, and DOC-0001, a design and development plan whose query blocks list each type (a live trace matrix). | With no entities, `schema/unused-type` warns once per type, so a fresh `init` couldn't validate clean; and a worked trace shows how links are written better than a README. |
| I5 | Rules | **The example's rules that hold for any device:** `requirement-verified` (warning), `protocol-verifies-requirement`, `risk-benefit-required`, `no-requirement-decomposition-cycles`, `superseded-entities-deprecated`, `no-implements-deprecated-need`, `requirement-title-unique` (warning). Not its equipment-calibration or build rules. | Each is a design-review check every team makes; the others depend on the example's own types. |
| I6 | Templates | **None for pages: the built-in templates render every type (REQ-0078).** Only `templates/reports/pr-summary.md.tmpl`, for I9's workflow. | A team's look is its own; the built-ins already render a usable site, and fewer files make a starter easier to own. |
| I7 | Where `init` writes | **`init [path]`, default the current folder, created if missing. It writes nothing if any file the starter holds already exists there, or if the folder is inside a Provenance repository** (a `.component` in it or above), listing what is in the way, exit 2. No `--force`. **It runs `git init` when the folder isn't already inside a git repository, and never commits**; it prints the next steps, the first commit among them. (*Revised 2026-11-01: was no `git init`.*) | Never overwriting is the only safe default for files that become controlled records. A new project starts as a repository, as every other command expects; but the first commit carries its author's identity and may need signing, so it stays a deliberate step, and a folder already in a repository (a fresh clone) is left as it is. |
| I8 | `.component` | **`--code` and `--name`, defaulting to the folder's name** (code: its letters and digits, upper-case, at most 8; name: as written). Validated as `repo` reads them. | `.component` is set once at creation (its own comment); defaults let `init` run with no flags. |
| I9 | CI gate | **`.github/workflows/validate.yml`, the example's gate (`validate`, then `fmt --all --check`), pinned to the running binary's version** with `PROVENANCE_SHA256` left as a marked placeholder, so the check fails, saying what to set, until a team pins the hash from that release's `SHA256SUMS`. A development build writes no workflow. | A gate that runs from the first commit, and that pins by hash (REQ-0060) rather than trusting a download. A binary can't know the hash of another platform's build. |
| I10 | Determinism | **Same version and flags → byte-identical files.** No dates or anything from the clock in the starter; every file in canonical form. | Rule 6, and so `init`'s acceptance can compare against a golden starter. |

**Order:** the design first (E5.1), then the starter as files (E5.2),
then the command that writes it (E5.3), then the documentation that
starts from it (E5.4), then the release that ships it (E5.5).

### E5.1 Starter design

**Deliverables:**
- A new DES, *Starter templates and init*, with I1–I10 as decided,
  marked DECIDED with the date; DES-0019's `init` row names its flags.
- REQ-0005 clarified with I3's citation form, if Matt agrees.

**Check it yourself:** read the new DES in the DDF's export.

### E5.2 The medical-device starter

**Deliverables:**
- `starters/medical-device/`: I2's schema, I3's help on every field,
  I4's worked trace, I5's rules, I6's report template, a `.component`
  and README to be filled by `init`, and I9's workflow template.
- `starters.go` embedding it, with its file list.
- Unit tests: the starter loads and validates with `0 errors,
  0 warnings`; it exports; `fmt --all --check` passes; every field's help
  cites a clause; REQ-0004's types are all declared.

**Check it yourself:** `go test ./starters -v`.

### E5.3 `provenance init`

**Deliverables:**
- `init [path] [--template] [--code] [--name]` (I7, I8), writing the
  starter and printing the next steps; the `notImplementedYet`
  annotation goes; `make docs` regenerates the CLI reference.
- Unit tests: a fresh folder (a git repository afterwards, with no
  commit); a folder already in a git repository (left as it is); an
  existing folder with unrelated files; a conflicting file (nothing
  written, exit 2); inside a Provenance repository (exit 2); an unknown
  template (exit 2, listing); `--code` and `--name`; a development build
  writes no workflow.
- Acceptance: `init` into a temporary folder, then `validate` →
  `0 errors, 0 warnings`, `export website`, and `fmt --all --check`, all
  exit 0; `init` again into it → exit 2, nothing changed; the result
  matches `testdata/starter` (`make golden-update` rewrites it).

**Check it yourself:** `provenance init /tmp/demo && cd /tmp/demo &&
provenance validate` → `0 errors, 0 warnings`.

*As built:* the starter is `starters/medical-device/` (36 files);
`starters.Files` fills `@CODE@`, `@NAME@` and `@VERSION@` in `.component`,
`README.md` and the workflow only, and leaves the workflow out unless the
binary is a release (`starters.Release`). Acceptance compares a fresh
`init` with the starter folder itself rather than a separate
`testdata/starter` copy. A repository with no commits yet now reads as
having no history (`history.ErrNoCommits`), so a fresh `init` validates
and exports before its first commit, and `fmt` takes every file there as
changed. `init` creates branch `main`, which the workflow gates.

### E5.4 Getting started from `init`

**Deliverables:** the website's *Getting started* begins with `init`
instead of cloning the example; a *Starter templates* concept page (what
the starter holds, the clause citations, adapting it, the CI gate and its
hash).

**Check it yourself:** follow *Getting started* in an empty folder.

### E5.5 Epic close-out

**Deliverables:** the epic merged into `main` in each repository; release
`v0.4.0-alpha` (`v0.3.0-alpha`, carrying Epics 3 and 4, was released
2026-11-01 from the release workflow's Run workflow); the example's and
the DDF's Validate workflows pinned to it.

**Check it yourself:** the release's `SHA256SUMS` verifies; the
downloaded binary's `init` into an empty folder validates clean.

## Epic 6 — CSV-backed entity types

> **Status: closed 2026-11-11**, released as `v0.5.0-alpha`. C1–C12
> agreed 2026-11-01 (Matt merged the plan) and written into DES-0053
> (E6.1); E6.1–E6.7 built together in one PR per repository, at Matt's
> request. What building settled is under *Settled while building*
> below. The example's and the DDF's Validate workflows are pinned to
> the release. Drafted 2026-10-11 and revised 2026-10-28 against Epic 3.
> *Revised 2026-11-01 at Matt's request:* a cell takes the same field types and value forms as
> an entity file, with no CSV-only types or type options (C5); rows can
> link out through `link` columns (C4), so `text` cells render as any
> text does (C3); a table the team keeps by hand needs no sidecar (C12).
> *Revised 2026-11-02 at Matt's request:* no sidecar and no `system:` at
> all (C9): an export date or source system is a field when a team wants
> one; every CSV file is read alike (C12), its IDs those written (C2).

**Goal:** a project can load entities from a CSV file. The schema declares
a type backed by a file and maps the file's columns to the type's fields;
each row is then an entity like any Markdown one: it has an ID, can link
and be linked to and cited, is selected by queries and rules, has a page
in the export, and counts in the content hash. The first use case: a
periodic dump of complaint records from the complaint-handling system,
which Risk entities link to so that each failure mode's occurrence rating
is justified by the complaints behind it, counted by a calculated field or
a rule.

The same mechanism serves other records kept by another system or as a
table (the *Importing data* page lists them, E6.7):

| Records | Comes from | Links |
| --- | --- | --- |
| Complaints, CAPAs, nonconformances, adverse-event reports, service records | eQMS, complaint handling, CRM | Authored entities link to them (Risk → Complaint) |
| Known anomalies (IEC 62304 §5.8.3, §9) | Issue tracker | The row links out: anomaly → Requirement |
| Verification results | CI test runner | The row links out: result → Verification Protocol |
| SOUP and SBOM components, and their vulnerabilities (FDA §524B) | Dependency and vulnerability scanners | Vulnerability → component; component → Design |
| Bill of materials, approved suppliers | PLM, ERP | Part → supplier |
| Use errors from formative studies (IEC 62366-1) | Study spreadsheet | Authored entities link to them (Risk → use error) |
| Standards register, GSPR checklist | Kept by the team (C12) | Authored entities link to the clauses |

Rows that link out need C4's `link` columns; the engineering exports
(anomalies, test results, SBOMs) change with every build, which C7 and C8
are for.

```yaml
# schema/Complaint.yaml
type: Complaint
id_prefix: CMP
source:
  csv: data/complaints.csv       # repository path
  id: complaint_no               # the column holding each row's ID
fields:
  - name: received
    type: date
    column: Date Received        # the CSV header, when it differs
  - name: product
    type: string
  - name: failure_mode
    type: string
  - name: harm_occurred
    type: boolean
  - name: summary
    type: text
```

A dump's export date, when the team wants it, is a column like any other
(C9): a `date` field, `required: true`.

A Risk then links to its complaints (`complaints: [CMP-2026-0141, …]`, a
link field targeting Complaint, reverse `cited_by_risks`), and
`COUNT(complaints)` or a rule over the facet does the rest.

A row links out through a `link` field declared as on any type (C4). An
issue tracker's anomaly list:

```yaml
# schema/Anomaly.yaml
type: Anomaly
id_prefix: BUG
source:
  csv: data/anomalies.csv
  id: Key
  separator: ";"                 # between a cell's IDs or list items (C5)
fields:
  - name: title
    type: string
    column: Summary
  - name: affects
    type: link
    target: [Requirement]
    cardinality: many
    reverse_name: anomalies
    column: Requirements
  - name: severity
    type: AnomalySeverity          # an enum, as in any schema
  - name: resolved
    type: boolean
```

```text
Key,Summary,Requirements,Severity,Resolved
BUG-1042,Alarm tone clipped at max volume,REQ-0012;REQ-0031,minor,false
```

**Why it needs its own epic:** a row is an entity without a file of its
own, so every part of the product that assumes one file per entity
(discovery, line numbers, last-changed commit, page inputs, the editor,
`fmt`, `rename`, signing) has to say what it does with a row. Epic 3 did
this for loading, validation and history: a source (E3.2), a record with
its own values and positions (E3.3), entity-level history (E3.4) and
problems that name their entity (E3.5), all proved with a test source,
`load/loadtest`, that is already a table typed by field. What is left is
the CSV source itself, the schema's `source:`, rendering a row, and the
commands after it (`fmt`, `rename`, the editor, `sign`).

**What Epics 3–5 left in place:** a `load.Source` interface the loader runs
after the schema (E3.2); records that hold their own values and positions
and answer what a text refers to (E3.3); entity-level history compared
through the source (E3.4); problems that name their entity (E3.5);
`load/loadtest`, a table-typed test source; `load.Read` for commands that
need only the files (E4); and `fmt`, which formats only records that have
a canonical form, so it already leaves rows alone (C3).

**Standing acceptance for every E6 task:** `make ci` passes; the example,
with its complaints, validates with its usual one warning and exports
with a page per complaint.

**Decisions (for Matt):**

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| C1 | Built in, or an import plugin (REQ-0070 allows import plugins) | **Built in.** The schema declares the source; there is no conversion step and no generated Markdown. Plugins remain for formats that need code (an eQMS API, XLSX). | CSV is the common denominator every system exports, and a built-in reader keeps the data's validation identity the binary's. Generating Markdown from the dump would create thousands of files no one reviews and that drift from the source. |
| C2 | Row IDs | **The `id` column's value, used as written,** and checked to be unique within the file and across the repository. The `<id_prefix>-NNNN` form (DES-0007) applies to entity files only; a CSV type still requires an `id_prefix`, and its rows' IDs must start with it and a hyphen, so a link's type is still readable. *Revised 2026-11-02: for every CSV file, now that a dump and a table kept by hand are not told apart (C9, C12).* | Complaint numbers are the identity the source system and the complaint handlers use; renumbering them would break traceability back to that system. |
| C3 | Read-only | **Rows are read-only in Provenance.** `fmt`, `rename`, the editor and `sign` never write them; a dump is replaced by the next dump, a table kept by hand (C12) is edited outside Provenance. A row can't have a Markdown body (`body: true` on a CSV type is a schema problem). **A `text` cell is a `text` value like any other:** Markdown, with wikilinks, embeds and fenced blocks resolved as in an entity file, and the CSV record answers what a text refers to by the same parse as the Markdown record (E3.3). *Revised 2026-11-01: was rendered without wikilinks, embeds or fences, so a cell couldn't link out; with C4's `link` columns rows can, and one meaning for `text` whatever the source is C5's rule. A dump whose free text happens to contain `[[` gets a broken-link problem at the row's line, like any other; the website keeps rendering every text one way, so task 5 has nothing to change there.* | The source system is the record; Provenance holds a dated copy. |
| C4 | Which way links go | **A row links out through a `link` field, declared as on any type** (`target`, `cardinality`, `reverse_name`); its cell holds one ID, or for `cardinality: many` IDs separated as C5 says. Links resolve, are checked and give their target a reverse facet as any link does, and a broken one is placed at the row's line (C6). Which side declares a link follows DES-0011, the later artefact: a Risk links to its complaints, an anomaly to the requirements it affects, a test result to its protocol. *Revised 2026-11-01: was "rows can't link out in the first version".* | Half the records teams import link out: an issue tracker's anomalies name requirements, a test runner's results name protocols, a scanner's vulnerabilities name components. Without link columns each would be retyped by hand into Markdown, which is what this epic exists to avoid. |
| C5 | File format and cell values | **The file: RFC 4180, UTF-8 (a BOM is ignored), a header row, comma-separated** by default with `delimiter:` on the source to override, CRLF or LF. A field reads the column of its own name, or the header `column:` gives. Columns the schema doesn't name are ignored, and reported as a warning so a renamed column is noticed. **The values: the field types and value forms of an entity file, and nothing else.** No CSV-only type, and no type option a Markdown field lacks: a value is valid in a cell exactly when it is valid in a file. See the table below. *Revised 2026-11-01: dropped `format:` for dates and `yes/no`, `1/0` booleans. A system that writes dates another way is set to export ISO dates, or its dump converted before it is committed; the sidecar hashes the converted file (C9).* | What Excel and most systems export, with one set of types for the whole schema: a rule, query or template reads a row's fields as it reads any entity's, and moving a type between Markdown and CSV changes no value. |
| C6 | Where a row's problems are placed | **The file and the row's line** (`data/complaints.csv:142`), for validate, export errors and SARIF. | The same contract as every other violation (D8/DES-0048). |
| C7 | History | A row's last-changed commit is the **last commit that changed that row's line content**, not the file's; the file's commit and dump date are shown on every row's page. ~~Page inputs list the file.~~ *Since E3.4 a page's inputs name the row, and each commit records the rows it changed, compared through the source by ID and text, so this needs no history work. The dump's commit, date and sidecar shown on every row's page are, by DES-0023, inputs of the page, so every dump would move every row's last-changed commit, which this decision exists to prevent. **Proposal (for Matt): the dump's provenance is shown on a row's page but is not one of its inputs, and DES-0023 says so;** the dump's own history is on the source's page (C8).* | Re-importing the whole file every month mustn't make every complaint look changed. |
| C8 | Pages | *Revised 2026-11-05 at Matt's request, and moved to DES-0054 since it covers every type:* **a page per entity by default; `pages: false` on the type, beside `id_prefix`, for any type, Markdown or CSV-backed,** gives it no page per entity and **one page for the type**, `entities/<Type>.html`, showing them all, where every link and citation of one points. **No other type has a type page**: a listing is a Document the team writes, with query blocks today and query fields later. The type page renders through `templates/_<Type>.tmpl`, given `.Type`, `.Entities` and, for a CSV-backed type, `.File`; built in, it is a table, a column per field and facet, when no entity of the type has a body, and otherwise a section per entity rendered as its type template renders it. ~~One page for each CSV file, listing its rows.~~ | Thousands of near-identical pages make a site slow to build and browse, and an SBOM or a test run's results is re-dumped with every build; a few small entities, such as severity levels or glossary terms, read better as one page. A page nobody wrote, for every type, would add unreviewed content to a regulated record. |
| C9 | Provenance of the dump | ~~A sidecar beside each dump with `exported:` and `sha256:`, checked by `validate`, and `system:` on the source.~~ *Dropped 2026-11-02 at Matt's request:* the sidecar is a special case Provenance doesn't need. **Git** records when a copy entered the design record and who committed it; a team that wants a dump's export date or source system declares them as fields, such as a required `date` column, read and checked like any other. No `system:` key, no sidecar, no `content/csv-sidecar`. | A column is queryable by rules, queries and templates, and lives in the file it describes, so nothing has to tie the two together. **When a row changed is git's to say** (*Matt, 2026-11-03*): the example records no export date, and a team that adds one should know that a per-row date changes every row on each dump, so every row's history moves (C7). |
| C10 | The starter | **No CSV type in the medical-device starter.** A dump's columns are its source system's, so a starter can't guess them; the *Importing data* page shows one to copy, and `provenance-example` carries a worked one (E6.2). | The outline put this epic after `init` so the starter could carry an example; on reflection a guessed `Complaint` type would be deleted or rewritten by every team, which REQ-0003 allows but is no help. |
| C11 | The reader | **Go's `encoding/csv`,** strict (`FieldsPerRecord` from the header, `LazyQuotes` off): a row with the wrong number of cells, or a stray quote, is a problem at its line, not a guess. | No new dependency, and RFC 4180 as C5 asks. A tolerant reader would turn a corrupt dump into wrong data silently. |
| C12 | Tables kept by hand (*added 2026-11-01; merged into every CSV file 2026-11-02*) | **A table the team keeps in the repository**, such as a standards register or a GSPR checklist, **is read like any other CSV file**: the same cell values (C5), IDs (C2), read-only to Provenance's commands (C3) and history per row (C7). Without C9's `system:` and sidecar, nothing tells it apart from a dump. It is edited in a spreadsheet or text editor and reviewed in its pull request, where the diff shows the rows changed. | Some records are tables by nature and are kept by hand; one Markdown file per clause would be hundreds of files edited as one. |

**How a cell is read (C5).** Each field type takes the forms the website's
*Writing a schema* page gives it in an entity file, checked by the same
rules in `model` (G4):

| Field type | In an entity file | In a cell |
| --- | --- | --- |
| `string` | Text (one line by convention; neither a file nor a cell checks it, *corrected 2026-11-02*) | The same |
| `text` | Markdown | The same, wikilinks and embeds included (C3) |
| `number` | `2.5`, `-3`, `1000` | The same; no thousands separators, units or `%` |
| `date` | `YYYY-MM-DD` | The same |
| `boolean` | `true` or `false` | The same |
| *an enum* | One of its values | The same |
| `link`, `cardinality: one` | One ID | The same |
| `link`, `cardinality: many` | A YAML list of IDs | IDs separated by the source's `separator:` (default `;`), spaces around each trimmed |
| `list` `of` a built-in type or enum | A YAML list | Items separated as a `many` link's are, each read as its type; an item can't contain the separator |
| `list` of rows (`fields`, or `of` a record) | Rows of sub-fields | None: a schema problem on a CSV type |
| `calculated` | Never written | Never a column: a `column:` on it is a schema problem |
| Any, left empty | Key omitted or blank: absent | Empty cell: absent, so `required:` reads the same |

`separator:` and `delimiter:` say how the file is written, not what a
value is, so they sit on the source, not on a field; `column:` is the one
key a CSV type's field adds, and it names a header, not a type.

**Settled while building (2026-11-02),** each in DES-0053 unless named:

| What | Settled |
| --- | --- |
| Where a row comes from, on a page | A CSV row's page says which file it is a row of. Type pages are C8's (DES-0054): only for types with `pages: false`; the page's inputs are every entity it shows, with what each one's page would show, its template and, for a CSV-backed type, the file. A type name never has a hyphen and an ID always does, so `entities/<Type>.html` can't be an entity's page. `link` and `href` point an entity without a page at its anchor there, and validate's report templates do the same, knowing from the schema which types have no pages. A `_<Type>.tmpl` for a type with pages of its own is `content/unknown-override`, saying so. |
| Template data | *Revised 2026-11-02 at Matt's request: no CSV-only key.* Every entity's data has `.File`, the file it is written in, the same keys whatever its source (DES-0030): `.Path` and `.Line`, where its ID is written (`.System`, `.Exported` and `.SHA256` went with the sidecar, C9). The rest of what a first draft's `.Table` held was already there (`.Type`, `.LastChangedSHA`, `.Revisions`) or is the export's business (whether rows have pages: `link` and `href` resolve it).  The main page's type groups have the file's `.File`, its `.Path` alone. |
| Template names (*Matt, 2026-11-06*) | **A template reads a field or facet by its name as the schema writes it, `.verified_by`, not a PascalCase form** (DES-0030). The engine's keys stay capitalised (`.ID`, `.Title`, `.Resolved`, `.File`), and a field's name and a `reverse_name` must be lower-case snake_case (`schema/file` otherwise), so a field can never clash with an engine key: `title`, `resolved` and `file` are ordinary field names, and the clash check (`content/template`) is gone. One spelling everywhere, where re-casing mapped `verifiedBy`, `verified__by` and `_verified_by` to one key, clashed list-row sub-fields silently, and left `2nd` unreachable. Every template in the four repositories converted; the example's anomaly field is `resolved` again. |
| No implicit names (*Matt, 2026-11-06*) | **Nothing is renamed or chosen for the user behind their back** (DES-0010, DES-0030, DES-0052). An entity's title is the value of the field its type marks **`title: true`** (one top-level `string` field, at most one); no field is a title by its name, there is no fallback to the first string field, and templates read it with the **`title` function**, `{{title .}}`: `.Title` is gone from entity data (the layout's `.Title` is the page's title). The built-in pages label a field by its **`friendly_name:`**, else its name as written (no more `verified_by` → "Verified by"); a facet by its links' **`reverse_friendly_name:`**, else its `reverse_name` as written (added 2026-11-11: facets had lost their "Verified by" labels with `humanize`; links sharing a `reverse_name` give it one label). **`init --code` is required**: no code derived from the folder's name. Every title field in the four repositories is marked; the example's SeverityLevel and OccurrenceLevel mark `label`, its Risk and the starter's types give friendly names, and reverse friendly names to every `reverse_name` (a starter test requires both). Case-insensitive formula functions and `TRUE`/`FALSE`, and YAML's `True`/`TRUE` booleans, stay: they read a value, not a name. |
| Cell typing details | Booleans take YAML's `True`/`TRUE` spellings as a file does; an empty item in a separated cell is left out, as YAML leaves out a flow list's trailing comma; numbers are decimal only (no hex, infinity or `_`). |
| Problems | A missing file is `content/csv-row` at the schema's `source:`. A Markdown file declaring a CSV-backed type is `content/frontmatter` and not read. Source keys are checked like any schema key; a list of rows, `body:`, a `column:` on a calculated field, two fields reading one column and a field reading the ID column are `schema/file`. Two rows of one file with one ID name each other as `file:line`. |
| When the CSV source runs | Only when the schema loads: its cells are typed by their fields (DES-0051). |
| History | A row is written, for history, as its ID and the cells its fields read, by field. DOC-0003 in the example also moves on a new dump: its queries read every type, which the dependency walk counts as reading every entity (pre-existing). |

**Order:** the design (E6.1), the example's tables as the fixture
(E6.2, rule 4), then loading (E6.3), checking (E6.4), rendering (E6.5)
and history (E6.6), then the docs and release (E6.7).

### E6.1 Design

**Deliverables:** in the DDF, a user need (keep a dated copy of another
system's records in the design file), requirements for CSV-backed types,
row IDs, read-only rows, link columns, cell values typed as in an entity
file, tables kept by hand and the dump's provenance, and a design element
with C1–C12 as decided; DES-0007 and DES-0023 amended for C2, C12 and C7.

**Check it yourself:** read the new DES in the DDF's export.

### E6.2 Complaints, anomalies and standards in the example

**Deliverables:** in `provenance-example`, its own PR:
- a `Complaint` type backed by `data/complaints.csv` (a dozen synthetic
  rows, one with a quoted comma and one with an empty cell) and its
  sidecar; RSK-0001's failure modes linking to them, and `occurrence`
  justified by a `COUNT`;
- an `Anomaly` type backed by `data/anomalies.csv`, an issue tracker's
  dump with its sidecar, whose rows link out to requirements (C4), one
  row to two of them through the separator, one with an empty `link`
  cell, and a `text` cell with a wikilink (C3);
- a `Standard` table kept by hand, `data/standards.csv` with no `system:`
  and no sidecar (C12), and a Design linking to two of its rows.

Until E6.3 the example's Validate fails on the unknown `source:` key, so
it merges into the example's `epic/E6-csv`, and `make bump-example
EXAMPLE_BRANCH=epic/E6-csv` follows E6.3.

**Check it yourself:** read `data/*.csv`, RSK-0001 and the Design that
cites the standards.

### E6.3 The CSV source

**Deliverables:**
- `source:` in the schema (`csv`, `system`, `id`, `delimiter`,
  `separator`, `pages`) and `column:` on a field, with schema problems
  for a source on a type that also has Markdown entities, a column named
  twice, and the fields with no cell form (C5): a list of rows, `body:`,
  a `column:` on a calculated field.
- `load`'s CSV source (C11): a record per row typing each cell by its
  field with `model`'s rules, as an entity file's value is (C5), placed
  at the row's line (C6), answering what a text refers to by the
  Markdown parse (C3); `link` cells resolved like any link (C4);
  `Source.Entities` gives each row's text, so history compares rows
  (E3.4).
- Unit tests over a table of CSV inputs, reusing `loadtest`'s cases where
  they fit, and one per field type that a value valid in a file is valid
  in a cell and one that isn't fails in both. Acceptance: the example
  loads its three tables, RSK-0001's `COUNT` is the number linked, and a
  requirement's `anomalies` facet lists the rows that name it.

**Check it yourself:** `provenance validate` in the example →
`0 errors, 1 warning`.

### E6.4 CSV checks

**Deliverables:** `content/csv-row` (a malformed row), `schema/id-format`
for row IDs (C2: the prefix for a dump, `<id_prefix>-NNNN` for a table
kept by hand, C12), `content/csv-column` (a column the schema doesn't
name, warning), and `content/csv-sidecar` (a dump's sidecar missing, or
its hash isn't the file's, C9; never for a table kept by hand); each with
its case in `testdata/violations`. A cell's wrong value or broken link
is reported by the check that reports it in an entity file, at the row's
line: no new check, and each gains a CSV case beside its Markdown one.

**Check it yourself:** in the example, change a cell of
`data/complaints.csv` → `content/csv-sidecar` at the file, exit 1.
*(Superseded 2026-11-02: no sidecar, C9. Leaving a required `Exported`
cell empty → `schema/required` at the row, exit 1.)*

### E6.5 Row pages

**Deliverables:** a page per row, or none with `pages: false` (C8); the
source's page listing its rows and the dump's provenance (C9); a row's
`link` fields and reverse facets shown as on any page (C4); text cells
rendered as any text is (C3); queries and citations over rows. The
golden site gains the complaints, anomalies and standards.

**Check it yourself:** export the example and open a complaint's page.

### E6.6 Row history

**Deliverables:** C7: a row's last-changed commit moves only when its row
does; a new dump changes the source page's history, not every row's.
Acceptance: commit a dump changing one row → only that row's page and the
source page move.

**Check it yourself:** the acceptance step's output.

### E6.7 Epic close-out

**Deliverables:** the *Importing data* concept page, drafted on
2026-11-01 with the use cases above and C10's worked type, checked
against what was built, published (its `draft: true` removed) and
linked from *Core concepts* and *Writing a schema*; the epic merged into
`main` in each repository; release `v0.5.0-alpha`.

**Check it yourself:** the release's `SHA256SUMS` verifies; the
downloaded binary validates the example with its complaints.

## Epic 7 — Section and item references

> **Status: closed 2026-11-15**, released as `v0.6.0-alpha`. Proposed 2026-10-18; X1–X7 agreed with
> Matt 2026-11-11/12, X5 revised (a mode picks what a reference shows,
> the kind and number by default) and X3 kept to the stylesheet for
> whether numbers are shown. E7.1–E7.7 built together in one PR per
> repository, at Matt's request; what building settled is under
> *Settled while building* below. The example's and the DDF's Validate
> workflows are pinned to the release.

**Goal:** a document can point at a section or a list item of itself or
of another entity, and the reference shows the number that section or
item has where it is rendered: "see Section 3.2", "step 4 of
[[VER-0001]]". Today only captions can be referred to (`[[#id]]`,
DES-0034), and headings and list items have no numbers Provenance
knows, since list numbers are the browser's and the step tables'
numbers are a CSS counter.

```markdown
## Device Under Test {#dut}

1. Connect the current probe.
2. Set the amplitude to 3 mA and record one pulse. {#one-pulse}

The device is listed in [[#dut]]; the pulse is recorded at
[[#one-pulse]], and its limits are in [[REQ-0001#limits]].
```

renders, on a page where the heading is the third top-level section, as
"The device is listed in Section 3; the pulse is recorded at item 2,
and its limits are in Section 2.1 of REQ-0001".

**Why "where it is rendered":** an entity's sections are numbered
differently on its own page and inside a document that embeds it (its
headings shift, DES-0035, and are numbered within the document). A
reference resolves on the page being rendered, after the page is
complete, as a caption reference does (DES-0034's two passes): to the
tag's number on this page when the tagged entity is embedded here,
otherwise to its number on the tagged entity's own page, with the
entity's ID ("Section 2.1 of REQ-0001").

**Decisions (agreed with Matt 2026-11-12):**

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| X1 | How a tag is written | **`{#tag}` at the end of a heading's line or a list item's first paragraph,** the attribute syntax goldmark and Pandoc already use for headings. Tags are lower-case, `[a-z0-9-]`, and unique within the entity, sharing one namespace with caption IDs. | Plain text that reads well unrendered and survives other Markdown tools; one namespace means `[[#x]]` never has to say which kind it means. |
| X2 | How a reference is written | **`[[#tag]]` within the same entity, `[[ID#tag]]` to another,** with `\|text` to replace the shown text and keep the link. Two existing meanings collide with this, and both are settled the same way: (a) `[[ID#field]]` already shows a field's value (DES-0034), so **a tag may not be the name of a field or facet of its entity's type** (a validate error, X7), and `[[ID#name]]` is a field when the type has one by that name, otherwise a tag; (b) `[[#id]]` today means a caption anywhere on the page being rendered, embedded entities included, so **`[[#x]]` becomes the writing entity's own tag or caption, wherever it is rendered**, and another entity's caption is `[[ID#x]]`, shown as its number on this page when that entity is embedded here. Every `[[#…]]` in `provenance-example` already refers to its own entity's caption, so none changes. | Extends the wikilink and caption syntax already in use (DES-0034) rather than adding a third. A reference that means the same thing on the entity's own page and inside any document embedding it is what lets one entity be embedded in several documents. |
| X3 | Which headings are numbered | **Every heading of a page is numbered by the renderer** (`1`, `1.2`, `1.2.3`), after embeds are shifted, and the number is in the HTML in `<span class="section-number">`. The stylesheet decides whether it is shown, per type if it likes (`article.requirement .section-number { display: none }`); a reference shows it regardless. A page's title heading (the H1) is not numbered. *Matt, 2026-11-12: CSS only for now;* a template opting headings into numbering (`{{numbered (markdown .Body)}}`), with a reference to an unnumbered heading limited to `:title`, was considered and left for later. | The number a reference shows must be the one the reader can find. Numbering in Go, not CSS, is what lets a reference know it. |
| X4 | List items | **An ordered list's items are numbered in Go too** (the number written in the Markdown, as CommonMark keeps it, then counting up); nested items read `2(b)`, then `2(b)(iii)`. A tag on an unordered list's item is an error: it has no number to show. | A protocol's numbered steps are the case that needs this. |
| X5 | What the reference shows | *Revised 2026-11-11 with Matt.* **A mode after the tag picks what is shown:** `[[#tag]]` (or `:full`, the default) the kind and number, "Section 3.2", "item 4", "Figure 1"; `[[#tag:number]]` the number alone, "3.2", "2(b)", "1", for writers who word it themselves ("see clause [[#x:number]]"); `[[#tag:title]]` the heading's text, a list item's first paragraph or a caption's text; `[[#tag:long]]` both, "Section 3.2 Setup", "Figure 1 Wiring diagram", as a caption writes its number before its text. To another page, each is followed by "of ID". `\|text` still replaces whatever the mode shows and keeps the link. Kinds are fixed, as caption kinds are (DES-0034), and styled by `section-ref`, `item-ref` and the caption's `xref`. | `full` as the default keeps every caption reference rendering as it does today. A colon can't be part of a tag (`[a-z0-9-]`, X1), so the mode can't be mistaken for one. |
| X6 | Rows of list fields | **Not in the first version.** A step in a `steps:` list field is numbered by its template, so the renderer can't see it. A later version can give templates an `anchor` function that registers a row's number and tag. | Keeps the first version to Markdown, which the renderer already walks. |
| X7 | validate | **Errors:** a tag used twice in one entity, a tag on something other than a heading or an ordered list item, a malformed tag, a tag named like a field or facet of its entity's type (X2), `[[#tag]]` or `[[ID#tag]]` whose tag doesn't exist in that entity, and a mode other than `full`, `number`, `title` or `long` (X5) (DES-0048's existing check for `[[#id]]`, widened). | References break silently when a heading is deleted; the merge gate is where that is caught. |

**Settled while building** (written into DES-0034, DES-0035 and DES-0048):

| What | Settled |
| --- | --- |
| Page pipeline | Passes over the page's HTML tokens, as the heading shift already was, not a parsed tree: every byte not numbered passes through as rendered, so the golden site changed only where headings gained numbers. References are a private `<provenance-ref>` element; caption numbers keep their private-use placeholder, which now carries the caption's entity and text. |
| Which pages number headings | Pages about an entity (its own page, an entity scope's main page). The main page listing the export and a type's page list entities, not sections, so their headings aren't numbered. |
| Element ids | A tag's id is the tag on its entity's own page and `<ID>-<tag>` where the entity is embedded, so two embedded entities can't clash. |
| Check IDs | `content/tag` for a tag misplaced, malformed, used twice or named like a field; `links/reference` for a reference that resolves nowhere, an unknown mode, or a mode on a field. `links/unknown-field` is folded into `links/reference` (an `[[ID#name]]` is a field or a tag, so a miss is one problem), as is `content/caption`'s `[[#id]]` with no caption. Neither tag problem stops an export: the tag is left as written. |
| Page inputs | An entity whose field, tag or caption a page shows through `[[ID#name]]` is an input of the page (DES-0023); `[[ID#field]]` wasn't before. |
| Unnumbered targets | A tag on a page's title heading (`#` in an entity's own page) has no number; every mode shows its title. |
| Type markers (*Matt, 2026-11-12*) | Hiding one type's section numbers needs to know an embed's type, and embeds had only `data-entity`. Every embed now has `data-type`; the layout receives `.Page`, `.Type` and `.Entity`, and the built-in one writes them on `<body>` as `data-page`, `data-type` and `data-entity`; the built-in entity `<article>` has `data-type` (DES-0031). The website's *Styling the export* page lists every class and attribute the export writes, with recipes. |
| Stylesheet | The built-in stylesheet shows section numbers and styles nested ordered lists `lower-alpha`, then `lower-roman`, as their items are numbered. |
| Example | VER-0001 gains a tagged *Preparation* section with an ordered list instead of its `steps:` field being rewritten (X6: list rows aren't taggable yet, and evidence rows pair with steps by position). |

**Order:** the design (E7.1), the example's tags and references as the
fixture (E7.2, rule 4), the page pipeline with captions moved onto it
unchanged (E7.3), then parsing (E7.4), numbering and resolution (E7.5),
the checks (E7.6), and the docs and release (E7.7).

### E7.1 Design

**Deliverables:** in the DDF, a requirement for section and item
references; DES-0034 amended (captions, headings and ordered items
numbered in one pass; references and their modes, X2, X5) and DES-0035
(headings numbered after the embed shift, X3); X1–X7 as decided.

**Check it yourself:** read the amended DES-0034 and DES-0035 in the
DDF's export.

### E7.2 Tags and references in the example

**Deliverables:** in `provenance-example`, its own PR: DOC-0004 and
VER-0001 tag sections and steps (VER-0001's procedure written as an
ordered list, with a nested item); DOC-0005 refers to them in each mode
(`full`, `number`, `title`, `long`), including one tag that renders
differently embedded and on its own page; the stylesheet hides one
type's section numbers (X3). Until E7.4 the example's tags render as
text and its references as broken wikilinks, so it merges into the
example's `epic/E7-references`.

**Check it yourself:** read DOC-0005's references in its Markdown.

### E7.3 Page pipeline

**Deliverables:** Today each page is finished on its own, by string
passes over its HTML: embeds are spliced and their headings shifted
(`headings.go`), then caption placeholders, delimited by private-use
characters, are resolved by regular expression (`captions.go`). A
reference to another page's section needs that page's numbering, so
the exporter becomes two-phase: render every page, including the own
page of each entity a reference can fall back to, whether exported or
not; then finish them all. Finishing a page parses its HTML once
(`golang.org/x/net/html`, already used) and runs ordered passes over
the tree: splice and shift embeds, number headings, ordered lists and
captions, then resolve references from the anchor tables of every
page. Placeholders become elements with `data-` attributes naming the
owning entity, not private-use characters. The shape is Pandoc's
(parse, filters, write); the tool is not used, since the renderer
must be in the binary (REQ-0062).
Captions move onto it first, with byte-identical output; the golden
test is the check. Numbering the tree rather than the Markdown also
numbers an `<ol>` a template writes, which may bring X6 into the
first version.

**Check it yourself:** `make test` → the golden site unchanged.

### E7.4 Parsing

**Deliverables:** `{#tag}` on headings and list items in
`internal/markdown`; `[[#tag]]` and `[[ID#tag]]` in wikilinks with X2's
field-or-tag lookup and X5's `:mode`.

**Check it yourself:** export the example → VER-0001's headings and
steps carry their tags as `id`s.

### E7.5 Numbering and resolution

**Deliverables:** headings and ordered items join the pipeline's
numbering pass (X3, X4); references resolve after it, on the page
being rendered, else on the tagged entity's own page with "of ID"
(X2, X5). The golden site gains the example's references.

**Check it yourself:** export the example and open DOC-0005 → each
reference shows the number its target has there.

### E7.6 Checks

**Deliverables:** X7's errors in `validate`, each with its case in
`testdata/violations`.

**Check it yourself:** in the example, delete a tagged heading →
`validate` reports the reference to it, exit 1.

### E7.7 Epic close-out

**Deliverables:** the Markdown reference page on the website (tags,
references and their modes); the epic merged into `main` in each
repository; release `v0.6.0-alpha`; the example's and the DDF's Validate
workflows pinned to it.

**Check it yourself:** the release's `SHA256SUMS` verifies; the
downloaded binary exports the example with its references.

## Epic 8 — Query fields and type inheritance

> **Status: closed 2026-11-17**, released as `v0.7.0-alpha`; the
> example's and the DDF's Validate workflows are pinned to it. Agreed
> with Matt 2026-11-15. Query fields were outlined
> 2026-10-18 (Q1–Q7); Matt, 2026-11-15: their purpose is reusable
> documents, such as a Verification Summary Report type whose query
> field selects the requirements it covers, and this is the time to
> bring in schema inheritance. Q1–Q7 revised for that purpose, I1–I7
> added; all agreed, I3 and I5 as recommended. The plan is carried on
> the epic branch, not merged into `main` separately.

**Goal:** a document type is written once and used for every document
of its kind. A *Verification Summary Report* type extends Document,
adds a query field naming the requirements it covers, and its template
draws the traceability matrix from them: requirement, the protocols
that verify it, their executions and results, and a coverage summary.
Each report is then a file holding its prose and its scope, nothing
else; a second report for another subsystem is a new file with a
different query, not a copy of query blocks.

```yaml
# schema/VerificationSummaryReport.yaml
type: VerificationSummaryReport
extends: Document             # title, status, the Document template's look
fields:
  - name: scope
    type: query
    of: [Requirement]         # the types the query may select
    reverse_name: reported_in # a requirement lists the reports covering it
    required: true
  - name: requirement_count
    type: calculated
    formula: COUNT(scope)
```

```yaml
# DOC/DOC-0006.md frontmatter
id: DOC-0006
type: VerificationSummaryReport
title: Verification Summary Report — Amplitude Control
status: draft
scope:
  from: Requirement
  where:
    field: status
    operator: equals
    value: approved
  order_by: order
```

```gotemplate
{{/* templates/VerificationSummaryReport.tmpl: fills a block of Document.tmpl */}}
{{define "after-body"}}
<table class="trace-matrix">
{{range .scope}}<tr><td>{{link .}}</td>
  <td>{{range .verified_by}}{{link .}} {{end}}</td>
  <td>{{range collect .verified_by "tested_by"}}{{link .}} {{.result}} {{end}}</td></tr>
{{end}}</table>
<p>{{len (collect .scope "verified_by")}} protocols cover {{.requirement_count}} requirements.</p>
{{end}}
```

**Why inheritance now:** without it a report type repeats Document's
fields and template, and nothing that takes a Document (a link's
`target: [Document]`, `from: Document`, a rule on documents, the
Document template's list of cited documents) takes a report. The
example already repeats itself the same way: VerificationEvidence and
ValidationEvidence share five fields and two copies of the calibration
rule.

### Decisions: inheritance (for Matt)

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| I1 | How it's written | **`extends: <Type>` on a type; one parent, chains allowed, no cycles.** The type has its parent's fields, in the parent's order, then its own. Redeclaring a parent's field is an error. | Single inheritance covers documents and evidence; several parents would need rules for clashing fields. |
| I2 | `abstract: true` | **A type may be abstract: it has no entities and no `id_prefix`,** only fields, facets and rules for its subtypes. The example's `Evidence` (title, execution date, result, notes, equipment used) is abstract. | A parent such as Evidence is never written on its own; requiring an `id_prefix` and a folder for it would be noise. |
| I3 | IDs | **A subtype numbers in its parent's series unless it declares its own `id_prefix`.** DOC-0006 can be a report and DOC-0001 a plain Document, the norm for controlled documents; Evidence's subtypes keep EVD and VAL. A series is shared only along one chain, so an ID still names its base type, and the file's `type:` names the exact one (DES-0007 amended: "each type has its own prefix" becomes "each chain"). | Document control numbers documents in one series whatever their kind; forcing a new prefix would renumber DOC-0005 to make it a report. |
| I4 | Where a parent is named | **A parent stands for itself and every subtype everywhere a type is named:** a link's `target:`, `from:` in query blocks, rules and query fields, a query field's `of:`, a facet a `reverse_name` gives. `field: type` still compares the exact type; a new operator `is_a` matches a type and its subtypes (`{field: type, operator: is_a, value: Evidence}`), and templates get `isa` (`{{if isa . "Document"}}`), which the Document template's list of cited documents needs. In the Datalog program a subtype relation, not a rewrite of every query. | Substitutability is the point: a rule written once for Evidence checks both kinds, and a report is cited as a Document. |
| I5 | Templates | **A type without a template uses its nearest ancestor's.** A subtype's template may instead consist only of `{{define}}`s, filling `{{block}}`s its parent's template declares (Go's own block mechanism): the built-in and the example's Document templates declare `before-body` and `after-body`. | The report keeps the Document look, revision history and citation lists without copying them; nothing new to learn beyond Go templates. |
| I6 | What isn't inherited | **Type-level keys aren't:** `source:` (each CSV type names its own file), `pages:`, and `abstract:`. Calculated fields, facets and rules are, since they are fields or are about fields. | An inherited `source:` would read one file as two types; nothing is a value the schema doesn't write (DES-0010). |
| I7 | Built-in pages | **An entity's page and the type pages name its exact type;** the built-in field table lists inherited fields first, as the schema orders them. | The reader sees what the file says it is. |

### Decisions: query fields (outlined 2026-10-18, revised for reports)

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| Q1 | What the value is | **A query block's YAML** (`from`, `where`, `order_by`) under the field's name, validated by the same grammar, with `of:` in the schema limiting `from:` (subtypes included, I4). `render` and `template` aren't allowed: showing results is the template's job. | One grammar for blocks, rules and fields. |
| Q2 | What templates and conditions see | **The results, as a many-link to the selected entities,** in query order: `.scope` is a list of entities, as a link field's is (templates read fields by schema name). Conditions and rules treat it as a link (`field: scope, where: …`), and calculated fields count over it. The query as written is `{{queryof . "scope"}}`, for a report to state its own scope. | The template and the grammar already know what a many-link is. |
| Q3 | Reverse facets and loops | **`reverse_name` as on a link field** (`reported_in` on Requirement). Query fields compile into the same Datalog program as calculated fields (E8.5), so loops are ordered by stratification, not banned by hand: a loop through positive conditions has one answer and is allowed; one through `missing`, `not_in` or an aggregation has none and is a schema error placed at the fields in the loop. | One mechanism; a requirement finds its reports through the facet. |
| Q4 | Gathering across results | **One template function, `collect LIST "field" …`:** follows each named field from every entity in the list, flattens, keeps each entity once, orders by ID. | A matrix's protocol and evidence columns, and a report's equipment list, need de-duplication templates can't do today. |
| Q5 | `^` inside the query | **`^field` reads the entity holding the query field,** as in a sub-query: a report type with a `component` link scopes itself by `value_of: ^component`, so one query fits every report of that type. | Makes the query itself reusable, not only the template. |
| Q6 | Page inputs and history | **The page's inputs and "changed since" include every entity the query read,** through E1.11's dependency walk. | A report must show as changed when its scope grows though its file didn't. |
| Q7 | Signing | **A signature covers the query and the IDs it returned at that commit;** `sign verify` reports a document whose results have changed. Settled in the `sign` epic; the ledger format leaves room. | Approving a report approves its scope. |

**Settled while building** (written into DES-0007, DES-0010, DES-0015,
DES-0023, DES-0030, DES-0031, DES-0032, DES-0038 and DES-0048):

| What | Settled |
| --- | --- |
| Abstract types in `from:` and targets | A type stands for itself and its subtypes, leaving out abstract ones, which have no entities; `from: any` leaves them out too. `from:` naming an abstract type nothing extends is an error. |
| Field order | Inherited fields first, so moving fields up to a parent reorders the frontmatter `fmt` writes: the example's evidence files were reformatted once. |
| Which check | An unknown or cyclic `extends:`, a redeclared field and an abstract type with an `id_prefix` or `source:` are `schema/file` (the schema can't be read as written, so the other checks stop); an entity of an abstract type is a new check, `schema/abstract-type`, which doesn't stop an export. |
| Inherited links | A link declared on a parent feeds its facet from every concrete type having it; a problem with it is reported once, in the file declaring it. |
| `templates:` | A per-type template may be chosen for a type the selected ones extend; the nearest applies. |
| Built-in blocks | The built-in entity template's `before-body` and `after-body` get the entity's template data (`.Data`), not the built-in page's view, so a template of blocks reads the same over either. A template holding only `{{define}}`s is found by parsing: outside its `define`s, only white space and comments. |
| `isa` | Also in report templates (DES-0045). |
| Example | Until E8.6 the report's `scope` is a many-link written by hand, so the example validates at every task; E8.6 makes it a query field. The calibration rule's message now names any execution, not a test's. The main page lists DOC-0006 under its own type. |
| One program (E8.5) | Inside the program a derived value is a relation of its own, and a read of a name goes to the union of the stored facts and what derives it (`dl:<name>` for links and facets, `cv:<name>` for calculated values), so stratification sees exactly the fields a query or formula reads, not every link. Each entity's query field is compiled on its own (`qf:<ID>.<field>`), as a sub-query on `from` of the entity holding it, so `^` reads the holder. Derived values are written back as stored facts after evaluation, so query blocks and rules read them unchanged. |
| Loops (Q3) | A loop with no answer is found by the engine's stratification; the query fields in it are reported and left empty, and the rest evaluated without them. `not_equals` counts as negation, as `missing` and `not_in` do. |
| Which check | A query field's problems are a new check, `schema/query`, at their line inside the query: not a mapping, an unknown key (`render` and `template` with their own message), `from:` outside `of:` or `any`, a field the types lack, an `order_by` that can't sort, a loop. A query field in a list's rows, without `of:`, or on a CSV type is `schema/file`. |
| `queryof` (Q2) | *Removed, Matt 2026-11-17:* `.scope.Query` became a function `queryof . "scope"` giving the query in block style, then went: a DHF states what a document covers by listing it (the example lists the components in scope), not by showing the query. |
| `collect` (Q4) | Takes one entity or a list; a name the entities don't have, or one that isn't a link, facet or query field, stops the export. |
| Page inputs (Q6) | A query field's results join the page's entities, as a query block's `render: id` results do, and the types it selects or reads across links join its types. |
| `fmt` | A query field is written in block style throughout; its scalars as written. |
| Built-in page | Shows a query field's results as links, or *nothing selected*. |
| Example | *Superseded by the component tree below:* `VerificationSummaryReport.covers` (a link) and `requirement_count` (`COUNT(scope)`); DOC-0007 scoped by `^covers`; `rules/requirement-reported.yaml` reads `reported_in`. Q8 (grouping into sections) is not in this epic yet: to discuss with Matt. |
| Grouping (Q8, *Matt, 2026-11-17*) | **No grouping built in.** The example's components form a tree (`parent`, reverse `subcomponents`) and each requirement is allocated to one (`component`, reverse `requirements`); a report's scope selects components. The named template `requirements-of-component` lays out one component and reaches its subcomponents with a query block it writes and runs with `markdown`, choosing itself again, so sections nest and are numbered by embedding (DES-0035). `add`, `dict`, `within` and a transitive `collect` were not needed. |
| `^` in the example (*Matt, 2026-11-17*) | `covers` went: with the tree walked by the template, `^covers` only restated an ID. DOC-0007 instead summarises a build: `VerificationSummaryReport.build`, which its template names, and a query selecting the component the build is of, `{field: builds, where: {field: id, operator: equals, value_of: ^^build}}`: `^^` reads the report from inside a sub-query. |
| `titlecase` (*Matt, 2026-11-17*) | A template function writing a name as a title (`VerificationSummaryReport` → *Verification Summary Report*, `bill_of_materials` → *Bill of Materials*): words split at separators and CamelCase humps, minor words lower-case inside, acronyms whole. Opt-in: the built-in pages still show names as written (DES-0010). The example's main page uses it for type headings. |
| Page inputs, found while building | A page is not marked changed by an edit to an entity its template reaches by following links (a requirement in a component section, a protocol in a requirement's page): page inputs (DES-0023) count embeds, query results and the types queries read, not what templates read. True before this epic; grouping by component makes it wider. A task for a later epic: record what each render reads. |

**Order:** the design (E8.1); the example's report and evidence types as
the fixture (E8.2, rule 4); inheritance in the schema, then templates
(E8.3, E8.4), since the report type extends Document; one program for
derived values with today's results (E8.5); query fields on it (E8.6);
export (E8.7); the checks (E8.8); docs and release (E8.9).

### E8.1 Design

**Deliverables:** in the DDF, a requirement for reusable document types
and one for type inheritance; DES-0010 amended (`extends`, `abstract`,
`type: query`, `of:`), DES-0007 (I3), DES-0032 (query fields in the
grammar, `is_a`), DES-0030 (`collect`), DES-0031 (template
fallback and blocks, I5), DES-0048 (the new errors); I1–I7 and Q1–Q7 as
decided.

**Check it yourself:** read the amended DES-0010 in the DDF's export.

### E8.2 Reports and evidence in the example

**Deliverables:** in `provenance-example`, its own PR: an abstract
`Evidence` type that VerificationEvidence and ValidationEvidence extend,
and the two calibration rules merged into one `from: Evidence`;
`VerificationSummaryReport extends Document` with its template filling
`after-body`; two reports in the DOC series with different scopes, one
by `^` (Q5); Requirement's template lists `reported_in`. Until E8.6 the
example doesn't validate, so it merges into the example's
`epic/E8-query-fields`.

**Check it yourself:** read DOC-0006's frontmatter and the report
template.

### E8.3 Inheritance in the schema and model

**Deliverables:** `extends` and `abstract` loaded and checked; inherited
fields, facets and calculated fields; prefixes shared along a chain
(I3); a parent standing for its subtypes in targets, `from:` and rules,
and `is_a` (I4).

**Check it yourself:** in the example, `prov validate` → the merged
calibration rule reports for both kinds of evidence; a link to DOC-0006
from a `target: [Document]` field is accepted.

### E8.4 Templates

**Deliverables:** template lookup up the chain; a subtype's
`{{define}}`-only template layered on its parent's (I5); the built-in
entity template declares `before-body` and `after-body`; type pages and
the field table per I7.

**Check it yourself:** export the example → DOC-0006 has the Document
heading, status and reference list.

### E8.5 One program for derived values

**Deliverables:** `query.NewGraph` evaluates calculated fields as one
Datalog program whose results are written back as facts, and query
blocks run after it; query fields sit between the two in both
directions (Q3), so the graph's derived values become one program,
calculated fields first, with the same results.

**Check it yourself:** `make test` → the golden site unchanged.

### E8.6 Query fields

**Deliverables:** `type: query` and `of:`; the query parsed and checked
at load, compiled into the program as derived `link` facts; results as
a many-link with its facet (Q2, Q3); `^` (Q5); loops with no answer
reported (Q3).

**Check it yourself:** `prov validate` passes on the example; a rule
`{field: reported_in, operator: missing}` on Requirement lists the
requirements no report covers.

### E8.7 Export

**Deliverables:** `.scope` in templates and `collect`
(Q2, Q4); page inputs include what the query read (Q6). The golden site
gains both reports.

**Check it yourself:** export the example and open DOC-0006 → the
matrix lists its requirements with their protocols, executions and
results; edit a requirement in its scope → DOC-0006 shows as changed.

### E8.8 Checks

**Deliverables:** in `validate`, each with its case in
`testdata/violations`: an unknown or cyclic `extends`, an `abstract`
type with entities or an `id_prefix`, a redeclared inherited field, a
prefix shared outside one chain; a malformed query in a query field, a
`from:` outside `of:`, `render` or `template` given, and a loop with no
answer.

**Check it yourself:** in the example, set DOC-0006's `from:` to
`Risk` → `validate` reports it at the line, exit 1.

### E8.9 Epic close-out

**Deliverables:** the schema reference (inheritance, query fields) and
template functions on the website, with a reusable-report recipe; the
epic merged into `main` in each repository; release `v0.7.0-alpha`; the
example's and the DDF's Validate workflows pinned to it.

**Check it yourself:** the release's `SHA256SUMS` verifies; the
downloaded binary exports the example with both reports.

## Epic 9 — `diff`

> **Status: closed 2026-11-19**, released as `v0.8.0-alpha`; the
> example's and the DDF's Validate workflows are pinned to it, and the
> example's writes a pull request's changes to the run's summary page.
> Agreed with Matt 2026-11-17 (D6, D7 and D9 as revised
> in review; the rest as proposed). `report` is
> dropped (Matt, 2026-11-17): coverage is already reported by the DHF's
> own documents, through query blocks, query fields, counts and
> templates, and gated by rules; DES-0019 amended, REQ-0094 traced to
> DES-0031 and DES-0032. A change in coverage between two refs is
> this epic's. The design is DES-0055 (the semantic diff), DES-0056
> (the rendered diff) and DES-0057 (outputs and templates). The plan is
> carried on the epic branch.

**Goal:** a reviewer sees what a change did to the design history file,
not to its files. `provenance diff main...HEAD` on a pull request lists
the entities added, removed and changed, field by field, the body's
text, and what changed only because something else did: a report whose
scope grew, a calculated count that moved. `--output html` shows the
same changes as the reader of the exported site sees them, each page
redlined. `diff v1.0 v1.1` is the release diff (REQ-0107, DES-0043).

```text
$ provenance diff main...HEAD
schema/Requirement.yaml      changed
REQ-0004  Requirement        added      Lead impedance check
REQ-0002  Requirement        changed
  status       draft → approved
  component    CMP-0001 → CMP-0004
  body         2 lines changed
DOC-0006  VerificationSummaryReport   changed (derived)
  scope        + CMP-0004
EVD-0003  VerificationEvidence        removed
3 entities changed, 1 added, 1 removed; 1 schema file changed
```

**What is there to build on:** `history` already reads a file at any
commit and compares its entities by ID (DES-0023, DES-0051), and the
exporter renders a page from a loaded graph. What is missing is loading
a whole graph, schema and all, from a commit rather than the working
tree: `schema`, `load`, `validate`'s rules and the website's templates
read through `os` in about a dozen places.

### Decisions (for Matt)

| # | Decision | Proposal | Why |
| --- | --- | --- | --- |
| D1 | The refs | **`diff [<a> [<b>]]`, as git's:** no ref compares `HEAD` with the working tree, one compares that ref with the working tree, two compare `a` with `b`. `a...b` compares `b` with its merge base with `a`, which is what a pull request changes. Any revision go-git resolves (branch, tag, SHA, `HEAD~2`). | Reviewers already know git's forms; `main...HEAD` is the PR's own change, not main's since. |
| D2 | Reading a ref | **Each side is loaded from git objects through go-git (DES-0026), never checked out,** with its own schema, templates and `.component`, by the same loader: `load` reads through an `fs.FS`, the working tree being one and a commit's tree another. | No temporary checkout to clean up, and nothing the loader does differs between a ref and the working tree. A schema change between the refs is then compared as it was meant at each. |
| D3 | What a change is | **Entities matched by ID:** added, removed, changed, or retyped. A file moved or renamed with its entities unchanged is no change (REQ IDs independent of path). Files that aren't entities (`schema/`, `rules/`, `templates/`, `.component`, images) are listed by path as added, removed or changed. | The ID is the record's identity; a path is where it is kept. Schema, rules and templates change what the content means or looks like, so a reviewer must see them, but not as a field diff. |
| D4 | Comparing values | **Typed values, as the schema at each side reads them, so a change of formatting is no change** (DES-0038's canonical form). A field: old → new; a many-link or list: the IDs or items added and removed; the body: by Markdown block, and within a changed block by word. A field the schema added or removed shows as one present only on one side. | `fmt` must not show as an edit to the content; a reviewer reads what changed, not which lines moved. |
| D5 | Derived values | **Calculated fields and query-field results are compared too, marked *derived*, so an entity can be changed by derivation alone** (a report whose scope grew). Reverse facets aren't: the link they mirror is shown on the entity that declares it (DES-0011). | A report's scope is what it approves (Q7); facets would show every link change twice. |
| D6 | Output | **As `validate`: `--output text\|html\|<template>[=file]`, repeatable, text to standard output by default. Every output is a template over one change model:** `text` and `html` are built in, and a project's own is `templates/diff/<name>.tmpl` (Markdown for a PR summary, say), documented in a DES like DES-0049. A project's `templates/diff/html.tmpl` replaces the built-in HTML, with the same data. **No JSON until something needs it**: its field names would be a format to keep stable. `html` is the audit record: its header names both refs, their commits and content hashes, and the binary's version. `text` doesn't render pages, so it is fast and works when a side can't export. *Agreed 2026-11-17, Matt.* | One way to choose outputs across commands; the terminal and CI log read text, a reviewer a PR summary, an auditor the HTML. |
| D7 | The rendered diff | **`--output html` writes one self-contained HTML file:** the change list, then each page the change touched, rendered at each side through that side's own templates, compared by block (paragraph, list item, table row, heading, caption) and marked word by word with `<ins>`/`<del>`. Pages are rendered without git stamps and revision history, which would differ on every page. A page touched only by a template change or by its inputs (a query block's results) is included, marked as changed by another change. Unchanged blocks are folded, with a toggle to show the whole page; a new page is collapsed. A table row whose cells changed is marked word by word in place; a row whose structure changed (cells merged or split) is shown struck out, then as it is now. A changed status badge is marked inline, like any other value. *Agreed 2026-11-17, Matt, from the mock-up.* | REQ-0101's "rendered": what the reader of the DHF sees. One file goes in a CI artifact or an email; rendering each side by its own templates shows a template change as the change it makes. |
| D8 | Scope | **`--scope <path>`, as `export`'s (DES-0033), resolved at each side and joined;** it replaces the stub's `--entity`. | One scope grammar; a document's own scope gives "what changed in this report". |
| D9 | Exit codes and problems | **`2` for a ref that doesn't resolve, always, with or without `--exit-code`. Otherwise `0` whether or not anything changed, unless `--exit-code` is given: then `1` when something did, as git's.** *Clarified 2026-11-17, Matt.* A side that has load problems is compared as far as it loads, and its problems are listed first in the output; the rendered diff of a side that can't export is skipped with the reason. | `diff` reports, `validate` judges; the old side of a long-lived repository may not meet today's checks. |
| D10 | Not in this epic | **Flagging what depends on a change for re-review (USR-0023)** belongs with history in rules; **signatures** (`sign verify` reporting a changed scope, Q7) reuse this epic's comparison in the `sign` epic; **the website** linking a page's revision to its diff is later. | Keeps the epic to the comparison and its outputs. |

**Settled while building:**

| Topic | Settled |
| --- | --- |
| What reads through the file system | `repo` (`Repo.Files()`, `FromFS`), `schema` (`ReadFS`), the sources (`Source.Load` takes an `fs.FS` and skips folders by repository path) and the website exporter's templates and images: everything a diff loads and renders. `validate`'s rule files and report templates still read the working tree: `diff` never validates. (E9.2) |
| A commit's tree | `history.Tree`: files as committed; a link to a file in the tree read as that file, as the working tree follows it; submodules and links to folders or out of the tree left out. A commit with no `.component` isn't a Provenance repository there. (E9.2) |
| Checking it | `load`'s test loads each violation case, the starter and the example both from a commit and from its clean checkout, and compares the entities, problems and every exported file; CI checks the example out before the unit tests so the example's case runs. (E9.2) |
| Text blocks | A removed and an added block pair as one changed block when they share half their words (most pairs, in order); fenced blocks pair whatever they hold and are shown line by line. A long run of differences (past 4,000 steps of the edit search) is taken as replaced whole, so memory stays bounded. (E9.3) |
| Order and files | Entities by type name, then ID; non-entity files (`.component`, everything under the configuration folders, images entities show) listed whatever `--scope` says. A side whose schema didn't load compares an entity by the text its source writes it as. (E9.3) |
| Templates | Every output, `text` included, is a template over the `Diff`; a project's template of a built-in's name replaces it; templates are read from the new side; a template whose name is `html` or ends `.html` gets the pages. The data's names are recorded in DES-0057. (E9.4) |
| Pages | Pages are compared whole, the layout included (the layouts list no entities, so adding one changes no other page). The exporter's `WithoutImages` checks images exist without copying them; the html output inlines only the images of pages it shows. Removed blocks are placed after the new block before them, in a table or list of their own where needed; unchanged runs fold in `<details>`, never inside a table or list; links to pages in the file become links to their sections, others are dropped (external links kept). (E9.5) |
| Where templates are read | The new side, then the working tree when the new side has none of that name: a template added later still renders a diff of older refs, as the example's `pr-changes.md` renders Epic 7's merge to Epic 8's, neither of which has it. Template functions `short` and `cell` added for Markdown tables. (E9.6) |
| The example's workflow | The Validate step writing `diff origin/main...HEAD` to the run's summary page and the HTML as an artifact needs a release with `diff`: added with the pin to `v0.8.0-alpha` (E9.7). (E9.6) |

**Order:** the design (E9.1); loading a ref (E9.2), on which everything
stands; the comparison and the text output (E9.3); JSON and templates
(E9.4); the rendered diff (E9.5); the example's PR summary as the
fixture of a template (E9.6); docs and release (E9.7). The fixture is
the example's own history: its pinned clone has every commit, so
acceptance diffs two of its merges (Epic 7's and Epic 8's) and the
working tree after an edit.

### E9.1 Design

**Deliverables:** `report` dropped (PLAN, DES-0019, REQ-0094's trace,
the CLI stub and its reference page). Then, once D1–D10 are agreed, a
DES for the semantic diff (D3–D5, D9), one for the rendered diff (D7)
and one for diff report templates (D6), all implementing REQ-0101 and
REQ-0107; DES-0019's `diff` row and DES-0043 amended.

**Check it yourself:** `prov report` → unknown command, exit 2; read the
new DES in the DDF's export.

### E9.2 Loading a ref

**Deliverables:** `repo`, `schema`, `load`, rule files and the
website's templates read through an `fs.FS`; a commit's tree is one
(`history.Tree`); `load.At(rp, rev)` loads a commit. Nothing changes
for the working tree.

**Check it yourself:** `make test` → loading the example's HEAD tree and
its clean checkout give the same graph, entity by entity; `make
acceptance` unchanged.

### E9.3 The comparison and `diff`

**Deliverables:** `internal/diff`: entities matched by ID, typed field
and body comparison, derived values, non-entity files (D3–D5); the
command with D1's refs, `--scope`, `--exit-code` and the text output
(D9).

**Check it yourself:** in the example, `prov diff 72bd09e 5a845df` →
Evidence's subtypes retyped, the components and DOC-0006/7 added, the
requirements' `component` set; `prov fmt --all` after reordering a
file's keys → `prov diff` shows nothing.

### E9.4 Diff templates

**Deliverables:** `templates/diff/<name>.tmpl` and the built-in text
output as a template over the same change model (D6), with their DES;
a template that doesn't render is exit 2 before anything is written,
as `validate`'s.

**Check it yourself:** `prov diff 72bd09e 5a845df --output
summary.md` with a project template → the same changes as the text
output, in Markdown.

### E9.5 The rendered diff

**Deliverables:** `--output html[=file]` (D7): each side exported in
memory without stamps, pages compared by block and word, one
self-contained file stamped with both refs' commits and content hashes
and the binary's version; unchanged blocks folded; overridable by
`templates/diff/html.tmpl` (D6). Images are compared by their git object
hash, not their bytes, and a page's rendered bytes are dropped once it
is compared, so two sides cost little more than one (Matt, 2026-11-18).

**Check it yourself:** edit a word in REQ-0002 and open the HTML →
REQ-0002's page with the word struck and its replacement marked, and
DOC-0006's matrix row marked the same.

### E9.6 The example's pull-request summary

**Deliverables:** in `provenance-example`, its own PR: a
`templates/diff/pr-changes.md.tmpl` and a Validate step writing
`diff origin/main...HEAD` to the run's summary page and the HTML as an
artifact (once released, E9.7).

**Check it yourself:** the template renders in acceptance against the
two pinned merges.

### E9.7 Epic close-out

**Deliverables:** the `diff` reference and a reviewing-changes recipe
on the website; the epic merged into `main` in each repository; release
`v0.8.0-alpha`; the example's and the DDF's workflows pinned to it, with
the PR summary step on.

**Check it yourself:** the release's `SHA256SUMS` verifies; a pull
request on the example shows its changes on the run's summary page.

## Epic 10 — History in rules

> **Status: closed 2026-11-30**, released as `v0.9.0-alpha`; the
> example's and the DDF's Validate workflows are pinned to it. Decisions
> agreed with Matt 2026-11-20; git's behaviour
> reviewed in E10.1, and the design is DES-0058. Outlined 2026-10-25 (H1–H5). Revised with Matt
> after Epic 9:
> - H1 is a per-entity list of changes, not a new operator, and
>   `last_changed` is its newest change, not a number;
> - a change's date is its author date (H3);
> - the rule decides what clears a flag (H8);
> - approval is recorded as data until `sign` (H9, H10).
>
> The plan is carried on the epic branch.

**Goal:** a rule can ask what changed when. The first case is stale
evidence. Evidence tested its protocol as it was, so a later change to
the protocol leaves it stale until it is re-run or the change is
justified. That is USR-0023's re-review flag, in the link's direction
only. The second case is approval. A protocol must be approved after
its last change to its content and before the test is run. `sign`
(a new commit leaves a signed entity unsigned, REQ-0115) and
`release tag` (content frozen after release, REQ-0051) ask the same
question of other entities, and build on this epic.

```yaml
# schema: Evidence gains
- name: justifications            # rows: date, reason
- name: current_as_of
  type: calculated
  formula: "MAX(execution_date, justifications[].date)"

# rules/evidence-current.yaml
severity: warning
message: "the protocol it executed has changed since it was run or justified"
from: VerificationEvidence
where:
  field: tests                    # the protocol…
  where:
    field: changes                # …has a change…
    where:
      - any_of:                   # …to its content…
          - {field: fields, operator: equals, value: procedure}
          - {field: fields, operator: equals, value: steps}
      - field: date               # …after the evidence was run or justified
        operator: greater_than
        value_of: ^^current_as_of
```

**What is there to build on:**

| Already there | From |
| --- | --- |
| The entities each first-parent commit changed, read once, when asked | E3.4, G7 (`history.Log`) |
| Uncommitted changes against HEAD | `history.Status` |
| The shallow-clone error, for export | DES-0023 |
| A typed comparison of an entity at two sides, where formatting and moves are no change | Epic 9 (DES-0055) |
| Sub-queries over list rows, with `^name` and aggregation | DES-0015 |

What's missing is history as data the grammar can read.

### Decisions (agreed with Matt 2026-11-20)

| # | Decision | Agreed | Why |
| --- | --- | --- | --- |
| H1 | How history is read | **Every entity has a built-in list, `changes`, newest first: one row per first-parent commit that changed its values.** A row holds `commit` (the SHA), `date` (H3), `author`, `subject`, and `fields`, the fields whose values the change touched (`body` for the text). **`last_changed` is the newest row**, read as a link is: `last_changed.date` in a formula, a sub-query in a condition. There's no revision number: git has none. Two changes are ordered as git orders commits: `commit` values compare by first-parent ancestry, so `greater_than` means "descends from". These names work like `id` and `type`: built in, not written in the file. *Matt, 2026-11-20.* | One entry into history answers many questions: any change after a date, a change to particular fields (REQ-0051's "content fields"), who made it, and how often. The grammar already runs sub-queries over rows. |
| H2 | Which commits | **The first-parent history of the commit being validated.** A merge into `main` is one change on `main`. A change not yet committed is the newest row, with no commit and no date until it is committed. *As proposed.* | First-parent history is what export's last-changed stamp already uses (DES-0023). Using today's date for an uncommitted change would give a different result each day (Rule 6). |
| H3 | A change's date | **The author date of the newest commit that actually made the change, found by following a merge into the branch it merged,** as a day in the author's time zone. A protocol edited on Nov 17 in a pull request merged on Nov 20 changed on Nov 17. So a justification written in that pull request on Nov 18 is after the change. *Matt, 2026-11-20, pending E10.1's review of what git and GitHub record for each way of merging.* | The merge's own date would be after anything written in the pull request, so nothing written there could ever be current. Author dates can be set to anything. A commit date is the claim a git history makes, and the record's date is the claim the author makes. |
| H4 | History it can't read | **If a condition reads `changes` or `last_changed` in a shallow clone, or outside a git repository, `validate`, `export` and `diff` stop with exit 2,** naming `fetch-depth: 0`. Projects that never use them keep running in shallow clones. *As proposed.* | Read from a shallow clone, history would make every entity look new. A gate that passes or fails silently is worse than one that stops. |
| H5 | What counts as a change | **A change to any of the entity's own values, compared as `diff` compares them (DES-0055).** Reformatting, moving or renaming a file is no change. A derived value (calculated or query field) never counts on its own. A rule narrows to fields with `fields`. *As proposed.* | `fmt` or a reorganisation must not make every record that verified the moved files stale. One meaning of "changed" for `diff` and rules. |
| H6 | Export's revision stamps | **Unchanged in this epic:** a page's last-changed stamp and revision history keep DES-0023's text comparison. *As proposed.* | Keeps the epic to rules. |
| H7 | Where the names work | **Everywhere the grammar does: rules, query blocks, query fields, calculated fields and `--scope` files, with history read only when one of them uses it (G7).** A `diff` side at a commit reads history up to that commit. `MAX` and `MIN` read dates as well as numbers. *As proposed.* | DES-0015 is one grammar. A report can then list stale evidence, not just the gate. |
| H8 | What clears a flag (USR-0023) | **The rule says what clears it; Provenance supplies the history.** The example clears stale evidence by re-running the test (a newer `execution_date`) or by a dated justification. Every later change to the protocol's content needs a newer one. Editing the evidence for any other reason doesn't clear it. *Matt, 2026-11-20.* | Clearing a flag is then a deliberate act the project defines, not a side effect of any edit. |
| H9 | Approval before signatures | **Until `sign`, an approval is a record's own data: an `approvals` list of rows, each holding approver, date and meaning.** Rules check it as they check justifications: the latest approval comes after the protocol's last content change, and evidence was executed on or after that approval. A change to `status` or `approvals` isn't a content change, because the rule names the content fields. An approval row is a statement a person committed, and the row's commit author shows who committed it. It is not a Part 11 signature. *Proposed 2026-11-20, for Matt.* | The rules can be written and tested now, against the history they need, without waiting for `sign`. |
| H10 | What `sign` will replace | **The `sign` epic makes signatures facts of the same shape, rows with a signer, a date, a meaning and the commit signed, so moving to them changes `approvals` to `signatures` in the rules and nothing else.** That epic also settles squash merges against a signature's commit (DES-0040). *Proposed 2026-11-20, for Matt.* | The rules written now stay valid. Only where approval is recorded moves, from what a person typed to what was cryptographically signed. |

### Scenarios

E10.1 checks each scenario against git and GitHub, records it in the DES, and each becomes a test: a synthetic git repository built by the test for the unit tests, and the example's own history for acceptance. "Stale" means `evidence-current` reports the evidence.

| # | Scenario | Expected |
| --- | --- | --- |
| S1 | Protocol changed, evidence not re-run, no justification | Stale |
| S2 | Protocol changed, then re-run (a newer `execution_date`) | Current |
| S3 | Protocol changed, then a justification dated after it | Current |
| S4 | A second protocol change after S3's justification | Stale again |
| S5 | A protocol change and its justification in one pull request, merged with a merge commit | Current (H3: the change's date is its own commit's, not the merge's) |
| S6 | S5, squash-merged | Stale unless the justification is dated on or after the merge day: GitHub's squash commit is authored by whoever merged, dated when merged (E10.1) |
| S7 | S5, rebase-merged | Current: rebasing keeps author dates |
| S8 | A pull request that merged `main` into itself before merging | Only the pull request's own changes are its changes |
| S9 | The protocol reformatted (`fmt`), or its file moved | No change |
| S10 | Only the protocol's `status` or `approvals` changed | No content change |
| S11 | Evidence edited for another reason (a typo in `notes`) | Still stale (H8) |
| S12 | Protocol content changed after its latest approval | `approval-current` reports the protocol |
| S13 | Evidence executed before the protocol's latest approval | `evidence-after-approval` reports the evidence |
| S14 | A change reverted in a later commit | Two changes; the revert is a change too |
| S15 | Protocol edited but not committed | A change with no date: date rules see it once committed |
| S16 | A commit backdated with `--date` | Taken at its author date. The DES records it as a limit: a git history is a claim, which `sign` makes verifiable |
| S17 | The change and the justification on the same day, or authored in different time zones | Same day counts as after (`greater_than` is false). Each date is a day in its author's time zone |
| S18 | A shallow clone, or no git repository | Exit 2, naming `fetch-depth: 0` (H4) |

**Settled while building:**

| Topic | Settled |
| --- | --- |
| Git and GitHub, reviewed | Test pull requests 39–42 in the example, merged into a scratch branch: a merge commit is authored and dated by whoever merged, and the branch's commits keep their author dates on its second parent. A rebase merge keeps author dates and rewrites committers. A squash merge is one commit authored by whoever merged and dated when merged, so the changes it squashes have no date of their own. A branch that merged its base into itself made no change itself in that merge. DES-0058 records the table, and recommends merge commits or rebase merges where rules compare dates. (E10.1) |
| A change's commit, date and author | `commit` is the commit on the history being validated: the merge, for a merged branch. `date`, `author` and `subject` come from the newest commit on the merged side whose values for the entity differ from those at each of its parents, so a merge of the base into the branch is passed over. (E10.1) |
| An uncommitted change | A row with no commit and no date: a comparison of a blank fails, so date rules see it once committed. (E10.1) |
| The example's history | The example already holds the case: VER-0002 gained its steps on 2026-10-18, after EVD-0002 was run on 2026-08-11, so no new commit was needed. Its protocols entered git a month after their evidence's fictional execution dates, as an import would, so a change row says whether it added the entity (`kind: added` or `changed`) and the rules count only `changed` (DES-0058, 2026-11-21). Both protocols are approved on 2026-11-18, after every change to their content; EVD-0001 is justified on 2026-11-19, and EVD-0002 is left stale on purpose. (E10.2) |
| The fourth rule | `execution-not-in-future`: an execution date after the author date of the commit that set it (Matt, 2026-11-20). (E10.2) |
| The pin | The rules name `changes`, which `v0.8.0-alpha` doesn't have, so the example's Validate fails on its epic branch until the release, and the pin moves to the epic branch with the implementation (E10.4), not before. (E10.2) |
| Where the comparison lives | `diff`'s value and text comparison moved to `internal/compare`, which `diff` aliases, so `load` can give `history` a `Values` that compares two versions of some files without an import cycle. Each source gained `Parse`. (E10.3) |
| Schemas at old commits | Each version is typed by its own schema, read once per version of `schema/` (`history.DirKey`, from the tree's object hashes). Where an old commit's schema doesn't load today, as the example's first commits' don't, its entities are compared as written and the fields are the names written differently. (E10.3) |
| Cost | The example's 34 first-parent commits, side branches included, take about 0.2 s; read only when asked (`History.Changes`). (E10.3) |
| The names | `schema.Changes` and `schema.LastChanged`, built-in lists like `code_blocks` and reserved the same way. The graph adds their facts the first time a compiled condition, formula or query field names one (`NewGraphWith`, `query.History`); without git, naming one is `ErrNoHistory`. `last_changed.date` reads its one row in a formula. (E10.4) |
| Commits and dates | A commit is a Datalog value of its own kind: shown as its hash, ordered by its first-parent position, never equal to a string. `max` and `min` read dates (`YYYY-MM-DD`) in formulas and aggregations; dates and numbers together have none. (E10.4) |
| Templates | Through a calculated field (`changed_on: last_changed.date`), not names in the template data, which is built for every page and would read the history on every export. DES-0058 says so. (E10.4) |
| A shallow clone | The example's rules read history, so `validate` in a shallow clone of it now stops with exit 2, naming `fetch-depth: 0`; the acceptance step that ran validate in one expects that, and runs it without those rules. (E10.4) |
| The pin | On the example's `task/E10.2-example` commit until that PR merges into its epic branch; then on the epic branch. (E10.4) |
| The scenarios | S1–S17 and S19 run as `validate`'s tests over repositories `historytest` builds commit by commit, with the example's four rules (S18 is acceptance's, E10.6). S2 found that `execution-not-in-future` as first written compared the date with every change that ever set it, so evidence run again tripped it on its first record; it now counts the changes made on or after the date and reports none (example, DES-0058). (E10.5) |
| History it can't read | Already the case from E10.4: a shallow clone is history's `ShallowError`, naming `fetch-depth: 0`; no git repository is `query.ErrNoHistory`; both stop `validate` (exit 2) at the first rule reading history. Export of the example reads none and carries on. E10.6 adds the test and acceptance step for each, and the DDF's Validate fetches the whole history. A linked worktree inside the checkout (`git worktree add`, as an agent's `.claude/worktrees/`) had every entity read twice, as `content/duplicate-id`, because the walk stopped only at a `.git` folder; it now skips any folder holding `.git`, file or folder: a worktree, a submodule or a nested clone (DES-0006). (E10.6) |
| Close-out | The example's epic was squash-merged into its `main`, so the pinned `6ea3e8c` wasn't on it and CI on provenance's `main` couldn't fetch it. The pin moved to the example's `main` (`340562c`, the same tree), and the golden site's revision rows now show that one commit. A squash merge dates every change it carries the merge day, as DES-0058 warns; the example's rules report the same as before. Built-in fields are listed on one website page, Concepts → Built-in fields. (E10.7) |
| Requirements | REQ-0142 (changes in conditions) and REQ-0143 (stale dependent records), both tracing USR-0023, implemented by DES-0058; DES-0015 and DES-0016 cite them. (E10.1) |

### Order

| Task | Builds on it |
| --- | --- |
| E10.1 Design and git's behaviour | everything: S6 and S8 decide H3's details |
| E10.2 The example's approvals and justifications | the fixture for E10.4–E10.6 |
| E10.3 Changes by value | H5, before any rule reads them |
| E10.4 `changes` and `last_changed` | the names in the grammar |
| E10.5 The scenarios | S1–S17 as tests |
| E10.6 History it can't read | H4, S18 |
| E10.7 Close-out | docs, release |

### E10.1 Design and git's behaviour

**Deliverables:**
- A review of what git and GitHub record for merge commits, squash merges and rebase merges: author and committer, their dates and time zones. It uses a scratch repository for git, and test pull requests on a scratch branch of the example for GitHub. The findings settle S6 and S8.
- Then a DES for history as data (H1–H5, H7) with the scenarios and their outcomes, and the limits (S16).
- DES-0015 gains the names, and DES-0012 dates in `MAX` and `MIN`. DES-0023 notes H6. DES-0040 notes H10.
- USR-0023 traced through a requirement for stale records, linked to REQ-0051 and REQ-0115.

### E10.2 The example's approvals and justifications

**Deliverables:** in `provenance-example`:
- `approvals` and `justifications` on the protocol and evidence types;
- three rules: `evidence-current`, `approval-current` and `evidence-after-approval`;
- a run of commits that leaves VER-0002 changed after EVD-0002 was run, so EVD-0002 is reported;
- the explanation in `README.md`.

The pin moves to the epic branch.

### E10.3 Changes by value

**Deliverables:** `history` finds which entities a commit changed, and which of their fields, by comparing values (H5) as `diff` does. A merge's changes are dated by the commits that made them (H3). DES-0023's text comparison stays for export (H6).

**Check it yourself:** in the example, `provenance fmt --all` then a commit adds no row to any entity's `changes`, and neither does moving a file.

### E10.4 `changes` and `last_changed`

**Deliverables:**
- the names in the grammar, formulas and templates, read only when used;
- `commit` values ordered by ancestry;
- `MAX` and `MIN` over dates;
- `diff` sides at a commit read history up to it;
- acceptance: the example's rules report EVD-0002, and adding a justification dated today in the working tree and committing it clears it.

### E10.5 The scenarios

**Deliverables:** a test helper that builds a git repository commit by commit, with author dates, merges, squashes and rebases. S1–S17 are tests over it.

### E10.6 History it can't read

**Deliverables:**
- exit 2 naming `fetch-depth: 0` when a condition reads history in a shallow clone, or outside a git repository (H4);
- the DDF's Validate fetches full history;
- a linked worktree inside the checkout is not read as content (DES-0006).

**Check it yourself:** `git clone --depth 1` the example, then `provenance validate` exits 2 with the message. In a full clone, `git worktree add .claude/worktrees/wt`, then `provenance validate` reports what it did before, with no `content/duplicate-id`.

### E10.7 Epic close-out

**Deliverables:**
- a stale-evidence and approval recipe on the website;
- the epic merged into `main` in each repository;
- release `v0.9.0-alpha`;
- the example's and the DDF's workflows pinned to it.

## Epic 11 — Identity and `rename`

> **Status: closed 2026-12-18**, in one pull request per repository;
> released as the next tag once merged. Built as designed, with what
> building it settled written back to the DDF: `new` hashes HEAD and the
> git user after the contents, so two branches' skeletons don't collide;
> `--scope` takes an entity's ID; a reference already at the merge base
> when the ID named no entity is neither's and stays.
>
> **Proposed 2026-11-30, revised with Matt 2026-12-18.** An
> entity's identity is its file name, not its ID, and IDs stay how
> entities refer to each other. That replaced a `uid:` field in every
> file (2026-11-30) and rename events in a signed ledger (2026-12-02):
> a file name needs nothing written in the file, can't be copied with
> the file, and is already unique within a folder, so two branches
> adding entities no longer collide in git. All decided; `fmt` names
> every file by its identity (Matt, 2026-12-18).

**Goal:** an entity keeps one identity for life, whatever its ID.
`provenance rename REQ-0001 REQ-0101` rewrites every structured
reference to the ID (REQ-0014, DES-0008), so a duplicate ID created by
a merge can be fixed (DES-0007). History, export stamps, `diff` and,
later, signatures follow the identity, so a rename hides no stale
evidence and leaves no signature stale.

Where IDs are written in the example: link fields in frontmatter, and in
list rows; `[[ID]]`, `[[ID#tag]]` and `![[ID]]` in Markdown (90, 6 and 1);
CSV link cells (`anomalies.csv` and `complaints.csv` name REQ-0001–0003);
condition values in query blocks, rules and schema query fields (none
yet). Comments and prose also name IDs, some of them the DDF's.

**Identity**

| # | Decision |
| --- | --- |
| I1 | An entity's identity comes from its file name, whatever its folder: a name of twelve lower-case hex digits (I2) is the identity; any other name's identity is the first twelve hex digits of the SHA-256 of `provenance-identity-v1`, a NUL and the name, so `REQ-0005.md` is `3f9a…` before and after `fmt` renames it to that (I4). Nothing is recorded and anyone can recompute it. History keyed by identity reaches back before this epic, where a file's name was its ID. Two files with one identity anywhere in the repository is an error, `content/duplicate-identity`. A row of a CSV file has no file of its own: its identity is its ID column (DES-0053). (Matt, 2026-12-18) |
| I2 | A new entity's file is named by twelve lower-case hex digits, `REQ/3f9a1c07b2e4.md`, with no prefix: the folder already groups a type's files, and the name says nothing the file contradicts if its type or ID changes. The digits are the start of the SHA-256 of the component code and the file's contents when it is named, so naming is deterministic (Rule 6). Lower case, because macOS and Windows file systems ignore case. Twelve digits make any collision among 10,000 entities about one in five million; one is reported by I1. A name of hex digits never looks like an ID, which has a prefix and a hyphen. (Matt, 2026-12-18) |
| I3 | `provenance new <Type>` writes a new entity's file, named by I2, in the type's folder (its `id_prefix`, or `--dir`), with the next ID or, for a type with manual IDs, the one given. (Matt, 2026-12-17) |
| I4 | `fmt` names every entity file by its identity. A new file, one not in HEAD, is named by I2, from its contents: by its name, two branches' `REQ-0006.md` would be named alike. A committed file whose name isn't twelve hex digits is named by I1, from its name, so its identity doesn't change. `fmt --check` lists files not so named, so a repository's first `fmt --all` renames its files, each a 100% rename to git, and changes no entity. (Matt, 2026-12-17 and 2026-12-18) |
| I5 | A type's schema says how its IDs are made: `ids: auto` (the default), `PREFIX-NNNN` numbered in its series (DES-0007); or `ids: manual`, a lower-case name the author writes, unique in the repository, such as `catastrophic` for a severity level, so `severity: catastrophic` reads without looking anything up. (Matt, 2026-12-18) |
| I6 | Two versions of an entity are compared with each link resolved to its target's identity, so renaming a target changes no entity that links to it: no row in its `changes`, no stale evidence. `sign` signs the same form, so a rename leaves signatures valid. |
| I7 | A file renamed in one change with its entity otherwise unchanged gives the entity a new identity, and its history starts again: a warning, `content/identity-changed`, says to keep the file's name. |

**Rename**

| # | Decision |
| --- | --- |
| R1 | Structured references are rewritten. Plain-text mentions of the ID (prose, comments) stop the command: it changes nothing, lists each mention with its file and line, and exits 1. `--include-text` rewrites them too; `--skip-text` leaves them. (Matt, 2026-11-30) |
| R2 | `rename` writes the files and does not commit, like `fmt`; the user reviews and commits. REQ-0014's "in one commit" becomes "in one change". |
| R3 | `rename` never renames a file: its name gives the entity's identity (I1). A file named by its old ID, `REQ-0005.md`, is renamed by `fmt` (I4) without its identity changing. (Matt, 2026-12-18, reversing 2026-11-30) |
| R4 | History follows the identity (I1). |
| R5 | Renaming an entity read from a CSV file, or an ID a CSV cell names, is refused, naming the file, since Provenance never writes those files (DES-0053). `--include-csv` rewrites the file anyway. (Matt, 2026-11-30) |
| R6 | REQ-0015 (released IDs frozen) waits for `release tag`, which adds the refusal. |
| R7 | `diff` pairs entities by identity, so a rename shows as one entity renamed. |
| R8 | The entity to rename is named by its ID or, when two entities share it, by its identity: `rename 3f9a1c07b2e4 --next`. |
| R9 | `--next` gives the next free number in the type's series, free on the branch `--against` names as well, the one a pull request merges into. |
| R10 | **A duplicate ID is fixed before it merges.** `content/duplicate-id` on a pull request's merge commit names both entities, their identities and the side each came from, and says to rename the branch's: on the branch the ID means one entity, so every reference to it is renamed. (Matt, 2026-12-18) |
| R11 | **A duplicate already merged.** Each reference to the ID meant, on the side of the merge that wrote it, that side's entity. A reference in a file identical to one parent's means that parent's entity; in a file both sides changed, the side that wrote its line (blame through the merge); one already at the merge base, what it meant there. One written in the merge commit, later, or not yet committed is ambiguous: `rename` changes nothing, lists them, and exits 1; `--leave-ambiguous` leaves them naming the entity that keeps the ID. (Matt, 2026-12-18) |

**Tasks**

| Task | What |
| --- | --- |
| E11.1 Design | A new DES for identity (I1–I7); DES-0006, DES-0007, DES-0008, DES-0038, DES-0055 and DES-0058 amended; REQ-0014 to "one change"; R1–R11 |
| E11.2 Identity | Identity from file names; `content/duplicate-identity` and `content/identity-changed`; history, export stamps and `diff` keyed by identity; links resolved to identities when comparing (I6, R7) |
| E11.3 New entities and ID schemes | I2 names; `provenance new`; `fmt` naming every entity file (I4); `ids: auto` and `ids: manual`. The example, the DDF and the starters each get their `fmt --all` renames; the example's severity and occurrence levels move to manual IDs; each repository its own PR |
| E11.4 The reference index | Every place an ID is written, with its file and line, from what the parsers already record; plain-text mentions found apart; each reference attributed to the side of a merge that wrote it (R11) |
| E11.5 `rename` | The command: each reference rewritten in place, so nothing else in a file changes; `--check`; R1, R5, R8 and R9; the duplicate-ID message (R10) and the merged case (R11); refusals and exit codes |
| E11.6 Close-out | Acceptance on the example: a rename (`validate` clean, `diff` shows one entity renamed, EVD-0002 still stale) and a duplicate from two branches fixed both ways; docs; release |

## Epic 12 — `verify artifact`

> **Status: closed 2026-12-18**, in one pull request per repository.
> Proposed and agreed with Matt 2026-12-18 (A1–A7). The release key is
> made by Matt, with `tools/releasekey`, before the next release: until
> the secret is set and its public key is built in, the publish job
> stops at signing.

**Goal:** anyone holding a Provenance binary can show it is a release's,
untouched, with the binary itself (`provenance verify artifact`) or with
nothing of Provenance's (`sha256sum -c`, `minisign -V`, `gh attestation
verify`). The binary's hash is its validation identity (REQ-0063), so a
user validating it needs to trust the manifest the hash is checked
against, not only the hash.

**Decisions** (Matt, 2026-12-18)

| # | Decision |
| --- | --- |
| A1 | The manifest and its signature are downloaded from the release by default; `--manifest` (and `--signature`) for a machine with no network. |
| A2 | ed25519 in minisign's format, `SHA256SUMS.minisig`, its trusted comment naming the release; plus a GitHub build provenance attestation for each binary and the manifest. |
| A3 | Trusted keys: the release keys built into the binary, or the one `--key` gives, for an auditor who holds it apart. |
| A4 | The private key is the secret `RELEASE_SIGNING_KEY` in a protected `release` environment that only the publish job enters. Every build signs with a throwaway key and checks it. |
| A5 | A development build has no release: it fails (exit 1) unless `--manifest` is given. |
| A6 | Exit 0 the file is the release's; 1 it isn't, or can't be shown to be; 2 a tool or usage error, no network among them. `--json`. |
| A7 | Release keys are the same ed25519 family `sign` will use, but they are not people's keys and sign no records. |

**Tasks**

| Task | What |
| --- | --- |
| E12.1 Design | DES-0025 with A1–A7; REQ-0144 (the manifest is signed); ASA-0016 assuring it with REQ-0063 and REQ-0067; DES-0019's row |
| E12.2 Signed manifest | `internal/artifact`: minisign keys and signatures, the manifest, the built-in keys; `tools/releasekey` and `tools/signmanifest`; the release workflow signs, checks and attests |
| E12.3 `verify artifact` | The command: defaults, overrides, the failures and exit codes, `--json`; unit tests against minisign's own vectors and a test server |
| E12.4 Close-out | Acceptance with a throwaway key; CLAUDE.md; the website's page on checking a binary and the CLI reference |

## Epic 13 — Signatures and signed commits

> **Proposed and agreed with Matt 2026-12-19.** The first of three
> signing epics: this one is offline, with a passphrase key; SSO (OIDC)
> and organisation certificates (X.509) follow. It settles DES-0040's
> open question (squash merges) by binding a signature to content, not
> to a commit. **Revised with Matt 2026-12-25:** one rule for every
> commit, whoever or whatever makes it and wherever it is hosted, and
> the project's own (K2), which closes O1; the approval key's file (K4);
> what deleting a signature does (S9); rules that read commits (K5); and
> approvals checked from content and the ledger alone, never from commits
> (S1, R1). The schema and rules are approved too (S11). One sign-off can
> cover many entities (S12), and records the history it was made on (S13).

**Goal:** Part 11 electronic signatures kept as plain files in the
repository: `provenance sign REQ-0005 --meaning approved --role qa`
records an approval that can't be edited, forged or moved to another
record without detection, and that `validate` and `sign verify` check
offline. An entity's `status` is calculated from its signatures, so
approving needs no second commit, and deleting an approval returns the
entity to draft (S9). A project's rules can ask that every commit is
signed with a key on an approved signer record, so git's history shows
whose key made each change.

```text
sign REQ-0005 --meaning approved --role qa      (passphrase, every time)
  → .signatures/<entry hash>.json               (a new file; never edited)
      items: each identity and its fingerprint  (one entity, or many: S12)
      commit, meaning, role, signer
      prev: the ledger's heads                  (deleting an earlier entry breaks it)
      proof: the signer's signature + an RFC 3161 timestamp
```

**Decisions** (Matt, 2026-12-19; S1, S4, S8, S9, R1, G1, G2, K1–K5, C1 and O1 revised, and S11–S13 added, 2026-12-25)

No entity type is built in (REQ-0002), and a check a project's rule can make
is a rule (REQ-0036). Built in is what a rule can't do: the ledger, checking
signatures and timestamps, who counts as a signer, and that the rules
themselves are approved.

| # | Decision |
| --- | --- |
| S1 | A signature binds the entity's identity and its content fingerprint, and records the commit as context. It counts on every commit where the fingerprint is the same, so a squash merge, a rebase or a rename leaves it valid, and it can't be moved to another entity (§11.70). No check of whether an approval counts looks a commit up (*Matt, 2026-12-25*); a missing commit is reported apart from it (S13). REQ-0115 becomes "a change to its content leaves it unsigned". |
| S2 | The fingerprint covers every field except calculated ones, its links resolved to identities (I6); a document's also covers the identities its queries returned (Q7). No field is left out by the schema (`signed: false` was dropped): a signed record changes only by being signed again. `status` is a calculated field over `signatures`, so a content change returns it to draft by itself, and `obsolete` is a signature meaning like `approved`. |
| S3 | Three epics: this one offline, with a passphrase key; then OIDC device flow; then X.509, after a spike on reaching platform keystores with `CGO_ENABLED=0`. |
| S4 | Signers are entities of a type the project defines; its schema names it the signer type and names the fields holding the signer's keys, by use, and roles, and the role and meaning that approve a signer (G2) and those that approve the configuration (S11): `signer: {approval_keys: …, commit_keys: …, roles: …, approved_by: {role: …, meaning: …}, configuration_approved_by: {role: …, meaning: …}}`. The names of the fields, roles and meanings are the project's. `signatures[].signer` is a link to the signer's entity. A signer is anyone or anything whose key signs: a person, an automated agent or a git host, with no kind of its own and no rules of its own; what it may approve is its roles'. The mark leaves room for a login identity (OIDC) beside the keys, for the SSO epic. |
| S5 | Each ledger entry carries an RFC 3161 timestamp from an authority the project configures: trusted time, and an outside witness of the ledger's heads. The network is needed to sign, never to check. |
| S6 | Meanings are a project enum. The export shows each signature's name, date and time, meaning and role (§11.50). |
| S7 | Signing happens on the pull request's branch: the signer commits the entry, and `validate` at the merge gate checks it (REQ-0108). |
| S8 | `signatures` is a built-in field: one row per current, verified signature (signer, date, meaning, role, commit). `commit` is what the entry recorded, for a reader: after a squash it may name a commit no longer there, so rules compare a signature's date, and `commit_in_history` says whether it is (S13). Of one signer's signatures in one role and meaning on the same content, the row is the newest, so signing again replaces a commit that is gone. The example's `approvals` become `signatures` (H10). |
| S9 | A signature is withdrawn by a new entry, never by deleting one. Deleting an entry that a later one names is reported (`prev`). Deleting the newest isn't, and that is accepted: a deleted approval returns the entity to draft, and git's history still shows the deletion. *Known limit:* deleting the newest entry when it is a withdrawal makes the approval it withdrew count again, and when it approved taking a role or a key from a signer, gives it back. |
| S10 | `validate` checks every entry; `sign verify` reports each (0 all valid, 1 a failure, 2 a tool error; `--json`). |
| S11 | **The project's configuration is approved like an entity.** The schema and rules decide what a signature means, so an edit to the `status` formula could make unapproved entities look approved. The configuration is one thing to sign: `.component`, `schema/`, `rules/` and `templates/`, with one fingerprint over their paths and contents (DES-0022's form), so a file edited, added or deleted leaves it unapproved. The entry approving it also lists each file's path and hash, so `validate` names the files that differ from what was approved, whatever happened to the commits since. `diff`, which lists these files by path today, shows their changed lines, so a reviewer sees them beside the statuses and pages they change (DES-0055, DES-0056). **It has a role of its own:** the one S4's `configuration_approved_by` names, with its meaning, separate from the role that approves signers. The project names the role, the starter ships an example, and Provenance fixes no name. One holder's signature is enough, and one person may hold both roles, so a one-person project works. **`validate` reports a configuration that isn't approved, once the project has a ledger.** This one check is built in, because a rule can't protect itself: whoever edits the rules could delete it. Which role and meaning count comes from the ledger, never from the edited files: the founding entry records both roles and their meanings, and each entry approving a configuration records them anew for the next. A first signer who doesn't hold the configuration role approves a signer who does. So nobody can name their own role in the schema and then approve that edit. *Matt, 2026-12-25: that the epic covers this, that templates are included, that it has a role of its own, and the whole-ledger limit below. The rest is proposed.* *Known limits:* someone who holds the role can approve a bad change; the two roles separate duties but don't lock each other out, since whoever approves signers can grant the configuration role, themselves included, and whoever approves the configuration can change which role approves signers, though either leaves a signed entry in the ledger; deleting the newest approval and restoring the files it replaced isn't reported (S9); and deleting the whole ledger, or replacing it with one founded by another key, looks like a new project, which nothing inside the repository can disprove. So `validate` and the exported site name the founding entry, for a reader to compare with a copy kept elsewhere, and the workflow that runs `validate` is the organisation's to protect (C1). |
| S12 | **One sign-off can cover many entities.** An entry lists each one's identity and fingerprint, under one meaning, role, signature and timestamp, so 200 entities need one passphrase. `sign` takes named entities, those changed since a ref, or all of them. A sign-off only records what someone approved; the project's formula still decides, entity by entity, what is enough, such as one signature in each role. Approvers needn't sign the same set, no sign-off of everything is ever expected, and editing one entity returns only that one to draft. A withdrawal names the entry and which of its entities it withdraws. **A removal can be signed off too:** the entry lists the entity's identity as removed. The ledger remembers each signed entity, its ID and its type, so a rule can report one that is gone until its removal has the signatures the rule asks for, counted as the formula counts them; the starter ships the rule. **The signer sees the list before the passphrase is asked for,** with what changed in each entity since the newest approval of it, as `diff` shows it. The ledger holds fingerprints, not text, so the earlier text is read from the commit that approval recorded; when that is gone (a squash, a shallow clone) or doesn't hold the approved text, `sign` says so and shows the entity whole. *Matt, 2026-12-25: the itemised sign-off, that the formula decides, and that the sets may differ. The details are proposed.* *Known limits:* an entity never signed can be deleted unreported; so can a signed one whose only entry is the ledger's newest and is deleted with it (S9); an entity restored exactly as it was approved is approved again, as when an edit is reverted; and Provenance shows the list but can't prove it was read. |
| S13 | **A sign-off records the history it was made on.** Its `commit`, inside what is signed and timestamped, is the commit whose content was approved. A commit's hash covers all the history before it, so changing any earlier commit, its author or its message included, leaves the recorded commit out of the history. Whether an approval counts still depends on content alone (S1): `commit_in_history` is a fact about it, true when the commit is HEAD or an ancestor of it by any parent, not only the first, and never merely because git still has the object. **The starter ships a rule, switched on, that reports each signature that counts whose commit isn't in the history**; a project that squashes or rebases after approval deletes it, and that edit needs approval (S11). `sign` reads what it signs from HEAD, not from the working tree, and refuses an entity, or configuration, with uncommitted changes, or the recorded commit wouldn't hold what was signed; other uncommitted files, new ledger entries among them, don't matter. In a shallow clone, reading `commit_in_history` stops with exit 2 and says to fetch the whole history, as `changes` does (DES-0058): it never passes unchecked. *Matt, 2026-12-25: that the commit is recorded, that it doesn't decide approval, and the starter's rule. The details are proposed.* *Known limits:* what comes after the newest recorded commit isn't covered until the next sign-off, the commit adding the entry included; a false history joined to the real one by a merge leaves the recorded commit in place, so this rule doesn't see it, but K2's does (K3); a squash or rebase merge of a branch with sign-offs on it, or amending or rebasing after signing, is reported like tampering, and cleared by signing again. Git's hash is SHA-1 in most repositories: git and go-git detect the known collision attacks, but it is weak, so it is evidence of the history and never what an approval rests on, which is the fingerprints. |
| R1 | An entry records the role signed as; it counts only if the signer held that role when they signed, which the ledger alone answers: an entry that approves a signer's entity also records the keys and roles it approves, so they are covered by the approver's signature, and a signer's keys and roles at any time are those of the newest such entry timestamped before it. A later change of role or key leaves earlier signatures counting, and an edit to a signer's entity has no effect until it is approved. The fingerprint of the signer's entity would not be enough: after a squash, no new clone holds the version it names. *Revised 2026-12-25, replacing the role held at the signing commit; how the ledger answers it is proposed, for Matt.* Formulas and rules can count distinct signers, so one person with two roles can't satisfy both. |
| G1 | A key belongs to one signer and one use, ever: one recorded for two signers, or as both a commit key and an approval key, anywhere in the ledger, is an error (§11.100(a)). |
| G2 | A signer's keys and roles count only once their entity is signed with the role and meaning the signer type's `approved_by` names (S4), by a signer who holds that role (§11.100(b)). A signature on it in any other role or meaning approves nothing, so a signer without that role, such as an automated agent, can't approve another. The ledger's first entry is a founding entry, signed by the first signer in that role, and records `approved_by` and `configuration_approved_by` for what follows; after it, only an approved configuration changes it (S11). *`approved_by`, and keys named by use, are proposed 2026-12-25, for Matt.* |
| G3 | A key is revoked on its signer's entity; signatures timestamped after its revocation don't count (§11.300(c)). |
| K1 | Two keys per person: one that signs their commits (SSH, or GPG from E13.9), and a passphrase key that signs their approvals, which `sign` asks for every time. Each counts only for its own use: a commit key can't sign an approval, nor an approval key a commit (S4). That either key has a passphrase is the organisation's procedure (§11.300); Provenance doesn't try to prove it. Hardware keys, which could prove it, are left for later. |
| K2 | **Every commit is signed with a key on an approved signer record: a project's rule, not a built-in check.** The rule reports each commit with no `signer` (K5), and the starter ships it; a project sets its severity, narrows it or deletes it like any other. It is one rule for every commit: nothing in it depends on who or what made the commit, on whether it is a merge, or on the git host. An automated agent (a Claude Code session, a bot), or a git host that signs the merges made on its website, passes by having a signer record like anyone else's, with a role that approves nothing. What is verified is the signer; a commit's author name stays a claim, as its date is (DES-0058). A host's signature shows that the host made the merge, not who asked for it. *Revised 2026-12-25, Matt, replacing the author's own key, the exception for a host key on merge commits, and the report of one-parent commits the host signed. That it is a project's rule is proposed, for Matt.* |
| K3 | A project names, in `.component`, the commit its signed history starts at. The query on commits (K5) returns every commit in HEAD's history, by any parent, that can't be reached from the start commit, whatever its date and whichever side of a merge it is on. So a false history merged in beside the real one, with a first commit of its own or forked from a commit before the start, is reported by K2's rule however it is dated. A start commit that isn't in the history stops `validate` with an error, and a shallow clone with exit 2, as `changes` does. With none named the query returns nothing, so a new project validates clean before anyone has a key. A project can name several, so that importing another repository, or merging an unsigned branch begun before the start, accepts that history by naming its last commit; adding one changes the configuration, so it needs approval (S11). *Tightened 2026-12-25: Matt expects a false history to be caught; how is proposed.* *Known limits:* false commits signed with an approved key pass, traceable to that key's signer (a rule on K5's facts reports a borrowed author's name); and a project that deletes K2's rule isn't covered. |
| K4 | The approval key is a file locked with its passphrase, on the signer's own computer and never in the repository. A forgotten passphrase can't be recovered: the key is revoked and a new one registered, and what it signed before still counts (G3). Signing by login (OIDC) isn't in this epic. |
| K5 | **A project's rules can read its commits.** Rules already read `changes` (DES-0058): the commit, date, author's name, subject and fields of each change to an entity. That leaves out the author's email, the committer, the signer, the parents and the full message; commits that touch no entity, such as one to a rule; and, on a merged branch, every commit but the newest that changed the entity. A query on commits adds these, building on `changes` and using its names for the same facts, so a project can write K2, and detect what K2 lets through: a commit whose author isn't its signer, a squash made by a git host (one parent, signed by a signer with the role the project gives its host), or a message without the structure it asks for, such as a line naming the model an AI used. Provenance supplies the facts and the project writes the rules; none is built in, and nothing depends on the git host. *Known limits:* a squash made locally is an ordinary commit and can't be told apart (DES-0058). A host makes its squash after the pull request's checks have passed, so a rule first reports it on `main`, and goes on reporting it, since only rewriting history removes it; turning squash merges off at the host prevents it (C1). *Matt, 2026-12-25.* |
| O1 | *Closed 2026-12-25, Matt:* commits made by an automated agent follow the same rule as everyone's (K2). |
| C1 | What a regulation asks of the organisation rather than the tool (access to the git host, how pull requests are merged, since a squash keeps none of the branch's signed commits, who can change the workflow that runs `validate`, a copy of the founding entry's hash kept outside the repository, the signature policy, the certification to FDA, the identity provider's monitoring) is listed on a website page, with templates. |

**Tasks**

| Task | What |
| --- | --- |
| E13.1 Design | DES-0039, DES-0040 and DES-0041 rewritten; new DESs for the fingerprint and for signed commits; DES-0019's rows for any new command (key generation); REQ-0113 and REQ-0115 reworded; new REQs for S11 (with REQ-0034), S12, S13, R1, G1–G3, K5 and the export's manifestation; which version of a signer record a commit is checked against, so the commits that add the first signer and each new one can pass, and what revoking a key does to commits, whose dates are claims; the approval key file's place and format (K4); the points and the parallel-branch cases below; the ledger (its list of entities, S12) and fingerprint formats written out byte by byte with a reference verifier, as DES-0025 is |
| E13.2 Fingerprint | The canonical typed form, links resolved to identities, calculated fields left out, documents' query results |
| E13.3 Filtered rows in formulas | `signatures[meaning = "approved", role = "qa"]` in a formula, and counting distinct values, so `status` can be calculated |
| E13.4 Signers and keys | The signer type's mark in the schema (S4); key generation, into a locked file (K4); G1–G3 |
| E13.5 Ledger and `sign` | Entries, one file each named by its hash, `prev` naming the heads, each listing one or more entities and their fingerprints (S12) and the commit they were read from (S13); a signer's keys and roles recorded by the entry that approves them, and looked up by timestamp (R1); the founding entry; withdrawal; `sign` with its passphrase prompt |
| E13.6 Timestamps | An RFC 3161 client; checking a timestamp offline; the authority configured per project |
| E13.7 Commits in rules | K5: a query on commits, those K3's start commits don't reach, built on the history `changes` reads and naming `commit`, `date`, `author` and `subject` as it does, with the author's email, committer, number of parents and whole message besides; an operator that tests text against a pattern; a violation that names a commit instead of a file, in every report format |
| E13.8 Signed commits | A commit's `signer`, a link to the signer's entity: its SSH signature (SSHSIG) checked against signers' commit keys, blank when it has none that counts; K2's rule. Tests merge in a false history with its own first commit, and one forked from before the start, each as the merge's first and second parent, backdated, and unsigned or signed with an unapproved key: every false commit is reported (K3) |
| E13.9 GPG commit signatures | `signer` for commits signed with GPG (OpenPGP) keys. GitHub signs the merges made on its website with one, so K2's rule reports them until this is built |
| E13.10 Approved configuration | S11: signing the configuration, each file's hash in its entry; `validate`'s check of it, naming the files that differ; `diff` showing the changed lines of its text files, in every output (DES-0055, DES-0057); `approved_by` and `configuration_approved_by` carried by the ledger; the founding entry named by `validate` and the exported site; each way round it tried, with the limits as tests too |
| E13.11 Signing many entities | S12: `sign` for named entities, those changed since a ref, or all; the list and its changes shown before the passphrase; removals signed off, and withdrawals of some of an entry's entities |
| E13.12 Signatures as facts; the example signed | `signatures` rows, with `commit_in_history` (S13); removed entities that were signed, with their signatures, as rows a rule can read (S12); the starter's rules for both; the Signature Presence rule (REQ-0048) back; the example's protocols with a calculated `status`, its signers, its approved configuration and its signed history; its own commit rules (K5): K2's, an author who isn't the signer, a host's squash and a message's structure; signatures on the exported pages; the starter's signer type, with an example of each role S4 names, and K2's rule |
| E13.13 Close-out | `sign verify`; acceptance; the website's signing and compliance responsibilities pages; release |

**As built** (2026-12-26, all tasks in one go at Matt's request)

- **A revoked key.** A revocation can carry an earlier date: approvals dated
  from then on stop counting. A commit by a revoked key passes only when an
  approval timestamped before the revocation shows it existed. *Matt.*
- **Pull request checks.** `validate --commits-from` checks the merged files
  and the branch's own commits. *Matt.*
- **`not_matches`** joins `matches`, so a rule can report a message without
  the line it asks for.
- **A set that changes what a document shows.** Approving a protocol changes a
  document listing what is approved, so `sign --changed-since`
  leaves that document out and name it, to be signed next.
- **A record shown by its own approval** can never be signed:
  `signature/unsettled`.
- **The verifier** is `scripts/verify_ledger.py`, written out in DES-0040 and
  the website's cookbook.
- **What each role signs** (2026-12-30, *Matt*, reviewing the website). The
  signer type's `signs:` gives each role and meaning a query over what it may
  sign, which can leave out what is already approved. `sign --all` is gone,
  and `sign roles` lists the roles, their holders and what each signs.

**Points for E13.1 to settle** (2026-12-25; settled in DES-0039–0041 and
DES-0060–0062, 2026-12-26)

- **Signers from the ledger alone (R1).** The requirement: no check of an
  approval depends on commits. To settle: what an entry approving a signer's
  entity records, byte by byte; two entries with the same timestamp; and
  whether revoking a key (G3) needs more than approving the signer's entity
  without it, such as a date before the approval.
- **Schema changes and existing approvals.** An entity's fingerprint covers its
  values, not the schema's. A new optional field, a new rule or a new formula
  leaves approvals counting: the configuration's own approval answers for what
  the values mean. A change to how an entity's values are read, such as a
  field's type or a field becoming calculated, changes the fingerprint, and
  those entities are signed again. The design says which changes do.
- **Starting.** A new project has no ledger, so nothing asks for approval and it
  validates clean. The founding entry starts it: the configuration is then
  reported until someone with its role approves it, who can be the first signer.
- **Withdrawals** name the exact entry they cancel, so a new approval made at
  the same time on another branch stands.
- **Removed entities in rules (S12).** They have no file, so no type to query:
  how a rule names them, and counts their signatures by role as a `status`
  formula does.
- **Images.** An image replaced under the same file name changes what a reader
  sees but no field, so the fingerprint has to cover the content of the
  images an entity shows.
- **Pull request checks.** GitHub's check a temporary merge commit that GitHub
  makes and signs, with a message of its own: say what a project's
  commit rules make of it, or which commit CI should check.

**Changes and approvals on parallel branches, merged.** Each entry is its own
file, so entries never conflict, and an approval counts when the merged
content is what was approved. Git's behaviour in B1–B7 was tried on 2026-12-25
with stand-in files; the outcomes are what the design must give, each a test. The
gate has to check the merged result, since each branch can pass alone.

| # | On the two branches | Git conflict | Outcome |
| --- | --- | --- | --- |
| B1 | Different entities, each changed and approved | No | Both approvals count |
| B2 | One entity, the same content, approved on both | No | Both count; one signer twice is one distinct signer (R1) |
| B3 | Approved on one, edited on the other | No | Draft |
| B4 | Different fields edited, and approved, on each | No, unless the lines are close together | Draft: nobody approved the combination |
| B5 | The same line edited differently, and approved, on each | Yes, in the entity's file | Resolved to exactly one side's content, that side's approval counts; otherwise draft |
| B6 | Two entries that follow the same earlier one | No | Both count, and the next entry's `prev` names both |
| B7 | An approval withdrawn on one, a new approval on the other | No | The new approval counts, the withdrawn one doesn't |
| B8 | A document approved on one, an entity its query returns added on the other | No | The document is draft (S2) |
| B9 | A signer's entity approved on one, that signer signing on the other | No | Not counted on that branch alone; counted once merged, when timestamped after the signer's approval |
| B10 | A role taken from a signer on one, that signer signing in it afterwards on the other | No | Not counted once merged |
| B11 | The configuration changed, in different files, and approved, on each | No | Reported until the combination is approved: nobody approved it (S11) |
| B12 | The configuration changed and approved on one, an entity approved on the other | No | Both count, unless the change alters how the entity's values are read |
| B13 | An entity deleted and its removal approved on one, edited on the other | Yes, git asks whether to keep the file | Kept: judged by its content, and the removal doesn't count; deleted: the removal counts |
| B14 | A sign-off of many entities on one, one of them edited on the other | No | Only the edited one is draft (S12) |

A squash merge or a rebase in place of the merge gives the same outcomes. The
starter's rule on `commit_in_history` then reports the branches' sign-offs, and
a merge commit's not (S13). Tried on 2026-12-25 with git: a merge commit keeps
the recorded commit in the history; a squash, a rebase, an amended commit and a
changed author name earlier in the history each remove it.

## Later epics (outline)

Detailed task breakdowns are written when the preceding epic closes. Proposed
order after Epic 2, with the reason it comes where it does:

1. **Architecture groundwork** — Epic 3, detailed above (closed 2026-10-28).
2. **`fmt`** — Epic 4, detailed above (closed 2026-11-01).
3. **`init`** — Epic 5, detailed above (closed 2026-11-01).
4. **CSV-backed entity types** — Epic 6, detailed above (closed 2026-11-11).
5. **Section and item references** — Epic 7, detailed above (closed 2026-11-15).
6. **Query fields and type inheritance** — Epic 8, detailed above (closed
   2026-11-17).
7. ~~**`report`**~~ — *dropped 2026-11-17:* coverage is the DHF's own
   documents (query blocks, query fields, counts, templates) and rules;
   a change in coverage between refs is `diff`'s.
8. **`diff`** — Epic 9, detailed above (closed 2026-11-19).
9. **History in rules** — Epic 10, detailed above (closed 2026-11-30). Before `sign` and
   `release tag`, whose rules (REQ-0115, REQ-0051) are built on it.
10. **`rename`** — Epic 11, with identity, detailed above (closed 2026-12-18). ID rewrite across links, wikilinks, tagged references,
   query filters and query fields.
11. **`verify artifact`** — Epic 12, detailed above (closed 2026-12-18).
12. **Signatures and signed commits** — Epic 13, detailed above.
13. **SSO signing** — OIDC device flow, the identity provider's record of a
   fresh login as the proof.
14. **Certificate signing** — X.509 from the platform keystore, with
   revocation proof at signing (REQ-0117); starts with a spike on keystores
   without cgo.
15. **`component add/update/remove`** — submodules and composed-graph
   validation.
16. **`release tag`** — gate plus bill-of-materials; released content becomes
   queryable, and Content Frozen After Release returns as a query.
17. **Change orders** — signing an ECO's change set (ISO 13485 §7.3.9).
18. **Long-term signatures** — re-timestamping and a post-quantum second
   signature (SLH-DSA), for records kept for a device's lifetime (USR-0007).
19. **`serve` + HTTP API + editor** — starting with the TipTap round-trip
   fidelity spike deferred from High-Level Design §4.7 (now DES-0037). Last because it's a
   thin client over everything above.
20. **`plugin`**.
