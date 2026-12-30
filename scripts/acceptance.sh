#!/usr/bin/env bash
# Acceptance steps: run the built binary against the pinned provenance-example
# checkout. Every task adds steps for the behaviour it introduces.
#
# Run via `make acceptance`, which builds the binary, prepares the checkout and
# sets PROV and EXAMPLE_DIR.
set -euo pipefail

PROV=${PROV:?PROV must point at the provenance binary}
EXAMPLE_DIR=${EXAMPLE_DIR:?EXAMPLE_DIR must point at the provenance-example checkout}
GOLDEN_DIR=${GOLDEN_DIR:?GOLDEN_DIR must point at testdata/golden}
VALIDATE_DIR=${VALIDATE_DIR:?VALIDATE_DIR must point at testdata/validate}
VIOLATIONS_DIR=${VIOLATIONS_DIR:?VIOLATIONS_DIR must point at testdata/violations}

failures=0

# Commits these steps make are unsigned whatever the machine's git signs,
# so the example's commit-signed rule reports each of them.
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false

# The JUnit reports are checked against Jenkins' junit-10.xsd with xmllint
# (libxml2-utils on Debian and Ubuntu).
if ! command -v xmllint >/dev/null; then
	echo "acceptance needs xmllint: install libxml2-utils (apt) or libxml2 (brew)" >&2
	exit 2
fi
SCHEMAS_DIR=$(cd "$(dirname "$0")/../testdata/schemas" && pwd)
SCRIPTS_DIR=$(cd "$(dirname "$0")" && pwd)

# sarif_dev replaces the binary's version in a SARIF report with dev, as
# the golden reports have it (make golden-update).
sarif_dev() {
	sed -E '/"name": "provenance",/{n;s/"version": "[^"]*"/"version": "dev"/;}' "$1"
}

# expect <exit-code> <extended-regex> <command...>
# Runs the command, then checks its exit code and that its combined
# stdout/stderr matches the regex (an empty regex skips the output check).
expect() {
	local want_code=$1 pattern=$2
	shift 2
	local output code=0
	output=$("$@" 2>&1) || code=$?

	local problem=""
	if [ "$code" -ne "$want_code" ]; then
		problem="exit code $code, want $want_code"
	elif [ -n "$pattern" ] && ! grep -Eq -- "$pattern" <<<"$output"; then
		problem="output does not match /$pattern/"
	fi

	local shown=${*/#$PROV/prov}
	if [ -z "$problem" ]; then
		echo "ok    $shown"
	else
		echo "FAIL  $shown: $problem"
		sed 's/^/      | /' <<<"$output"
		failures=$((failures + 1))
	fi
}

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

cd "$EXAMPLE_DIR"

# S0.2: the binary runs inside the example repository.
expect 0 '^  export +'                    "$PROV" --help
expect 0 '^provenance '                   "$PROV" version
expect 0 '^commit: [0-9a-f]{40}$'         "$PROV" version
expect 0 '^go: go[0-9]'                   "$PROV" --version

# E1.1: exporter registry and output folder.
expect 0 '^exported website to _site$'    "$PROV" export website
expect 0 '<h1>NeuroPulse Implantable Stimulator System \(NEURO\)</h1>' cat _site/index.html
expect 0 '^exported website to _site$'    "$PROV" export website
expect 2 '^export: pdf is not available in this release$'  "$PROV" export pdf
expect 2 '^export: docx is not available in this release$' "$PROV" export docx
expect 2 '^export: unknown format "latex"' "$PROV" export latex
mkdir -p "$WORK/notmine" && touch "$WORK/notmine/x"
expect 2 'not empty and has no \.provenance-export marker' "$PROV" export website --out "$WORK/notmine"
expect 0 '^x$'                            ls "$WORK/notmine"
cd REQ  # repository root is found from a subfolder; --out is relative to the working directory
expect 0 '^exported website to \.\./_site$' "$PROV" export website --out ../_site
cd ..

# E1.2: entity discovery and parsing.
"$PROV" export website >/dev/null
for id in USR-0001 USR-0002 REQ-0001 REQ-0002 REQ-0003 DES-0001 negligible serious critical \
	improbable occasional frequent RSK-0001 VER-0001 VER-0002 EVD-0001 EVD-0002 ECO-0001 DOC-0001 DOC-0002; do
	expect 0 ">$id<"                      cat _site/index.html
done
expect 0 '<h2>Verification Evidence</h2>' cat _site/index.html
cp REQ/b8ad0486cc07.md REQ/copy.md
expect 2 '^export: duplicate entity ID REQ-0001 in REQ/b8ad0486cc07\.md and REQ/copy\.md$' "$PROV" export website
rm REQ/copy.md

# E1.3: schema loading and default entity pages. (Requirement has a project
# template since E1.6, so the built-in page is checked on a Design.)
"$PROV" export website >/dev/null
expect 0 '<tr><th>status</th><td>approved</td></tr>'  cat _site/entities/DES-0001.html
expect 0 '<tr><th>order</th><td>1</td></tr>'          cat _site/entities/DES-0001.html
expect 0 'A control loop running on the implant'       cat _site/entities/DES-0001.html
expect 0 'The system shall automatically adjust'       cat _site/entities/REQ-0001.html
expect 0 'href="entities/REQ-0001.html"'               cat _site/index.html
sed -i.orig '0,/type: string/s//type: strnig/' schema/Requirement.yaml
expect 2 '^export: schema/Requirement\.yaml:[0-9]+: field "title": unknown type "strnig"' "$PROV" export website
mv schema/Requirement.yaml.orig schema/Requirement.yaml

# E1.4: links, reverse links and list fields.
"$PROV" export website >/dev/null
expect 1 ''                               grep -q '^verified_by:' REQ/b8ad0486cc07.md
# REQ-0001's file never names VER-0001, so any link to it on the page comes
# from the derived verified_by facet (whichever template renders the page).
expect 0 'href="VER-0001\.html"'            cat _site/entities/REQ-0001.html
expect 0 'verifies <a class="ref" href="REQ-0001\.html"' cat _site/entities/VER-0001.html
expect 0 '<th>implemented_by</th><td><a class="id" href="REQ-0001\.html"' cat _site/entities/USR-0001.html
# A reverse_name is labelled by its link's reverse_friendly_name (DES-0010),
# and shown as written without one, as implemented_by above.
expect 0 '<th>Mitigates</th><td><a class="id" href="RSK-0001\.html"' cat _site/entities/DES-0001.html
expect 0 '<td>BES-2201</td>'                cat _site/entities/EVD-0001.html
expect 0 '<td>PCP-0087</td>'                cat _site/entities/EVD-0001.html
sed -i.orig 's/^  - REQ-0001$/  - REQ-9999/' DES/8a630df71096.md
expect 0 '^exported website to _site$'    "$PROV" export website
expect 0 'REQ-9999</span> <span class="unresolved">unresolved</span>' cat _site/entities/DES-0001.html
mv DES/8a630df71096.md.orig DES/8a630df71096.md

# E1.5: Markdown and wikilinks.
"$PROV" export website >/dev/null
expect 0 'Editing <a class="ref" href="REQ-0001\.html"[^>]*>REQ-0001</a> anywhere' cat _site/entities/DOC-0001.html
expect 0 'ceiling is <a class="ref" href="REQ-0002\.html"[^>]*>Single-fault amplitude ceiling</a>' cat _site/entities/DOC-0001.html
expect 0 '<section class="embed" data-entity="REQ-0003" data-type="Requirement">' cat _site/entities/DOC-0001.html
expect 0 'The pulse-generator ASIC shall enforce' cat _site/entities/DOC-0001.html
expect 0 '<h2><span class="section-number">[0-9.]+</span> Scope</h2>' cat _site/entities/DOC-0001.html
cp DOC/4637e000393f.md "$WORK/DOC-0001.md"
printf '\n![[DOC-0001]]\n' >> DOC/4637e000393f.md
expect 2 '^export: DOC/4637e000393f\.md: embed cycle DOC-0001 → DOC-0001$' "$PROV" export website
cp "$WORK/DOC-0001.md" DOC/4637e000393f.md

# E1.6: project templates and site-level overrides.
"$PROV" export website >/dev/null
expect 0 '<article class="requirement" id="REQ-0001">' cat _site/entities/REQ-0001.html
expect 0 '<h2><span class="section-number">[0-9.]+</span> Implements</h2>' cat _site/entities/REQ-0001.html
expect 0 '<h1 class="requirement-title">'   cat _site/entities/REQ-0003.html
expect 0 '<table class="fields">'           cat _site/entities/DES-0001.html
expect 0 '<h3 class="requirement-title"><span class="section-number">[0-9.]+</span> <span class="req-id">REQ-0003</span>' cat _site/entities/DOC-0001.html
expect 0 '<header class="dhf-header">'      cat _site/entities/DES-0001.html
expect 0 'class="dhf-intro"'                cat _site/index.html
expect 0 ''                                 sh -c "tr -d '\r' < templates/style.css | cmp - _site/style.css"
mv templates/style.css "$WORK/style.css"
expect 0 '^exported website to _site$'      "$PROV" export website
expect 1 ''                                 cmp -s _site/style.css "$WORK/style.css"
expect 0 '<header class="dhf-header">'      cat _site/index.html
mv "$WORK/style.css" templates/style.css
cp templates/_layout.tmpl "$WORK/_layout.tmpl"
sed -i 's/{{template "content" .}}/{{template "content" .}/' templates/_layout.tmpl
expect 2 '^export: templates/_layout\.tmpl:[0-9]+: ' "$PROV" export website
cp "$WORK/_layout.tmpl" templates/_layout.tmpl

# Lists naming their type with of: — a built-in type, an enum or a record.
# The Equipment record gives rows to both kinds of evidence.
"$PROV" export website >/dev/null
expect 0 '<li>IEC 62304</li>'               cat _site/entities/DES-0001.html
expect 0 'test, analysis'                   cat _site/entities/REQ-0002.html
expect 0 '<th>Serial number</th>'           cat _site/entities/EVD-0001.html
expect 0 '<td>BES-2201</td>'                cat _site/entities/EVD-0001.html
expect 0 '<th>serial_number</th>'           cat _site/entities/VAL-0001.html
expect 0 '<td>CER-0310</td>'                cat _site/entities/VAL-0001.html
expect 0 '<th>Cause</th>'                   cat _site/entities/RSK-0001.html
sed -i.orig 's/of: Equipment/of: Equipmnet/' schema/Evidence.yaml
expect 2 '^export: schema/Evidence\.yaml:[0-9]+: field "equipment_used": unknown list item type "Equipmnet"' "$PROV" export website
mv schema/Evidence.yaml.orig schema/Evidence.yaml

# E1.8: query blocks. DOC-0001's Requirements section embeds the approved
# requirements in order; the result is live, so an uncommitted status change
# shows on the next export; a bad block fails at its file and line.
"$PROV" export website >/dev/null
DOC_FLAT="tr -d '\\n' < _site/entities/DOC-0001.html"
expect 0 '<h2><span class="section-number">[0-9.]+</span> Requirements</h2><p>[^<]*</p><div class="query"><section class="embed" data-entity="REQ-0001" data-type="Requirement">.*</section><section class="embed" data-entity="REQ-0002" data-type="Requirement">' sh -c "$DOC_FLAT"
expect 0 '^1$' sh -c "grep -o 'data-entity=\"REQ-0003\"' _site/entities/DOC-0001.html | wc -l"  # only the ![[REQ-0003]] embed
sed -i.orig 's/^status: approved/status: draft/' REQ/c28503eae445.md
"$PROV" export website >/dev/null
expect 1 '' grep -q 'data-entity="REQ-0002"' _site/entities/DOC-0001.html
mv REQ/c28503eae445.md.orig REQ/c28503eae445.md
sed -i.orig 's/operator: equals/operator: "="/' DOC/4637e000393f.md
expect 2 '^export: DOC/4637e000393f\.md:[0-9]+: query block: unknown operator "=" \(valid operators: equals, not_equals, greater_or_equal, less_or_equal, greater_than, less_than, exists, missing, not_in, is_a, matches, not_matches\)$' "$PROV" export website
mv DOC/4637e000393f.md.orig DOC/4637e000393f.md

# E1.9: calculated fields. RSK-0001's row_rating is severity × occurrence
# per failure mode (critical = 5; improbable = 1, occasional = 3) and
# overall_risk_rating their maximum; both follow a changed score.
"$PROV" export website >/dev/null
RSK_FLAT="tr -d '\\n' < _site/entities/RSK-0001.html"
expect 0 'improbable</a></td><td>5</td>.*occasional</a></td><td>15</td>' sh -c "$RSK_FLAT"
expect 0 '<tr><th>Overall risk rating</th><td>15</td></tr>' sh -c "$RSK_FLAT"
sed -i.orig 's/^score: 3/score: 4/' OCC/32283667c38b.md
"$PROV" export website >/dev/null
expect 0 'occasional</a></td><td>20</td>' sh -c "$RSK_FLAT"
expect 0 '<tr><th>Overall risk rating</th><td>20</td></tr>' sh -c "$RSK_FLAT"
mv OCC/32283667c38b.md.orig OCC/32283667c38b.md

# E1.9a: multi-type query blocks. DOC-0002 selects Risk and Requirement in
# one block, ordered together by order (ties by ID); a field only Risk has
# is empty on requirements; a field neither has fails at its line.
"$PROV" export website >/dev/null
DOC2_ORDER="grep -o 'embed\" data-entity=\"[A-Z]*-[0-9]*\"' _site/entities/DOC-0002.html | tr -d '\\n'"
expect 0 '^embed" data-entity="REQ-0001"embed" data-entity="RSK-0001"embed" data-entity="REQ-0002"embed" data-entity="REQ-0003"$' sh -c "$DOC2_ORDER"
sed -i.orig 's/^order_by: order/where: {field: hazard, operator: exists}\norder_by: order/' DOC/bb427ea36d47.md
"$PROV" export website >/dev/null
expect 0 '^embed" data-entity="RSK-0001"$' sh -c "$DOC2_ORDER"
sed -i 's/field: hazard,/field: hazrd,/' DOC/bb427ea36d47.md
expect 2 '^export: DOC/bb427ea36d47\.md:[0-9]+: query block: neither Risk nor Requirement has a field "hazrd"$' "$PROV" export website
mv DOC/bb427ea36d47.md.orig DOC/bb427ea36d47.md

# E1.9b: per-query templates. DOC-0002 shows requirements through the named
# requirement-checklist template and RSK-0001 through risk-summary, while
# DOC-0001 keeps the full Requirement template; a missing template fails at
# the block's line; without templates: every result uses its default.
"$PROV" export website >/dev/null
DOC2_FLAT="tr -d '\\n' < _site/entities/DOC-0002.html"
expect 0 '<section class="embed" data-entity="REQ-0001" data-type="Requirement"><div class="checklist-item" id="REQ-0001">' sh -c "$DOC2_FLAT"
expect 0 '<section class="embed" data-entity="RSK-0001" data-type="Risk"><article class="risk-summary" id="RSK-0001">' sh -c "$DOC2_FLAT"
expect 0 '<h3 class="requirement-title"><span class="section-number">[0-9.]+</span> <span class="req-id">REQ-0001</span>' cat _site/entities/DOC-0001.html
mv templates/risk-summary.tmpl "$WORK/risk-summary.tmpl"
expect 2 '^export: DOC/bb427ea36d47\.md:[0-9]+: query block: unknown template "risk-summary": there is no templates/risk-summary\.tmpl' "$PROV" export website
mv "$WORK/risk-summary.tmpl" templates/risk-summary.tmpl
sed -i.orig '/^templates:/d; /^  Requirement: requirement-checklist/d; /^  Risk: risk-summary/d' DOC/bb427ea36d47.md
"$PROV" export website >/dev/null
expect 1 '' grep -q 'checklist-item' _site/entities/DOC-0002.html
expect 0 '<h3 class="requirement-title"><span class="section-number">[0-9.]+</span> <span class="req-id">REQ-0001</span>' cat _site/entities/DOC-0002.html
mv DOC/bb427ea36d47.md.orig DOC/bb427ea36d47.md

# E1.10: --scope. A Document scope renders that Document as the main page
# with only what it pulls in; an entity with nothing to pull in is alone, its
# links outside the scope plain IDs; a query file scopes to its results.
expect 0 "^exported website to $WORK/_doc\$" "$PROV" export website --scope DOC/4637e000393f.md --out "$WORK/_doc"
expect 0 '<h1>System Requirements Specification</h1>' cat "$WORK/_doc/index.html"
expect 0 '^DOC-0001\.html REQ-0001\.html REQ-0002\.html REQ-0003\.html $' sh -c "ls '$WORK/_doc/entities' | tr '\\n' ' '"
expect 0 '' "$PROV" export website --scope REQ/b8ad0486cc07.md --out "$WORK/_req"
expect 0 '^REQ-0001\.html$' ls "$WORK/_req/entities"
expect 0 '<span class="ref out-of-scope">USR-0001</span>' cat "$WORK/_req/index.html"
expect 0 '' "$PROV" export website --scope scopes/approved-requirements.yaml --out "$WORK/_q"
expect 0 '^REQ-0001\.html REQ-0002\.html $' sh -c "ls '$WORK/_q/entities' | tr '\\n' ' '"
expect 2 '^export: --scope nope\.yaml: no such file$' "$PROV" export website --scope nope.yaml --out "$WORK/_x"

# E1.11: git context and content hash. The footer's content hash is the one
# verify content prints; an uncommitted edit marks it -dirty. Committing an
# edit to a requirement DOC-0001 shows moves DOC-0001's last-changed commit;
# committing one to ECO-0001, which it neither shows nor cites, does not.
# (DES-0001 is cited, and DOC-0001 lists its citations since E1.13a.) The
# commits are made on a detached HEAD and dropped afterwards.
"$PROV" export website >/dev/null
HASH=$("$PROV" verify content)
expect 0 '^sha256:[0-9a-f]{64}$' echo "$HASH"
expect 0 "content hash <code>$HASH</code>" cat _site/entities/DOC-0001.html
expect 0 '' "$PROV" verify content --expected "$HASH"
expect 1 'does not match the expected sha256:0$' "$PROV" verify content --expected sha256:0
echo " " >> DES/8a630df71096.md
expect 0 "^$HASH-dirty\$" "$PROV" verify content
git checkout -q DES/8a630df71096.md
PIN=$(git rev-parse HEAD)
last_changed() { "$PROV" export website >/dev/null && grep -o 'last changed in <code>[0-9a-f]*' _site/entities/DOC-0001.html; }
BEFORE=$(last_changed)
# gc.auto=0: a commit must not start a background repack while an export
# reads the objects (the checkout is reused, so loose objects pile up).
gitc() { git -c user.name=Acceptance -c user.email=acceptance@example.com -c commit.gpgsign=false -c gc.auto=0 "$@"; }
sed -i 's/^order: 1/order: 1 /' ECO/28039314dce5.md && gitc commit -qam "Edit ECO-0001"
expect 0 "^$BEFORE\$" last_changed
sed -i 's/^order: 1/order: 1 /' REQ/b8ad0486cc07.md && gitc commit -qam "Edit REQ-0001"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" last_changed
expect 0 '<td>Edit REQ-0001</td>' cat _site/entities/DOC-0001.html
# Only what a page shows counts: the stylesheet is a separate file; a
# severity score shows on RSK-0001 through its calculated ratings.
AFTER=$(last_changed)
echo "/* tweak */" >> templates/style.css && gitc commit -qam "Restyle"
expect 0 "^$AFTER\$" last_changed
rsk_changed() { "$PROV" export website >/dev/null && grep -o 'last changed in <code>[0-9a-f]*' _site/entities/RSK-0001.html; }
sed -i 's/^label: Critical/label: Critical /' SEV/b8a4f515904d.md && gitc commit -qam "Edit critical"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" rsk_changed
echo "<!-- layout -->" >> templates/_layout.tmpl && gitc commit -qam "Edit layout"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" last_changed
git checkout -q --detach "$PIN"

# E1.12: captions and images. DOC-0001 captions two figures and a table
# where it uses them and refers to them with [[#id]]; the images are copied
# into the site. A figure captioned above the first takes number 1, and the
# references follow.
"$PROV" export website >/dev/null
expect 0 '<a class="ref xref" href="#caption-control-loop">Figure 1</a>' cat _site/entities/DOC-0001.html
expect 0 '<a class="ref xref" href="#caption-ecap-response">Figure 2</a>' cat _site/entities/DOC-0001.html
expect 0 '<span class="caption-number">Table 1</span> Stimulation amplitude limits by level\.' cat _site/entities/DOC-0001.html
expect 0 '<img src="\.\./assets/control-loop\.svg"' cat _site/entities/DOC-0001.html
expect 0 '<a class="ref xref" href="#caption-bench-setup">Figure 3</a>' cat _site/entities/EVD-0001.html
expect 0 '^bench-setup\.jpg control-loop\.svg ecap-response\.png evd-0001-profile-1\.svg evd-0001-pulse\.svg evd-0002-lead-open\.svg $' sh -c "ls _site/assets | tr '\\n' ' '"
expect 0 '' cmp assets/ecap-response.png _site/assets/ecap-response.png
cp DOC/4637e000393f.md "$WORK/DOC-0001.md"
python3 - <<'PY'
p = "DOC/4637e000393f.md"
s = open(p, newline="").read()
nl = "\r\n" if "\r\n" in s else "\n"
first = "![Closed-loop amplitude control]"
s = s.replace(first, nl.join(["![Bench](../assets/bench-setup.jpg)", "", "```caption", "kind: figure", "```", "", first]), 1)
open(p, "w", newline="").write(s)
PY
"$PROV" export website >/dev/null
expect 0 '<a class="ref xref" href="#caption-control-loop">Figure 2</a>' cat _site/entities/DOC-0001.html
expect 0 '<a class="ref xref" href="#caption-ecap-response">Figure 3</a>' cat _site/entities/DOC-0001.html
sed -i 's/^kind: table/kind: chart/' DOC/4637e000393f.md
expect 2 '^export: DOC/4637e000393f\.md:[0-9]+: unknown caption kind "chart" \(kinds: equation, figure, table\)$' "$PROV" export website
cp "$WORK/DOC-0001.md" DOC/4637e000393f.md
sed -i.orig 's|(\.\./assets/control-loop\.svg)|(../assets/missing.svg)|' DOC/4637e000393f.md
expect 2 '^export: DOC/4637e000393f\.md:[0-9]+: image assets/missing\.svg does not exist$' "$PROV" export website
mv DOC/4637e000393f.md.orig DOC/4637e000393f.md

# E1.13a: reference lists. DOC-0001's Document template lists what the page
# cites, with nothing added to its Markdown: internal entities, then the
# Reference entities in first-citation order, REF-0002 being cited only inside
# the embedded REQ-0003. REQ-0003's own page (Requirement template) lists
# nothing. Citing REF-0002 earlier moves it up. With DOC-0001 as the scope the
# REF- entities are outside it, listed as plain IDs. Without a _cite.tmpl
# (E1.13b), a cited entity is an input only of pages that list citations:
# editing REF-0002 moves DOC-0001's last-changed commit, not REQ-0003's.
"$PROV" export website >/dev/null
refs() { grep -o 'href="REF-000[0-9]\.html" title="[^"]*">REF-000[0-9]</a>)</li>' _site/entities/DOC-0001.html | grep -o 'REF-000[0-9]<' | tr -d '<' | tr '\n' ' '; }
expect 0 '^REF-0003 REF-0002 REF-0001 $' refs
expect 0 '<h3><span class="section-number">[0-9.]+</span> Internal</h3>' cat _site/entities/DOC-0001.html
expect 1 '' grep -q 'class="references"' _site/entities/REQ-0003.html
sed -i.orig 's/^repository updates what/repository (or [[REF-0002]]) updates what/' DOC/4637e000393f.md
"$PROV" export website >/dev/null
expect 0 '^REF-0002 REF-0003 REF-0001 $' refs
mv DOC/4637e000393f.md.orig DOC/4637e000393f.md
"$PROV" export website --scope DOC/4637e000393f.md --out "$WORK/doc" >/dev/null
expect 0 '<span class="ref out-of-scope">REF-0003</span>\)</li>' cat "$WORK/doc/index.html"
PIN=$(git rev-parse HEAD)
gitc rm -q templates/_cite.tmpl && gitc commit -qm "Drop _cite.tmpl"
req3_changed() { "$PROV" export website >/dev/null && grep -o 'last changed in <code>[0-9a-f]*' _site/entities/REQ-0003.html; }
BEFORE=$(req3_changed)
sed -i 's/^year: 2020/year: 2020 /' REF/f5c93d230c2e.md && gitc commit -qam "Edit REF-0002"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" last_changed
expect 0 "^$BEFORE\$" req3_changed
git checkout -q --detach "$PIN"

# E1.13b: citation templates. The example's _cite.tmpl shows each Reference
# as its number in DOC-0001's External list, linked to its page, and a label
# as a locator; other citations and [[ID#field]] render as without it.
# REQ-0003's own page numbers its own citations. Without _cite.tmpl the
# citations show their IDs again. _cite.tmpl is an input of pages that cite
# anything: editing it moves DOC-0001's last-changed commit, not REQ-0001's.
# With it, a cited entity is an input of every page citing it: editing
# REF-0002 moves REQ-0003's too.
"$PROV" export website >/dev/null
cites() { grep -o '\[<a class="ref" href="REF-000[0-9]\.html" title="[^"]*">[0-9]*</a>[^]]*\]' "_site/entities/$1.html" | sed 's/ title="[^"]*"//; s/<a class="ref" href="\(REF-000[0-9]\)\.html">/\1:/; s|</a>||' | tr '\n' ' '; }
expect 0 '^\[REF-0003:1\] \[REF-0002:2\] \[REF-0001:3, clause 7\] $' cites DOC-0001
expect 0 '^\[REF-0002:1\] $'          cites REQ-0003
expect 0 'single-fault conditions of \[<a class="ref" href="REF-0002\.html"' cat _site/entities/DOC-0001.html
expect 0 'The system-level ceiling is <a class="ref" href="REQ-0002\.html" title="[^"]*">Single-fault amplitude ceiling</a>' cat _site/entities/DOC-0001.html
expect 0 'decomposed from the user needs in <a class="ref" href="USR-0001\.html"' cat _site/entities/DOC-0001.html
mv templates/_cite.tmpl "$WORK/_cite.tmpl"
"$PROV" export website >/dev/null
expect 0 'approach evaluated clinically in <a class="ref" href="REF-0003\.html" title="[^"]*">REF-0003</a>\.' cat _site/entities/DOC-0001.html
expect 1 '' grep -q '\[<a class="ref"' _site/entities/DOC-0001.html
mv "$WORK/_cite.tmpl" templates/_cite.tmpl
PIN=$(git rev-parse HEAD)
req1_changed() { "$PROV" export website >/dev/null && grep -o 'last changed in <code>[0-9a-f]*' _site/entities/REQ-0001.html; }
BEFORE=$(req1_changed)
sed -i 's/^\[{{link/[{{- link/' templates/_cite.tmpl && gitc commit -qam "Edit _cite.tmpl"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" last_changed
expect 0 "^$BEFORE\$" req1_changed
sed -i 's/^year: 2020/year: 2020 /' REF/f5c93d230c2e.md && gitc commit -qam "Edit REF-0002"
expect 0 "^last changed in <code>$(git rev-parse --short=7 HEAD)\$" req3_changed
git checkout -q --detach "$PIN"

# E1 review: a query block lists entities without citing them, so DOC-0002's
# References, listed by identifier, are not numbered and it has no reference
# list. DES-0001 numbers its equation. Exporting from a linked worktree (git
# worktree add), whose objects are in the main repository, gives the same
# site.
"$PROV" export website >/dev/null
expect 0 '<li><a class="ref" href="REF-0001\.html" title="[^"]*">ISO 14971:2019</a></li>' cat _site/entities/DOC-0002.html
expect 0 '<li><a class="ref" href="REQ-0003\.html" title="[^"]*">REQ-0003</a></li>' cat _site/entities/DOC-0002.html
expect 1 '' grep -q 'class="references"' _site/entities/DOC-0002.html
expect 0 'as <a class="ref xref" href="#caption-control-law">Equation 1</a>' cat _site/entities/DES-0001.html
git worktree add -q --detach "$WORK/worktree" HEAD
(cd "$WORK/worktree" && "$PROV" export website --out "$WORK/from-worktree" >/dev/null)
"$PROV" export website --out "$WORK/from-checkout" >/dev/null
expect 0 ''                               diff -r "$WORK/from-checkout" "$WORK/from-worktree"
git worktree remove --force "$WORK/worktree"

# E2.2: validate reports every file it cannot load, each at its file and
# line, and exits 1: unparsable frontmatter, an id without a type, every
# copy of a duplicated ID, an unknown type, a schema problem (which skips
# the rules). Tool and usage errors exit 2. --out writes the report to a
# file; --path validates another repository.
expect 0 '^0 errors, 4 warnings$'          "$PROV" validate
cp REQ/c28503eae445.md REQ/copy.md
sed -i '2s/.*/id: frequent: x/' OCC/62ae86d7cee5.md
printf -- '---\nid: REQ-0099\ntitle: no type\n---\n' > REQ/half.md
expect 1 '^OCC/62ae86d7cee5\.md:2: error \[content/frontmatter\] invalid frontmatter: mapping values are not allowed in this context$' "$PROV" validate
expect 1 '^REQ/c28503eae445\.md:2: error \[content/duplicate-id\] duplicate entity ID REQ-0002, also in REQ/copy\.md \(REQ-0002\)$' "$PROV" validate
expect 1 '^REQ/copy\.md:2: error \[content/duplicate-id\] duplicate entity ID REQ-0002, also in REQ/c28503eae445\.md \(REQ-0002\)$' "$PROV" validate
expect 1 '^REQ/half\.md:2: error \[content/frontmatter\] frontmatter has an id but no type, so the file is not read as an entity$' "$PROV" validate
expect 1 '^4 errors, 4 warnings$'          "$PROV" validate
expect 1 '^validate: 4 errors, 4 warnings$' "$PROV" validate --output text="$WORK/reports/v.txt"
expect 0 '^4 errors, 4 warnings$'          tail -n 1 "$WORK/reports/v.txt"
git checkout -q -- OCC/62ae86d7cee5.md && rm REQ/copy.md REQ/half.md
sed -i 's/^type: Risk/type: Rsk/' RSK/b007d5274c11.md
expect 1 '^RSK/b007d5274c11\.md:3: error \[schema/unknown-type\] type "Rsk" is not declared in schema/ ' "$PROV" validate
git checkout -q -- RSK/b007d5274c11.md
sed -i 's/type: ApprovalStatus/type: AprovalStatus/' schema/Requirement.yaml
expect 1 '^schema/Requirement\.yaml:21: error \[schema/file\] field "status": unknown type "AprovalStatus"' "$PROV" validate
expect 1 '^22 rules not run: the schema has errors$' "$PROV" validate
git checkout -q -- schema/Requirement.yaml
expect 2 '^validate: unknown report "xml": not a format \(text, json, junit, sarif\)' "$PROV" validate --output xml
expect 2 '^validate: not in a Provenance repository' "$PROV" validate --path "$WORK"
cd "$WORK"
expect 0 '^0 errors, 4 warnings$'          "$PROV" validate --path "$EXAMPLE_DIR/REQ"
cd "$EXAMPLE_DIR"

# E2.3: schema conformance. Each entity is checked against its type and
# the schema against the DSL: an undeclared field, a value outside its enum,
# a required field not set, a key the DSL doesn't have (default: included),
# a value not of its type, an ID not of its type's form. Each exits 1 at its
# line; a declaration nothing uses is a warning only.
sed -i 's/^order: 1/order: 1\ncolour: red/' REQ/b8ad0486cc07.md
expect 1 '^REQ/b8ad0486cc07\.md:12: error \[schema/unknown-field\] Requirement has no field "colour" \(fields: ' "$PROV" validate
git checkout -q -- REQ/b8ad0486cc07.md
sed -i 's/^status: approved/status: aproved/' REQ/b8ad0486cc07.md
expect 1 '^REQ/b8ad0486cc07\.md:7: error \[schema/enum-value\] status: "aproved" is not one of ApprovalStatus: draft, in_review, approved, deprecated \(REQ-0001\)$' "$PROV" validate
git checkout -q -- REQ/b8ad0486cc07.md
sed -i '/^title:/d' REQ/b8ad0486cc07.md
expect 1 '^REQ/b8ad0486cc07\.md:2: error \[schema/required\] required field title is not set \(REQ-0001\)$' "$PROV" validate
git checkout -q -- REQ/b8ad0486cc07.md
sed -i 's/^\(    type: ApprovalStatus\)/\1\n    default: draft/' schema/Design.yaml
expect 1 '^schema/Design\.yaml:[0-9]+: error \[schema/unknown-key\] field "status": unknown key "default": fields have no defaults' "$PROV" validate
git checkout -q -- schema/Design.yaml
sed -i 's/^execution_date: .*/execution_date: 2026-13-04/' VER/8ea3a2d9d737.md
expect 1 '^VER/8ea3a2d9d737\.md:5: error \[schema/invalid-value\] execution_date: not a date \(YYYY-MM-DD\), got 2026-13-04 \(EVD-0001\)$' "$PROV" validate
git checkout -q -- VER/8ea3a2d9d737.md
sed -i 's/^id: DES-0001/id: DES-01/' DES/8a630df71096.md
expect 1 '^DES/8a630df71096\.md:2: error \[schema/id-format\] ID DES-01 is not DES-NNNN' "$PROV" validate
git checkout -q -- DES/8a630df71096.md
printf 'enum: Unused\nvalues: [a]\n' > schema/enums/Unused.yaml
expect 1 '^schema/enums/Unused\.yaml:1: warning \[schema/unused-enum\] enum Unused is not used by any field$' "$PROV" validate
expect 1 '^schema/enums/Unused\.yaml: error \[signature/configuration-unapproved\] added since the configuration was approved on ' "$PROV" validate
expect 1 '^1 error, 5 warnings$'               "$PROV" validate
rm schema/enums/Unused.yaml

# E2.4: content and links. validate renders the site as export does but
# reports every problem, each at its line: a query block that can't run, a
# missing image, a wikilink to no entity, a block this version can't
# render; export still stops at the first. A link field to an entity of a
# type its field doesn't allow is reported too.
sed -i '52s/operator: equals/operator: "="/' DOC/4637e000393f.md
sed -i '34s|../assets/ecap-response.png|../assets/missing.png|' DOC/4637e000393f.md
sed -i '65s/\[\[REQ-0002\]\]/[[REQ-0999]]/' DOC/4637e000393f.md
printf '\n```mermaid\ngraph TD\n```\n' >> DOC/4637e000393f.md
expect 1 '^DOC/4637e000393f\.md:34: error \[content/image\] image assets/missing\.png does not exist \(DOC-0001\)$' "$PROV" validate
expect 1 '^DOC/4637e000393f\.md:52: error \[content/query\] query block: unknown operator "="' "$PROV" validate
expect 1 '^DOC/4637e000393f\.md:65: error \[links/unresolved\] \[\[REQ-0999\]\]: no entity REQ-0999 \(DOC-0001\)$' "$PROV" validate
expect 1 '^DOC/4637e000393f\.md:[0-9]+: error \[content/unrendered-block\] mermaid block: ' "$PROV" validate
expect 1 '^4 errors, 4 warnings$'           "$PROV" validate
expect 2 '^export: DOC/4637e000393f\.md:52: query block: unknown operator "="' "$PROV" export website --out "$WORK/broken"
git checkout -q -- DOC/4637e000393f.md
sed -i 's/^  - USR-0001$/  - REQ-0002/' REQ/b8ad0486cc07.md
expect 1 '^REQ/b8ad0486cc07\.md:10: error \[links/target-type\] implements: REQ-0002 is of type Requirement, but implements links only to UserNeed \(REQ-0001\)$' "$PROV" validate
git checkout -q -- REQ/b8ad0486cc07.md
printf 'x\n' > templates/spare.tmpl
expect 1 '^templates/spare\.tmpl: warning \[content/unused-template\] named template spare is not chosen by any query block$' "$PROV" validate
rm templates/spare.tmpl

# E2.5: the grammar's sub-queries, ^name, value_of, missing and not_in.
# DOC-0003 lists what would fail each design review check: nothing while the
# example passes, but for REQ-0003's open verification (E2.6); a stale
# calibration row, or evidence run before the build it tested, appears in
# its section. The removed forms are reported with the form that replaced them.
"$PROV" export website >/dev/null
expect 0 '^10$'                           sh -c "grep -o 'class=\"query-empty\"' _site/entities/DOC-0003.html | wc -l"
sed -i 's/calibration_due_date: 2026-09-30/calibration_due_date: 2026-08-01/' VER/8ea3a2d9d737.md
sed -i 's/^build_date: 2026-08-06/build_date: 2026-08-20/' BLD/453aa10456e8.md
"$PROV" export website >/dev/null
DOC3_FLAT="tr -d '\\n' < _site/entities/DOC-0003.html"
expect 0 '[> ]Equipment calibration</h2>.*href="EVD-0001\.html".*[> ]Evidence before its build</h2>.*href="EVD-0002\.html".*[> ]Verification coverage</h2>' sh -c "$DOC3_FLAT"
expect 0 '^8$'                            sh -c "grep -o 'class=\"query-empty\"' _site/entities/DOC-0003.html | wc -l"
git checkout -q -- VER BLD
sed -i 's/^  field: equipment_used/  field: {list: equipment_used, subfield: calibration_due_date}/' DOC/c3e6d1a84681.md
expect 1 '^DOC/c3e6d1a84681\.md:[0-9]+: error \[content/query\] query block: \{list: L, subfield: S\} is now a sub-query: \{field: L, where: \{field: S, …\}\} \(DOC-0003\)$' "$PROV" validate
git checkout -q -- DOC/c3e6d1a84681.md

# E2.6: aggregation, and sub-queries on from. DOC-0003 lists REQ-0003 as
# unverified (a count over the verified_by reverse link); removing VER-0002's
# link adds REQ-0002 there and VER-0002 under protocols verifying nothing (a
# count over a link); a copied title puts both requirements under duplicate
# titles (another requirement, found by from, with an equal ^title).
"$PROV" export website >/dev/null
DOC3_FLAT="tr -d '\\n' < _site/entities/DOC-0003.html"
expect 0 '[> ]Verification coverage</h2><p>[^<]*<code>[^<]*</code>[^<]*</p><ul class="query"><li><a class="ref" href="REQ-0003\.html"' sh -c "$DOC3_FLAT"
sed -i '/^verifies:$/,+1d' VER/462bf77569d4.md
sed -i 's/^title: Amplitude ceiling — subsystem allocation/title: Single-fault amplitude ceiling/' REQ/e767acdaef6d.md
"$PROV" export website >/dev/null
expect 0 '[> ]Verification coverage</h2>.*href="REQ-0002\.html".*href="REQ-0003\.html".*href="VER-0002\.html".*[> ]Risk-benefit analysis</h2>' sh -c "$DOC3_FLAT"
expect 0 '[> ]Duplicate titles</h2>.*href="REQ-0002\.html".*href="REQ-0003\.html"' sh -c "$DOC3_FLAT"
git checkout -q -- VER REQ
sed -i 's/^  from: Requirement/  from: Requirment/' DOC/c3e6d1a84681.md
expect 1 '^DOC/c3e6d1a84681\.md:[0-9]+: error \[content/query\] query block: from: unknown type "Requirment" ' "$PROV" validate
git checkout -q -- DOC/c3e6d1a84681.md

# E2.7: transitive links and code_blocks. DOC-0003's decomposition-cycle
# and block-language sections are empty; making REQ-0003, which refines
# REQ-0002, REQ-0002's parent closes a cycle that lists both (a link
# followed to any depth), and a python block lists the entity it is in.
"$PROV" export website >/dev/null
expect 0 '^10$'                           sh -c "grep -o 'class=\"query-empty\"' _site/entities/DOC-0003.html | wc -l"
sed -i 's/^order: 2/order: 2\nparent_requirement: REQ-0003/' REQ/c28503eae445.md
printf '\n```python\nprint("amplitude")\n```\n' >> DES/8a630df71096.md
"$PROV" export website >/dev/null
DOC3_FLAT="tr -d '\\n' < _site/entities/DOC-0003.html"
expect 0 '[> ]Decomposition cycles</h2>.*href="REQ-0002\.html".*href="REQ-0003\.html".*[> ]Block languages</h2>.*href="DES-0001\.html"' sh -c "$DOC3_FLAT"
expect 0 '^8$'                            sh -c "grep -o 'class=\"query-empty\"' _site/entities/DOC-0003.html | wc -l"
git checkout -q -- REQ DES
sed -i 's/^  transitive: true/  transitive: yes/' DOC/c3e6d1a84681.md
expect 1 '^DOC/c3e6d1a84681\.md:[0-9]+: error \[content/query\] query block: transitive is true or false \(DOC-0003\)$' "$PROV" validate
git checkout -q -- DOC/c3e6d1a84681.md

# E2.8: rule files. The example's rules run at the gate: REQ-0003's open
# verification is a warning, and each break from E2.5–E2.7 is a violation
# at the line D8 gives: a missing field at the id, a list row at the row,
# an aggregate over an absent reverse link at the id, a cycle at each
# member's link. A rule file with a problem is reported at its line and
# skipped, so its own violations go.
expect 0 '^REQ/e767acdaef6d\.md:2: warning \[requirement-verified\] requirement missing verification \(REQ-0003\)$' "$PROV" validate
sed -i '/^risk_benefit_analysis:/,/^  "unacceptable"/d' RSK/b007d5274c11.md
expect 1 '^RSK/b007d5274c11\.md:2: error \[risk-benefit-required\] risk-benefit analysis required when residual acceptability is unacceptable \(RSK-0001\)$' "$PROV" validate
git checkout -q -- RSK
sed -i 's/calibration_due_date: 2026-09-30/calibration_due_date: 2026-08-01/' VER/8ea3a2d9d737.md
expect 1 '^VER/8ea3a2d9d737\.md:18: error \[equipment-calibration-current\] equipment calibration was not current at the time of execution \(EVD-0001\)$' "$PROV" validate
git checkout -q -- VER
sed -i '/^verifies:$/,+1d' VER/462bf77569d4.md
expect 1 '^VER/462bf77569d4\.md:2: error \[protocol-verifies-requirement\] verification protocol not linked to any requirement \(VER-0002\)$' "$PROV" validate
expect 1 '^REQ/c28503eae445\.md:2: warning \[requirement-verified\] requirement missing verification \(REQ-0002\)$' "$PROV" validate
expect 1 '^2 errors, 4 warnings$'          "$PROV" validate
git checkout -q -- VER
sed -i 's/^order: 2/order: 2\nparent_requirement: REQ-0003/' REQ/c28503eae445.md
expect 1 '^REQ/c28503eae445\.md:13: error \[no-requirement-decomposition-cycles\] ' "$PROV" validate
expect 1 '^REQ/e767acdaef6d\.md:10: error \[no-requirement-decomposition-cycles\] ' "$PROV" validate
git checkout -q -- REQ
sed -i 's/^severity: warning/severity: fatal/' rules/requirement-verified.yaml
expect 1 '^rules/requirement-verified\.yaml:4: error \[rules/severity\] severity is error or warning, not "fatal"$' "$PROV" validate
expect 1 '^2 errors, 3 warnings$'          "$PROV" validate
git checkout -q -- rules
printf 'id: requirement-verified\n' >> rules/requirement-verified.yaml
expect 1 '^rules/requirement-verified\.yaml:[0-9]+: error \[rules/unknown-key\] unknown key "id": a rule.s ID is its file name, requirement-verified$' "$PROV" validate
git checkout -q -- rules

# E2.9: report formats. json, junit and sarif report the same violations
# as text, at the same lines, with the same exit code; the JUnit report
# conforms to junit-10.xsd (the SARIF report's conformance to the 2.1.0
# schema is a unit test). Breaking two entities puts both in every format.
expect 0 ''                               "$PROV" validate --output json="$WORK/clean.json" --output junit="$WORK/clean.junit" --output sarif="$WORK/clean.sarif"
expect 0 'validates$'                     xmllint --noout --schema "$SCHEMAS_DIR/junit-10.xsd" "$WORK/clean.junit"
expect 0 '<testcase name="risk-benefit-required" classname="rules"></testcase>' cat "$WORK/clean.junit"
sed -i '/^risk_benefit_analysis:/,/^  "unacceptable"/d' RSK/b007d5274c11.md
sed -i 's/calibration_due_date: 2026-09-30/calibration_due_date: 2026-08-01/' VER/8ea3a2d9d737.md
expect 1 '"errors": 2,'                   "$PROV" validate --output json
expect 1 ''                               "$PROV" validate --output junit="$WORK/broken.junit" --output sarif="$WORK/broken.sarif"
expect 0 'validates$'                     xmllint --noout --schema "$SCHEMAS_DIR/junit-10.xsd" "$WORK/broken.junit"
expect 0 '<failure type="error" message="risk-benefit analysis required when residual acceptability is unacceptable">RSK/b007d5274c11\.md:2: ' cat "$WORK/broken.junit"
SARIF_FLAT="tr -d ' \n' < $WORK/broken.sarif"
expect 0 '"ruleId":"equipment-calibration-current".{0,400}"uri":"VER/8ea3a2d9d737\.md","uriBaseId":"%SRCROOT%"},"region":\{"startLine":18\}' sh -c "$SARIF_FLAT"
expect 0 '"ruleId":"risk-benefit-required".{0,400}"uri":"RSK/b007d5274c11\.md","uriBaseId":"%SRCROOT%"},"region":\{"startLine":2\}' sh -c "$SARIF_FLAT"
git checkout -q -- RSK VER

# E2.10: report templates. validation.html, written into the exported
# site, lists every check and rule (all passed but the REQ-0003 warning)
# and links each violation to its entity's page; breaking VER-0002's link
# puts its three violations in it, its approval gone with the edit, and in the Markdown pull-request
# summary. A report template that cannot render is a violation, and then
# no output is written. One run writes every --output: the merge gate's
# SARIF and JUnit reports, the page and the summary, and the text report
# to the log.
"$PROV" export website >/dev/null
expect 0 ''                               "$PROV" validate --output validation.html=_site/validation.html
expect 0 ''                               test -f _site/index.html
VALIDATION_FLAT="tr -d '\\n' < _site/validation.html"
expect 0 '<code>risk-benefit-required</code><br>[^<]*</td><td>error</td><td><span class="status status-approved">passed</span>' sh -c "$VALIDATION_FLAT"
expect 0 '<a class="ref" href="entities/REQ-0003\.html" title="[^"]*">REQ-0003</a></td><td><code>REQ/e767acdaef6d\.md:2</code>' sh -c "$VALIDATION_FLAT"
expect 0 '^### Design controls: passed$'           "$PROV" validate --output pr-summary.md
"$PROV" validate --output validation.html >"$WORK/r1.html"
"$PROV" validate --output validation.html >"$WORK/r2.html"
expect 0 ''                               diff "$WORK/r1.html" "$WORK/r2.html"
sed -i '/^verifies:$/{n;s/REQ-0002/REQ-0099/}' VER/462bf77569d4.md
expect 1 'validate: 3 errors, 4 warnings$' "$PROV" validate --output validation.html=_site/validation.html
expect 0 '^3$'                            sh -c "grep -o '<a class=\"ref\" href=\"entities/VER-0002\.html\"' _site/validation.html | wc -l"
expect 0 ''                               test -f _site/entities/VER-0002.html
expect 1 '^\| error \| `VER/462bf77569d4\.md:24` \| `links/unresolved` \| verifies: no entity REQ-0099 \|$' "$PROV" validate --output pr-summary.md
mkdir "$WORK/gate"
expect 1 '^VER/462bf77569d4\.md:24: error \[links/unresolved\] verifies: no entity REQ-0099 \(VER-0002\)$' "$PROV" validate --output text --output sarif="$WORK/gate/v.sarif" --output junit="$WORK/gate/v.xml" --output pr-summary.md="$WORK/gate/summary.md" --output validation.html="$WORK/gate/validation.html"
expect 0 '"ruleId": "links/unresolved"'   cat "$WORK/gate/v.sarif"
expect 0 'validates$'                     xmllint --noout --schema "$SCHEMAS_DIR/junit-10.xsd" "$WORK/gate/v.xml"
expect 0 '^### Design controls: failed$'  cat "$WORK/gate/summary.md"
expect 0 'entities/VER-0002\.html'        cat "$WORK/gate/validation.html"
git checkout -q -- VER
sed -i 's/{{\.Summary\.Errors}} error/{{.Summary.Failures}} error/' templates/reports/pr-summary.md.tmpl
expect 1 '^templates/reports/pr-summary\.md\.tmpl:[0-9]+: error \[content/template\] executing .* map has no entry for key "Failures"$' "$PROV" validate
expect 1 '^validate: report pr-summary\.md: templates/reports/pr-summary\.md\.tmpl:[0-9]+:[0-9]+: ' "$PROV" validate --output sarif="$WORK/none.sarif" --output pr-summary.md
expect 1 ''                               test -e "$WORK/none.sarif"
git checkout -q -- templates
expect 2 'unknown report "nope": not a format \(text, json, junit, sarif\) and there is no templates/reports/nope\.tmpl \(reports: pr-summary\.md, validation\.html\)' "$PROV" validate --output nope
expect 2 '^validate: --output text and --output pr-summary\.md both write to standard output' "$PROV" validate --output text --output pr-summary.md

# Standing E1 acceptance: exporting twice gives an identical site, and the
# site matches the golden snapshot (make golden-update rewrites it), its
# commit and content-hash stamps replaced by placeholders (golden-stamps.sh).
"$PROV" export website --out "$WORK/a" >/dev/null
"$PROV" export website --out "$WORK/b" >/dev/null
expect 0 ''                               diff -r "$WORK/a" "$WORK/b"
"$SCRIPTS_DIR/golden-stamps.sh" "$WORK/a"
expect 0 ''                               diff -ru "$GOLDEN_DIR" "$WORK/a"

# Standing E2 acceptance: validating twice gives an identical report, and
# the clean example's report matches testdata/validate/clean.* in every
# format (make golden-update rewrites them).
"$PROV" validate >"$WORK/v1.txt"
"$PROV" validate >"$WORK/v2.txt"
expect 0 ''                               diff "$WORK/v1.txt" "$WORK/v2.txt"
expect 0 ''                               diff -u "$VALIDATE_DIR/clean.txt" "$WORK/v1.txt"
"$PROV" validate --output json="$WORK/clean.json" --output junit="$WORK/clean.junit.xml" --output sarif="$WORK/clean.sarif"
sarif_dev "$WORK/clean.sarif" >"$WORK/clean.sarif.dev" && mv "$WORK/clean.sarif.dev" "$WORK/clean.sarif"
for f in json junit.xml sarif; do
	expect 0 ''                           diff -u "$VALIDATE_DIR/clean.$f" "$WORK/clean.$f"
done

# Standing E2 acceptance: every failure validate catches, in
# testdata/violations, is reported in every format as
# testdata/validate/violations-* records, and exits 1 (make golden-update
# rewrites them); the JUnit reports conform to junit-10.xsd.
for r in core broken-schema; do
	out="$WORK/violations-$r"
	expect 1 '' "$PROV" validate --path "$VIOLATIONS_DIR/$r" --output text="$out.txt" --output json="$out.json" --output junit="$out.junit.xml" --output sarif="$out.sarif"
	sarif_dev "$out.sarif" >"$out.sarif.dev" && mv "$out.sarif.dev" "$out.sarif"
	for f in txt json junit.xml sarif; do
		expect 0 '' diff -u "$VALIDATE_DIR/violations-$r.$f" "$out.$f"
	done
	expect 0 'validates$' xmllint --noout --schema "$SCHEMAS_DIR/junit-10.xsd" "$WORK/violations-$r.junit.xml"
done

# E3.4: export's last-changed commits need the whole history, which a
# shallow clone cuts off, so it says so and exits 2. So does validate
# since E10.4, for the example's rules read its entities' changes
# (DES-0058); without them it needs only HEAD.
git clone -q --depth 1 "file://$EXAMPLE_DIR" "$WORK/shallow" 2>/dev/null
cd "$WORK/shallow"
expect 2 '^export: the history before commit [0-9a-f]{7} was not fetched \(a shallow clone\).*fetch-depth: 0' "$PROV" export website
expect 2 'the history before commit [0-9a-f]{7} was not fetched \(a shallow clone\).*fetch-depth: 0' "$PROV" validate --output pr-summary.md
rm rules/evidence-current.yaml rules/execution-not-in-future.yaml rules/commit-*.yaml rules/signed-commit-in-history.yaml
expect 1 'warnings? at `[0-9a-f]{7}`, with uncommitted changes\.$' "$PROV" validate --output pr-summary.md
cd "$EXAMPLE_DIR"

# E3.5: one renderer, two ways to report. A wikilink to no entity is a
# validate error from the website check, naming its entity; an export
# shows it unresolved and carries on.
printf '\nSee also [[NOPE-0001]].\n' >>REQ/c28503eae445.md
expect 1 '^REQ/c28503eae445\.md:[0-9]+: error \[links/unresolved\] \[\[NOPE-0001\]\]: no entity NOPE-0001 \(REQ-0002\)$' "$PROV" validate
expect 0 '^exported website to _site$' "$PROV" export website
expect 0 'NOPE-0001</span> <span class="unresolved">' cat _site/entities/REQ-0002.html
git checkout -q -- REQ/c28503eae445.md

# E4.2: every entity file of the example is in canonical form (formatted
# in E4.4), each passing canon's checks, so fmt --all --check lists none.
expect 0 '^$' "$PROV" fmt --all --check

# E4.3: fmt takes only the files changed since HEAD. A scrambled REQ-0001
# (id and type swapped, its title quoted) is listed by --check and restored
# byte for byte; committed, it is left alone unless --all names it, and
# validate warns of it without failing.
cp REQ/b8ad0486cc07.md "$WORK/REQ-0001.md"
scramble() { sed -i -e '2{h;d}' -e '3G' -e 's/^title: \(.*\)$/title: "\1"/' REQ/b8ad0486cc07.md; }
scramble
expect 1 '^REQ/b8ad0486cc07\.md$' "$PROV" fmt --check
expect 0 '^REQ/b8ad0486cc07\.md$' "$PROV" fmt
expect 0 '' cmp REQ/b8ad0486cc07.md "$WORK/REQ-0001.md"
expect 0 '^$' "$PROV" fmt --check
PIN=$(git rev-parse HEAD)
scramble && gitc commit -qam "Scramble REQ-0001"
expect 0 '^$' "$PROV" fmt --check
expect 1 '^REQ/b8ad0486cc07\.md$' "$PROV" fmt --all --check
expect 1 '^REQ/b8ad0486cc07\.md:2: warning \[content/format\] not in canonical form; provenance fmt rewrites it \(REQ-0001\)$' "$PROV" validate
expect 0 '^REQ/b8ad0486cc07\.md$' "$PROV" fmt --all REQ/b8ad0486cc07.md
expect 0 '' cmp REQ/b8ad0486cc07.md "$WORK/REQ-0001.md"
git checkout -q -- REQ/b8ad0486cc07.md
git checkout -q --detach "$PIN"

# E5.3: init writes the medical-device starter into a new folder, which
# validates with no errors or warnings, exports, and is canonical. Its
# files are the starter's, .component and README.md filled in (and no CI
# workflow, from a build that isn't a release); a second init into it
# writes nothing.
cd "$WORK"
expect 2 '^init: --code is required' "$PROV" init demo
expect 0 '^Wrote the medical-device starter for demo \(DEMO\) to demo: [0-9]+ files\.$' "$PROV" init demo --code DEMO
expect 0 '^## No commits yet on main$' git -C demo status --short --branch --untracked-files=no
cd demo
expect 0 '^0 errors, 0 warnings$' "$PROV" validate
expect 0 '^exported website to _site$' "$PROV" export website
expect 0 '<th>Verified by</th><td><a class="id" href="VER-0001\.html"' cat _site/entities/REQ-0001.html
expect 0 '^$' "$PROV" fmt --all --check
expect 0 '^code: DEMO$' cat .component
expect 0 '' diff -r -x .git -x .github -x _site -x .component -x README.md "$SCRIPTS_DIR/../starters/medical-device" .
cd "$WORK"
expect 2 '^init: demo is inside the Provenance repository whose root is demo ' "$PROV" init demo --code DEMO
cd "$EXAMPLE_DIR"

# E6.3: the example's three CSV files load (DES-0053): it validates with
# its usual warning; RSK-0001's lead-fracture failure mode counts the four
# complaints it links to, and REQ-0001 lists the anomalies that name it.
expect 0 '^0 errors, 4 warnings$' "$PROV" validate
expect 0 '^exported website to _site$' "$PROV" export website
expect 0 'CPL-2026-0141</a></td><td>4</td></tr>' cat _site/entities/RSK-0001.html
expect 0 '<a class="ref" href="Anomaly\.html#BUG-1042"' cat _site/entities/REQ-0001.html

# E6.4: a row with a cell too many is an error at its line, and a column
# no field reads a warning at the header; a required cell left empty fails
# at its row, as a required field left out of an entity file does.
printf 'STD-0005,Extra,X,true,,surplus\n' >>data/standards.csv
expect 1 '^data/standards\.csv:6: error \[content/csv-row\] the row has 6 cells, but the header has 5$' "$PROV" validate
git checkout -q -- data/standards.csv
sed -i '1s/$/,Region/; 2,$s/$/,EU/' data/standards.csv
expect 0 '^data/standards\.csv:1: warning \[content/csv-column\] column "Region" is not read' "$PROV" validate
git checkout -q -- data/standards.csv
sed -i 's/^CPL-2026-0115,2026-02-21,/CPL-2026-0115,,/' data/complaints.csv
expect 1 '^data/complaints\.csv:4: error \[schema/required\] required field received is not set \(CPL-2026-0115\)$' "$PROV" validate
git checkout -q -- data/complaints.csv

# E6.5: a complaint's page says which file it is a row of. Types with
# pages: false (DES-0054), CSV-backed or Markdown, have one page for all
# their entities and none each: anomalies through templates/_Anomaly.tmpl,
# severity levels through the built-in table; links point at their place
# there. Other types, complaints and standards included, have no type page.
expect 0 '^exported website to _site$' "$PROV" export website
expect 0 'Row 11 of <code>data/complaints\.csv</code>\.</p>' cat _site/entities/CPL-2026-0141.html
expect 1 '' test -e _site/entities/BUG-1042.html
expect 1 '' test -e _site/entities/critical.html
expect 1 '' test -e _site/entities/Complaint.html
expect 1 '' test -e _site/entities/Standard.html
expect 0 '<tr id="BUG-1042" class="open">' cat _site/entities/Anomaly.html
expect 0 '<tr id="critical"><td class="id">critical</td><td>Critical</td><td>5</td>' cat _site/entities/SeverityLevel.html
expect 0 'href="SeverityLevel\.html#critical"' cat _site/entities/RSK-0001.html
expect 0 '<h2><a href="entities/SeverityLevel\.html">Severity Level</a></h2>' cat _site/index.html

# E6.6: a new dump changing one row moves the last-changed commit of that
# row's page and the index only (C7), and of DOC-0003, whose queries read
# every type: git dates each row.
PIN=$(git rev-parse HEAD)
sed -i 's/Charger does not start/Charger will not start/' data/complaints.csv
expect 0 '^0 errors, 4 warnings$' "$PROV" validate
gitc commit -qam "Complaints dump of 2026-10-31"
NEW=$(git rev-parse --short=7 HEAD)
"$PROV" export website --out "$WORK/dump" >/dev/null
expect 0 '^entities/CPL-2026-0115\.html entities/DOC-0003\.html index\.html $' sh -c "cd '$WORK/dump' && grep -rl 'last changed in <code>$NEW</code>' . | sed 's#^\./##' | sort | tr '\n' ' '"
git checkout -q --detach "$PIN"

# E7: section and item references (DES-0034). Tagged headings and ordered
# items get their tag as id and are numbered below the page's title; a
# reference shows the number its target has where it is rendered: VER-0001's
# own references show Section 1 on its page and Section 5.1.1 inside
# DOC-0004, which embeds it; DOC-0005, which doesn't, shows "of VER-0001",
# in each mode. Deleting a tagged heading reports the references to it.
"$PROV" export website >/dev/null
expect 0 '<h2 id="preparation"><span class="section-number">1</span> Preparation</h2>' cat _site/entities/VER-0001.html
expect 0 '<li id="zero-probe">Zero the current probe' cat _site/entities/VER-0001.html
expect 0 'once <a class="ref section-ref" href="#preparation">Section 1</a> is complete' cat _site/entities/VER-0001.html
expect 0 'once <a class="ref section-ref" href="#VER-0001-preparation">Section 5\.1\.1</a> is complete' cat _site/entities/DOC-0004.html
expect 0 '<a class="ref item-ref" href="#VER-0001-zero-probe">item 2\(b\)</a>' cat _site/entities/DOC-0004.html
expect 0 '<a class="ref section-ref" href="DOC-0004\.html#procedures">Section 5 of DOC-0004</a>' cat _site/entities/DOC-0005.html
expect 0 '<a class="ref section-ref" href="DOC-0004\.html#acceptance-criteria">6 of DOC-0004</a>' cat _site/entities/DOC-0005.html
expect 0 '<a class="ref section-ref" href="DOC-0004\.html#records">Records of DOC-0004</a>' cat _site/entities/DOC-0005.html
expect 0 '<a class="ref section-ref" href="VER-0001\.html#preparation">Section 1 Preparation of VER-0001</a>' cat _site/entities/DOC-0005.html
# Pages and embeds name their type (DES-0031), so the stylesheet can hide
# a requirement's section numbers and no other type's.
expect 0 '<body data-page="entity" data-type="Requirement" data-entity="REQ-0001">' cat _site/entities/REQ-0001.html
expect 0 '<section class="embed" data-entity="REQ-0001" data-type="Requirement">' cat _site/entities/DOC-0001.html
expect 0 '<section class="embed" data-entity="VER-0001" data-type="VerificationProtocol">' cat _site/entities/DOC-0004.html
expect 0 '^\.embed\[data-type="Requirement"\] \.section-number \{ display: none; \}$' cat _site/style.css
cp VER/a1205495db8d.md "$WORK/VER-0001.md"
sed -i 's/^## Preparation {#preparation}$/## Preparation/' VER/a1205495db8d.md
expect 1 'VER/a1205495db8d\.md:[0-9]+: error \[links/reference\] \[\[#preparation\]\]: VER-0001 has no field, tag or caption "preparation"' "$PROV" validate
expect 1 'DOC/adf61922525e\.md:[0-9]+: error \[links/reference\] \[\[VER-0001#preparation:long\]\]' "$PROV" validate
cp "$WORK/VER-0001.md" VER/a1205495db8d.md
expect 0 '^0 errors, 4 warnings$' "$PROV" validate

# E8.3: type inheritance (DES-0010). Evidence is abstract: VerificationEvidence
# and ValidationEvidence extend it, inheriting its fields first, and one rule
# from: Evidence checks both kinds. DOC-0006, a VerificationSummaryReport
# extending Document, numbers in Document's DOC- series and is a Document
# wherever one is named. An entity of the abstract type, and a subtype
# declaring an inherited field again, are errors.
sed -i 's/calibration_due_date: 2026-11-01/calibration_due_date: 2026-09-01/' VAL/c7c1bd40bbd2.md
expect 1 '^VAL/c7c1bd40bbd2\.md:[0-9]+: error \[equipment-calibration-current\] equipment calibration was not current at the time of execution \(VAL-0001\)$' "$PROV" validate
git checkout -q -- VAL
expect 0 '<tr><th>title</th>.*' sh -c "tr -d '\n' < _site/entities/VAL-0001.html | grep -o '<tr><th>title</th><td>[^<]*</td></tr><tr><th>execution_date</th>'"
cat > "$WORK/documents.md" <<'DOC'
---
id: DOC-0099
type: Document
title: Documents
status: draft
---
```query
from: Document
where:
  field: type
  operator: is_a
  value: Document
render: id
```
DOC
cp "$WORK/documents.md" DOC/DOC-0099.md
"$PROV" export website >/dev/null
expect 0 'href="DOC-0006\.html"' cat _site/entities/DOC-0099.html
rm DOC/DOC-0099.md
sed -i 's/^type: ValidationEvidence/type: Evidence/' VAL/c7c1bd40bbd2.md
expect 1 '^VAL/c7c1bd40bbd2\.md:3: error \[schema/abstract-type\] type Evidence is abstract: it has no entities of its own; give the entity one of the types extending it \(ValidationEvidence, VerificationEvidence\) \(VAL-0001\)$' "$PROV" validate
git checkout -q -- VAL
cp schema/VerificationSummaryReport.yaml "$WORK/vsr.yaml"
printf '  - name: status\n    type: string\n' >> schema/VerificationSummaryReport.yaml
expect 1 '^schema/VerificationSummaryReport\.yaml:[0-9]+: error \[schema/file\] field "status" is inherited from Document \(schema/Document\.yaml:[0-9]+\); a subtype adds fields, it does not declare its parent.s again$' "$PROV" validate
cp "$WORK/vsr.yaml" schema/VerificationSummaryReport.yaml

# E8.4: templates (DES-0031). DOC-0006 is laid out by Document.tmpl, whose
# after-body block VerificationSummaryReport.tmpl fills with its sections; a
# cited report is an internal reference (isa . "Document"). Without the
# report's template it is a plain Document; without Document.tmpl too, the
# built-in page, whose after-body block the report's template fills.
"$PROV" export website >/dev/null
DOC6_FLAT="tr -d '\n' < _site/entities/DOC-0006.html"
expect 0 '<p class="document-meta">.*<div class="body">.*</div><section class="report-components">.*href="REQ-0002\.html".*<h3>[^<]*<span[^>]*>[^<]*</span> Internal</h3>' sh -c "$DOC6_FLAT"
expect 0 '<li><a class="ref" href="DOC-0006\.html"' cat _site/entities/DOC-0005.html
mv templates/VerificationSummaryReport.tmpl "$WORK/vsr.tmpl"
"$PROV" export website >/dev/null
expect 0 '^0$' sh -c "grep -c report-components _site/entities/DOC-0006.html || true"
expect 0 '<p class="document-meta">' cat _site/entities/DOC-0006.html
mv templates/Document.tmpl "$WORK/Document.tmpl"
cp "$WORK/vsr.tmpl" templates/VerificationSummaryReport.tmpl
"$PROV" export website >/dev/null
expect 0 '<article class="entity" id="DOC-0006".*</div><section class="report-components">' sh -c "$DOC6_FLAT"
mv "$WORK/Document.tmpl" templates/Document.tmpl
expect 0 '^0 errors, 4 warnings$' "$PROV" validate

# E8.5–E8.7: query fields (DES-0010, DES-0032). A report's scope is a
# query in its frontmatter, here selecting components; its template shows
# the components in scope and gives each a section through the named
# template requirements-of-component, which gives each subcomponent a
# subsection through itself: the sections nest and are numbered by
# embedding, with no grouping built in. DOC-0006 starts at the top of the
# component tree, DOC-0007 at the component its build is of (^^build). A
# component added later is in the next export, and DOC-0006's page is
# changed; a rule reads the reverse facet through the tree; a loop through
# missing has no answer.
"$PROV" export website >/dev/null
DOC6_FLAT="tr -d '\n' < _site/entities/DOC-0006.html"
DOC7_FLAT="tr -d '\n' < _site/entities/DOC-0007.html"
expect 0 '<p>This report covers the following and the components under it:</p><ul><li><a class="ref" href="CMP-0003\.html"[^>]*>CMP-0003</a>: NeuroPulse implantable stimulator system \(NP-SYS-1\)</li></ul>' sh -c "$DOC6_FLAT"
expect 0 '<h3><span class="section-number">1\.1</span> NeuroPulse implantable stimulator system .*No requirement is allocated.*<h4><span class="section-number">1\.1\.1</span> NeuroPulse implantable pulse generator .*href="REQ-0002\.html".*Builds tested: <a class="ref" href="BLD-0002\.html".*<h5><span class="section-number">1\.1\.1\.1</span> Pulse-generator ASIC .*href="REQ-0003\.html".*Not verified by any protocol.*<h5><span class="section-number">1\.1\.1\.2</span> Closed-loop control firmware .*href="REQ-0001\.html".*<h4><span class="section-number">1\.1\.2</span> Stimulation and sense leads ' sh -c "$DOC6_FLAT"
expect 0 'href="CMP-0001\.html"[^>]*>CMP-0001</a>: NeuroPulse implantable pulse generator \(NP-IPG-100\)</li></ul><p class="report-build">Build summarised: <a class="ref" href="BLD-0002\.html".*<h3><span class="section-number">1\.1</span> NeuroPulse implantable pulse generator .*<h4><span class="section-number">1\.1\.1</span> Pulse-generator ASIC ' sh -c "$DOC7_FLAT"
expect 0 '^0$' sh -c "grep -c 'Stimulation and sense leads' _site/entities/DOC-0007.html || true"
printf -- '---\nid: CMP-0006\ntype: Component\ntitle: Lead connector\npart_number: NP-CON-2\nstatus: draft\nparent: CMP-0004\n---\nThe connector joining the leads to the pulse generator.\n' > CMP/CMP-0006.md
gitc add CMP && gitc commit -qm "Add the lead connector"
"$PROV" export website >/dev/null
expect 0 '<h5><span class="section-number">1\.1\.2\.1</span> Lead connector ' cat _site/entities/DOC-0006.html
expect 0 "last changed in <code>$(git rev-parse --short=7 HEAD)</code>" cat _site/entities/DOC-0006.html
git checkout -q --detach "$PIN"
rm -f CMP/CMP-0006.md
cp DOC/809644fa94ac.md "$WORK/DOC-0006.md"
sed -i 's/^  from: Component$/  from: Risk/' DOC/809644fa94ac.md
expect 1 '^DOC/809644fa94ac\.md:7: error \[schema/query\] scope: from: Risk is not a type scope may select \(of: \[Component\] in schema/VerificationSummaryReport\.yaml\) \(DOC-0006\)$' "$PROV" validate
cp "$WORK/DOC-0006.md" DOC/809644fa94ac.md
sed -i 's/^    field: parent$/    field: reported_in/' DOC/809644fa94ac.md
expect 1 '^DOC/809644fa94ac\.md:[0-9]+: error \[schema/query\] scope: the query depends on its own results' "$PROV" validate
git checkout -q -- DOC
sed -i '/^build: BLD-0002$/d' DOC/8b5e57957cea.md
sed -i 's/^    field: parent$/    field: id/; s/^    operator: missing$/    operator: equals\n    value: CMP-0004/' DOC/809644fa94ac.md
expect 0 '^REQ/e767acdaef6d\.md:9: warning \[requirement-reported\] requirement is in no verification summary report \(REQ-0003\)$' "$PROV" validate
git checkout -q -- DOC
expect 0 '^0 errors, 4 warnings$' "$PROV" validate

# titlecase (DES-0030): the example's main page shows each type's name as
# a title; the built-in main page shows names as written.
"$PROV" export website >/dev/null
expect 0 '<h2>Verification Summary Report</h2>' cat _site/index.html
expect 0 '<h2>Test Equipment</h2>' cat _site/index.html

# E9.3: diff (DES-0055). Each side is loaded from git's objects with its
# own schema; entities are matched by ID and compared by typed value, so
# reformatting a file is no change. Epic 7's merge to Epic 8's: the
# components and reports added, each requirement allocated to a component,
# the schema and templates changed. A..B and A...B (from the merge base)
# read as git's; --scope as export's; a ref that doesn't resolve is exit 2
# whatever --exit-code says.
expect 0 '^no changes$'                   "$PROV" diff
expect 0 '^diff 72bd09e → 5a845df$'       "$PROV" diff 72bd09e 5a845df
expect 0 '^12 entities: 7 changed, 5 added; 16 other files changed$' "$PROV" diff 72bd09e 5a845df
expect 0 '^DOC-0007  VerificationSummaryReport  added  Verification Summary Report — Pulse Generator Build B2$' "$PROV" diff 72bd09e 5a845df
expect 0 '^REQ-0002  Requirement  changed
  component: \(none\) → CMP-0001$'      "$PROV" diff 72bd09e 5a845df
expect 0 '^schema/Evidence\.yaml  added$' "$PROV" diff 72bd09e 5a845df
expect 0 '^rules/validation-equipment-calibration-current\.yaml  removed$' "$PROV" diff 72bd09e 5a845df
expect 0 '^12 entities: 7 changed, 5 added; 16 other files changed$' "$PROV" diff 72bd09e..5a845df
expect 0 '^diff merge base of 72bd09e and 5a845df \(72bd09e\) → 5a845df$' "$PROV" diff 72bd09e...5a845df
expect 0 '^3 entities: 3 changed; 16 other files changed$' "$PROV" diff 72bd09e 5a845df --scope DOC/DOC-0001.md
expect 2 '^diff: unknown commit "nosuchref"$' "$PROV" diff nosuchref
expect 2 '^diff: unknown commit "nosuchref"$' "$PROV" diff --exit-code nosuchref
expect 0 '^diff HEAD \(.{7}\) → working tree$' "$PROV" diff
cp REQ/c28503eae445.md "$WORK/REQ-0002.md"
python3 - REQ/c28503eae445.md <<'PY'
import sys
p = sys.argv[1]
lines = open(p).read().split("\n")
status = next(i for i, l in enumerate(lines) if l.startswith("status:"))
lines.insert(2, lines.pop(status))  # keys reordered
text = "\n".join(lines).replace("title: Single-fault amplitude ceiling", 'title: "Single-fault amplitude ceiling"')
open(p, "w").write(text.replace("under\nany single-fault", "under any\nsingle-fault"))  # rewrapped
PY
expect 0 '^no changes$'                   "$PROV" diff
expect 0 '^ M REQ/c28503eae445\.md$'         git status --short
sed -i 's/exceeding 8 mA/exceeding 6 mA/; s/^status: approved/status: in_review/' REQ/c28503eae445.md
expect 0 '^    ~ The system shall not deliver a stimulation amplitude exceeding \[-8-\] \{\+6\+\} mA under' "$PROV" diff
expect 0 '^  status: approved → in_review$' "$PROV" diff
expect 0 '^1 entity: 1 changed$'          "$PROV" diff
expect 1 '^diff: 1 entity: 1 changed$'    "$PROV" diff --exit-code

# E9.4: diff templates (DES-0057). A project's templates/diff/<name>.tmpl
# is an output over the same change model; an unknown output is exit 2.
mkdir -p templates/diff
printf '{{range .Entities}}{{.ID}} {{.Op}}{{range .Fields}} {{.Name}}{{end}}\n{{end}}' > templates/diff/ids.tmpl
expect 0 '^REQ-0002 changed statement status$' "$PROV" diff --output ids
expect 2 '^diff: --output nope: no such output \(text, html, ids, pr-changes\.md\)$' "$PROV" diff --output nope
printf '{{.Nope}}' > templates/diff/broken.tmpl
expect 2 'templates/diff/broken\.tmpl:1:2: .*Nope' "$PROV" diff --output broken
rm templates/diff/ids.tmpl templates/diff/broken.tmpl

# E9.6: the example's pull-request summary, templates/diff/pr-changes.md,
# over Epic 7's merge to Epic 8's. Neither commit has the template, so it
# is read from the working tree.
expect 0 '^From `72bd09e` to `5a845df`: 12 entities: 7 changed, 5 added; 16 other files changed\.$' "$PROV" diff 72bd09e 5a845df --output pr-changes.md
expect 0 '^\| \*\*REQ-0002\*\* \| Requirement \| changed \| component: \(none\) → CMP-0001 \|$' "$PROV" diff 72bd09e 5a845df --output pr-changes.md
expect 0 '^\| \*\*DOC-0006\*\* \| VerificationSummaryReport \| added \| Verification Summary Report — NeuroPulse System \|$' "$PROV" diff 72bd09e 5a845df --output pr-changes.md
expect 0 '^- `schema/Evidence\.yaml` added$' "$PROV" diff 72bd09e 5a845df --output pr-changes.md

# E9.5: the rendered diff (DES-0056): one self-contained file holding each
# page the change touched, rendered by each side's templates and marked
# word by word: REQ-0002's statement, and, changed only through it,
# DOC-0001, whose query lists approved requirements, and DOC-0002, which
# now lists REQ-0002 as open. Stamped with both sides; the same bytes
# each time.
expect 0 '^DOC-0001  page changed by another change$' "$PROV" diff --output text --output html="$WORK/diff.html"
expect 0 'exceeding <del class="pd">8</del><ins class="pd">6</ins> mA' cat "$WORK/diff.html"
expect 0 'id="pd-page-DOC-0002"'          cat "$WORK/diff.html"
expect 0 '<tr><th>To</th><td>the working tree<br>content hash <code>sha256:[0-9a-f]{64}-dirty</code>' cat "$WORK/diff.html"
# Nothing points out of the file but external links: other pages are
# sections of it, images are inline.
expect 0 '^0$' sh -c "grep -Eo '(src|href)=\"[^\"]*' '$WORK/diff.html' | grep -Evc '\"(#|data:|https?:)' || true"
"$PROV" diff --output html="$WORK/diff2.html"
expect 0 ''                               cmp "$WORK/diff.html" "$WORK/diff2.html"
cp "$WORK/REQ-0002.md" REQ/c28503eae445.md
expect 0 '^no changes$'                   "$PROV" diff

# E10.4: rules read what changed when, from git (DES-0058). EVD-0002 ran
# before VER-0002 gained its steps and nothing justifies it since, so two
# rules report it; a justification dated after the change, and after
# VER-0002 was signed, clears both, before it is committed. A change to
# VER-0002's steps leaves it unapproved at once, but is no change for date
# rules until committed; then it is after EVD-0002's justification. An
# execution date after the commit that recorded it is reported. Commits
# go to a clone.
expect 0 '^VER/eb9a78fcdddc\.md:11: warning \[evidence-current\] the protocol it executed has changed since it was run or justified \(EVD-0002\)$' "$PROV" validate
expect 0 '^VER/eb9a78fcdddc\.md:11: warning \[evidence-after-approval\] run or justified before the protocol.s latest approval \(EVD-0002\)$' "$PROV" validate
git clone -q "file://$EXAMPLE_DIR" "$WORK/history" 2>/dev/null
cd "$WORK/history"
git config user.name Acceptance
git config user.email acceptance@example.com
at() { GIT_AUTHOR_DATE="$1T12:00:00Z" GIT_COMMITTER_DATE="$1T12:00:00Z" git commit -qam "$2"; }
sed -i 's/^result: pass$/result: pass\njustifications:\n  - date: 2099-01-01\n    reason: The steps restate the procedure that was run./' VER/eb9a78fcdddc.md
expect 0 '^0 errors, 2 warnings$'         "$PROV" validate
at 2099-01-01 "Justify EVD-0002"
sed -i 's/Delivered amplitude does not exceed 8 mA at any time/Delivered amplitude never exceeds 8 mA at any time/' VER/462bf77569d4.md
expect 1 '^VER/462bf77569d4\.md:2: error \[executed-protocol-approved\] executed, but its content as it is now is not approved \(VER-0002\)$' "$PROV" validate
expect 1 '^0$'                            sh -c "'$PROV' validate 2>/dev/null | grep -c evidence-current"
at 2099-01-02 "Tighten VER-0002's acceptance criteria"
expect 1 '^VER/eb9a78fcdddc\.md:14: warning \[evidence-current\] ' "$PROV" validate
git reset -q --hard HEAD~1
sed -i 's/^execution_date: 2026-08-04$/execution_date: 2027-01-04/' VER/8ea3a2d9d737.md
at 2026-11-22 "Record EVD-0001 as run in January"
expect 1 '^VER/8ea3a2d9d737\.md:2: error \[execution-not-in-future\] execution date is after the commit that recorded it \(EVD-0001\)$' "$PROV" validate
cd "$EXAMPLE_DIR"

# E10.6: history rules need the history. Outside a git repository, as in
# an archive of the example, validate stops with exit 2 and says why
# (the shallow clone is E3.4's step); export, whose templates read no
# history, carries on.
mkdir "$WORK/archive"
git -C "$EXAMPLE_DIR" archive HEAD | tar -x -C "$WORK/archive"
cd "$WORK/archive"
expect 2 '^validate: rules/[a-z-]+\.yaml: changes and last_changed read the repository.s git history, and there is none here' "$PROV" validate
expect 0 '^exported website to _site$' "$PROV" export website
cd "$EXAMPLE_DIR"

# E10.6: a linked worktree inside the checkout (git worktree add, as an
# agent's .claude/worktrees/) is another checkout, so its entities are not
# read a second time (DES-0006); the main checkout validates as it did, and
# so does the worktree.
git clone -q "file://$EXAMPLE_DIR" "$WORK/worktrees" 2>/dev/null
cd "$WORK/worktrees"
git worktree add -q .claude/worktrees/wt
expect 0 '^0 errors, 4 warnings$' "$PROV" validate
expect 0 '' "$PROV" fmt --all --check
cd .claude/worktrees/wt
expect 0 '^0 errors, 4 warnings$' "$PROV" validate
cd "$EXAMPLE_DIR"

# .component's ignore: names folders Provenance does not read (DES-0005).
# A drafts/ folder of copies, one with broken frontmatter, fails validate
# and fmt; ignored, the example validates, formats and exports as it did.
git clone -q "file://$EXAMPLE_DIR" "$WORK/ignore" 2>/dev/null
cd "$WORK/ignore"
mkdir -p drafts/old
cp REQ/b8ad0486cc07.md drafts/
printf -- '---\nid: [\n---\n' >drafts/old/broken.md
expect 1 '^drafts/b8ad0486cc07\.md:[0-9]+: error \[content/duplicate-id\] '  "$PROV" validate
expect 1 'drafts/old/broken\.md'                                          "$PROV" fmt --all --check
printf 'ignore:\n  - drafts/\n' >>.component
expect 1 '^\.component: error \[signature/configuration-unapproved\] changed since ' "$PROV" validate
expect 1 '^1 error, 4 warnings$'    "$PROV" validate
expect 0 ''                         "$PROV" fmt --all --check
expect 0 '^exported website to _site$' "$PROV" export website
expect 1 ''                         test -e _site/entities/broken.html
printf '  - ../outside\n' >>.component
expect 2 '^validate: \.component:[0-9]+: ignore: "\.\./outside" is not inside the repository' "$PROV" validate
cd "$EXAMPLE_DIR"

# E11: entity identity (DES-0059) and rename (DES-0008). new writes the
# next requirement named by twelve hex digits; fmt names a file written
# by hand by its contents, and a committed file named by its ID by that
# name's identity, which doesn't change; renaming a file by hand is a
# warning, and an error for a signed entity, which is then gone.
git clone -q "file://$EXAMPLE_DIR" "$WORK/identity" 2>/dev/null
cd "$WORK/identity"
git config user.name Ann && git config user.email ann@example.com
NEW=$("$PROV" new Requirement --title "Lead impedance is measured")
expect 0 '^REQ/[0-9a-f]{12}\.md$' echo "$NEW"
expect 0 '^id: REQ-0004$'         cat "$NEW"
expect 0 ''                       "$PROV" fmt --check
rm "$NEW"
printf -- '---\nid: REQ-0098\ntype: Requirement\ntitle: Written by hand\n---\n' >REQ/REQ-0098.md
expect 0 '^REQ/REQ-0098\.md → REQ/[0-9a-f]{12}\.md$' "$PROV" fmt
expect 0 ''                       "$PROV" fmt --check
git clean -qfd REQ
printf -- '---\nid: REQ-0099\ntype: Requirement\ntitle: Committed by hand\n---\n' >REQ/REQ-0099.md
gitc add REQ && gitc commit -qm "Add REQ-0099"
ID99=$(printf 'provenance-identity-v1\0REQ-0099' | sha256sum | cut -c1-12)
expect 0 "^REQ/REQ-0099\.md → REQ/$ID99\.md\$" "$PROV" fmt --all
gitc reset -q --hard HEAD~1 && git clean -qfd REQ
git mv REQ/b8ad0486cc07.md REQ/pump.md
expect 1 'error \[removal-signed\] .* \(REQ-0001\)$' "$PROV" validate
expect 1 '^REQ/pump\.md:2: warning \[content/identity-changed\] ' "$PROV" validate
gitc reset -q --hard

# rename rewrites the references in place and stops at what needs a
# decision; diff shows one entity renamed, and EVD-0002 is stale for the
# same reason as before: the rename changed nothing it ran against.
expect 1 '^  templates/Requirement\.tmpl:2: '   "$PROV" rename REQ-0003 --next
expect 1 '^  data/anomalies\.csv:2: '           "$PROV" rename REQ-0003 --next --skip-text
expect 0 '' test -z "$(git status --short)"
expect 0 '^VER-0002 → VER-0003: 6 places in 5 files$' "$PROV" rename VER-0002 --next --skip-text
expect 0 '^VER-0003  VerificationProtocol  renamed from VER-0002$' "$PROV" diff
expect 0 '^0 errors, 4 warnings$'       "$PROV" validate
gitc commit -qam "Rename VER-0002"
expect 1 '^VER/eb9a78fcdddc\.md:11: warning \[evidence-current\] ' "$PROV" validate
expect 1 '^1 error, 4 warnings$'        "$PROV" validate
gitc reset -q --hard HEAD~1

# Two branches each add REQ-0004 and a link to it. Before the merge the
# branch renames its own, to a number free on both; after it, the merge's
# duplicate-id names the branch's by its identity, and renaming it renames
# only the references the branch wrote.
BASE=$(git rev-parse HEAD)
gitc checkout -q -b ours
OURS=$("$PROV" new Requirement --title "Lead impedance is measured")
printf '\nSee [[REQ-0004]].\n' >>DES/8a630df71096.md
gitc add -A && gitc commit -qm "Ann: REQ-0004"
gitc checkout -q -b theirs "$BASE"
git config user.name Bea && git config user.email bea@example.com
THEIRS=$("$PROV" new Requirement --title "Lead impedance is measured")
expect 1 '' test "$OURS" = "$THEIRS"
printf '\nSee [[REQ-0004]].\n' >>USR/a5712fef9504.md
gitc add -A && gitc commit -qm "Bea: REQ-0004"
expect 1 '^REQ-0004 → REQ-0005 would change:$' "$PROV" rename REQ-0004 --next --against ours --skip-text --check
gitc checkout -q ours && gitc merge -q --no-edit theirs
TID=$(basename "$THEIRS" .md)
expect 1 "error \\[content/duplicate-id\\] duplicate entity ID REQ-0004, merged from both sides: .* rename the branch's: provenance rename $TID --next" "$PROV" validate
expect 2 '^rename: REQ-0004 is the ID of 2 entities: ' "$PROV" rename REQ-0004 --next
expect 0 '^REQ-0004 → REQ-0005: 2 places in 2 files$' "$PROV" rename "$TID" --next
expect 0 '^See \[\[REQ-0004\]\]\.$' cat DES/8a630df71096.md
expect 0 '^See \[\[REQ-0005\]\]\.$' cat USR/a5712fef9504.md
expect 1 '' sh -c "'$PROV' validate | grep content/duplicate-id"
cd "$EXAMPLE_DIR"

# verify artifact (DES-0025): a manifest listing this binary, signed with a
# throwaway release key, verifies it with --key; the built-in keys don't
# trust that key; a dev build has no release to download; a manifest that
# lists another binary, or that was changed after signing, fails.
ART="$WORK/artifact"
mkdir -p "$ART/keys"
(cd "$SCRIPTS_DIR/.." && go run ./tools/releasekey -dir "$ART/keys" >"$ART/secret" 2>/dev/null)
ARTKEY=$(ls "$ART"/keys/*.pub)
ARTID=$(basename "$ARTKEY" .pub)
cp "$PROV" "$ART/provenance-linux-amd64"
(cd "$ART" && sha256sum provenance-linux-amd64 | sed 's/ \*/  /' >SHA256SUMS)
sign_manifest() { (cd "$SCRIPTS_DIR/.." && RELEASE_SIGNING_KEY=$(cat "$ART/secret") go run ./tools/signmanifest -release v9.9.9 -keys "$ART/keys" "$ART/SHA256SUMS" >/dev/null); }
sign_manifest
expect 0 "^$ART/provenance-linux-amd64 is provenance-linux-amd64 of v9\\.9\\.9\$" "$PROV" verify artifact --path "$ART/provenance-linux-amd64" --manifest "$ART/SHA256SUMS" --key "$ARTKEY"
expect 0 "^signed by: key $ARTID \\(given with --key\\)\$" "$PROV" verify artifact --manifest "$ART/SHA256SUMS" --key "$ARTKEY"
expect 0 '"match": true' "$PROV" verify artifact --manifest "$ART/SHA256SUMS" --key "$ARTKEY" --json
expect 1 "signed by key $ARTID, which is not trusted" "$PROV" verify artifact --manifest "$ART/SHA256SUMS"
expect 1 "SHA256SUMS is v9\\.9\\.9's, not v1\\.0\\.0's" "$PROV" verify artifact --manifest "$ART/SHA256SUMS" --key "$ARTKEY" --release v1.0.0
expect 1 'is not a release version: this is a development build' "$PROV" verify artifact --release v0.10.0-alpha-2-gd44d270
printf 'other\n' >"$ART/other"
expect 1 "is not in v9\\.9\\.9's manifest\$" "$PROV" verify artifact --path "$ART/other" --manifest "$ART/SHA256SUMS" --key "$ARTKEY"
printf '%064d  other\n' 0 >>"$ART/SHA256SUMS"
expect 1 'SHA256SUMS: bad signature: the signature does not match the file$' "$PROV" verify artifact --manifest "$ART/SHA256SUMS" --key "$ARTKEY"
rm "$ART/SHA256SUMS.minisig"
expect 1 'no signature .*SHA256SUMS\.minisig beside the manifest' "$PROV" verify artifact --manifest "$ART/SHA256SUMS" --key "$ARTKEY"
expect 2 '--signature goes with --manifest' "$PROV" verify artifact --signature x

# E13: electronic signatures (DES-0039–0041, DES-0060–0062). A clone names a
# timestamp authority of its own, so nothing needs the network, and the
# example's script signs it anew; every step above reads the example's
# committed ledger, dated by a real authority.
(cd "$SCRIPTS_DIR/.." && go build -o "$WORK/" ./tools/testtsa ./tools/testsshsign)
"$WORK/testtsa" -root "$WORK/tsa.pem" -url "$WORK/tsa.url" &
TSA=$!
trap 'kill "$TSA" 2>/dev/null; rm -rf "$WORK"' EXIT
for _ in $(seq 100); do [ -s "$WORK/tsa.url" ] && break; sleep 0.1; done
git clone -q "file://$EXAMPLE_DIR" "$WORK/signed" 2>/dev/null
cd "$WORK/signed"
git config user.name Claude && git config user.email noreply@example.com
START=$(git rev-parse HEAD)
sed -i '/^timestamp:$/,/END CERTIFICATE/d; s/^  - [0-9a-f]\{40\}$/  - '"$START"'/' .component
{ printf 'timestamp:\n  url: %s\n  roots: |\n' "$(cat "$WORK/tsa.url")"; sed 's/^/    /' "$WORK/tsa.pem"; } >>.component
# A ledger can't be moved to another authority: this one starts afresh.
git rm -qr --ignore-unmatch .signatures
# The commits are signed as the example's agent, with a key made for this
# run.
echo acceptance >"$WORK/commit"
sed -i "s#^  - key: ssh-ed25519 .*#  - key: $("$WORK/testsshsign" -public "$WORK/commit")#" PER/294bf947e6e4.md
# What each role signs (DES-0039), until the pinned example says so itself.
grep -q '^  signs:' schema/Person.yaml || sed -i 's/^  configuration_approved_by: .*/&\
  signs:\
    - {role: quality, meaning: approved, from: any}\
    - role: verification\
      meaning: approved\
      from: VerificationProtocol\
      where: {field: status, operator: equals, value: draft}/' schema/Person.yaml
git config gpg.format ssh && git config gpg.ssh.program "$WORK/testsshsign" && git config user.signingkey "$WORK/commit"
MODEL='Co-Authored-By: Claude Test <noreply@anthropic.com>'
signed() { git -c commit.gpgsign=true commit -q "$@" -m "$MODEL"; }
unset GIT_CONFIG_COUNT
git config commit.gpgsign false
git add -A && signed -m "Another authority"
cp tools/signing/*.json "$WORK/"
sign() { # <key> <args...>
	local key=$1
	shift
	echo 'neuropulse example' | "$PROV" sign "$@" --key "$WORK/$key.json"
}
expect 1 'the first signature approves its own signer|does not hold the role' sign natarajan REQ-0001 --meaning approved --role quality
expect 0 '^5 entries, 0 invalid$'         env PROV="$PROV" tools/signing/sign.sh
git add -A && signed -m "Sign"
expect 0 '^0 errors, 4 warnings$'         "$PROV" validate
expect 0 '^  held by: Priya Natarajan \(PER-0002\)$' "$PROV" sign roles
expect 0 '^  approved: VerificationProtocol, when the where: at schema/Person\.yaml:[0-9]+ holds$' "$PROV" sign roles
expect 1 "REQ-0001: the role verification doesn't sign Requirement as approved" sign natarajan REQ-0001 --meaning approved --role verification
expect 1 'VER-0001: it needs no signature as approved in the role verification now: Priya Natarajan signed it' sign natarajan VER-0001 --meaning approved --role verification
expect 0 '^signatures: founded by entry [0-9a-f]{64}, J\. Alvarez \(PER-0001\)$' "$PROV" validate
# A program that shares nothing with Provenance agrees (DES-0040), and
# openssl checks a timestamp it takes out.
mkdir "$WORK/stamps"
expect 0 '^5 entries, 0 problems$'        python3 "$SCRIPTS_DIR/verify_ledger.py" . "$WORK/stamps"
expect 0 '^    configuration .*\(as it is now\)$' python3 "$SCRIPTS_DIR/verify_ledger.py" .
# A Windows checkout, with CRLF, counts the same.
git clone -qn "file://$PWD" "$WORK/crlf"
echo '* text=auto eol=crlf' >"$WORK/crlf/.git/info/attributes" # over .gitattributes
git -C "$WORK/crlf" checkout -q
expect 0 '^[1-9]'                         grep -c "$(printf '\r')" "$WORK/crlf/REQ/b8ad0486cc07.md"
expect 0 '^5 entries, 0 problems$'        python3 "$SCRIPTS_DIR/verify_ledger.py" "$WORK/crlf"
expect 0 '^5 entries, 0 invalid$'         sh -c "cd '$WORK/crlf' && '$PROV' sign verify"
expect 0 '^0 errors, '                    "$PROV" validate --path "$WORK/crlf"
STAMP=$(find "$WORK/stamps" -name '*.tst' | head -1)
IMPRINT=$(basename "$STAMP" .tst)
expect 0 'Verification: OK'               openssl ts -verify -digest "${IMPRINT#*-}" -in "$STAMP" -token_in -CAfile "$WORK/tsa.pem"
# The site shows who signed, and is the same twice.
"$PROV" export website --out "$WORK/s1" >/dev/null && "$PROV" export website --out "$WORK/s2" >/dev/null
expect 0 ''                               diff -r "$WORK/s1" "$WORK/s2"
expect 0 '<tr><td>Priya Natarajan</td><td>approved</td><td>verification</td><td>[0-9-]{10} [0-9:]{8} UTC</td></tr>' cat "$WORK/s1/entities/VER-0001.html"
# An edit makes a protocol a draft. What changed is shown before it is
# signed again, and one role's signature isn't enough.
sed -i 's/hold for 30$/hold for 60/' VER/462bf77569d4.md
expect 1 'VER-0002 .*has uncommitted changes: commit them, then sign' sign natarajan VER-0002 --meaning approved --role verification
signed -am "Hold for longer"
expect 1 '^VER/462bf77569d4\.md:2: error \[executed-protocol-approved\] ' "$PROV" validate
expect 0 '^  VER-0002: content changed$'  "$PROV" sign verify VER-0002
expect 1 'does not hold the role quality' sign natarajan VER-0002 --meaning approved --role quality
expect 2 'passphrase'                     sh -c "echo wrong | '$PROV' sign VER-0002 --meaning approved --role quality --key '$WORK/alvarez.json'"
expect 0 'hold for \[-30-\] \{\+60\+\} seconds' sign natarajan VER-0002 --meaning approved --role verification
expect 1 '^VER/462bf77569d4\.md:2: error \[executed-protocol-approved\] ' "$PROV" validate
expect 0 '^left unsigned, because this signature changes what it shows: DOC-0004, DOC-0005; ' sign alvarez --changed-since HEAD~1 --meaning approved --role quality
git add -A && signed -m "Approve VER-0002"
expect 0 '^0 errors, 4 warnings$'         "$PROV" validate
# A withdrawal takes one entity's approval back and leaves the rest.
ENTRY=$("$PROV" sign verify VER-0001 --json | grep -o '"entry": "[0-9a-f]*' | tail -1 | cut -d'"' -f4)
expect 0 '^signed: \.signatures/'         sign alvarez VER-0001 --withdraw "$ENTRY"
expect 1 '^VER/a1205495db8d\.md:2: error \[executed-protocol-approved\] ' "$PROV" validate
expect 0 '^  VER-0001: withdrawn$'        "$PROV" sign verify
git clean -qfd .signatures
# The configuration: an edit is reported, and diff shows its lines.
sed -i 's/, "approved", "draft")/, "approved", "approved")/' schema/VerificationProtocol.yaml
expect 1 '^schema/VerificationProtocol\.yaml: error \[signature/configuration-unapproved\] changed since ' "$PROV" validate
expect 0 '^  \+ .*"approved", "approved"\)' "$PROV" diff
expect 1 'does not hold the role configuration|uncommitted changes' sign natarajan --configuration
git checkout -q -- schema
# Removing a signed record needs approval.
git rm -q REQ/b8ad0486cc07.md && signed -m "Remove REQ-0001"
expect 1 'error \[removal-signed\] .* \(REQ-0001\)$' "$PROV" validate
expect 0 '^signed: \.signatures/'         sign alvarez --removed REQ-0001 --meaning approved --role quality
expect 1 '^0$'                            sh -c "'$PROV' validate 2>/dev/null | grep -c removal-signed"
git clean -qfd .signatures && git reset -q --hard HEAD~1
# An unsigned commit is reported by its hash, and so is each commit of a
# false history merged in, however it is dated. --commits-from leaves out
# the merge a host makes to test a pull request.
BRANCH=$(git rev-parse HEAD)
git commit -q --allow-empty -m "Nobody signed this"
BAD=$(git rev-parse HEAD)
expect 1 "^commit ${BAD:0:12}: error \\[commit-signed\\] commit is not signed by an approved signer\$" "$PROV" validate
expect 1 "\"commit\": \"$BAD\""           "$PROV" validate --output json
expect 0 '^0 errors, 4 warnings$'         "$PROV" validate --commits-from "$BRANCH"
git reset -q --hard "$BRANCH"
FALSE=$(GIT_AUTHOR_DATE=2020-01-01T00:00:00Z GIT_COMMITTER_DATE=2020-01-01T00:00:00Z git commit-tree "HEAD^{tree}" -m "A history that never was")
git -c commit.gpgsign=true merge -q --allow-unrelated-histories -s ours -m "Merge

$MODEL" "$FALSE"
expect 1 "^commit ${FALSE:0:12}: error \\[commit-signed\\] " "$PROV" validate
expect 1 '^1 error, 4 warnings$'          "$PROV" validate
git reset -q --hard "$BRANCH"
# A squash after signing keeps every approval, and is reported.
git reset -q --hard "$(git commit-tree "HEAD^{tree}" -p "$START" -m "Squashed")"
expect 1 'error \[signed-commit-in-history\] ' "$PROV" validate
expect 1 '^0$'                            sh -c "'$PROV' validate 2>/dev/null | grep -c executed-protocol-approved"
git reset -q --hard "$BRANCH"
# An entry deleted that another follows, or edited, is invalid.
FIRST=$("$PROV" sign verify PER-0001 --json | grep -o '"entry": "[0-9a-f]*' | head -1 | cut -d'"' -f4)
rm ".signatures/$FIRST.json"
expect 1 'is missing: an entry was deleted' "$PROV" sign verify
git checkout -q -- .signatures
sed -i 's/"role":"quality"/"role":"configuration"/' ".signatures/$ENTRY.json"
expect 1 'INVALID'                        "$PROV" sign verify
expect 1 'error \[signature/entry\] '     "$PROV" validate
expect 1 "its name is not its content's SHA-256" python3 "$SCRIPTS_DIR/verify_ledger.py" .
git checkout -q -- .signatures
# A key is made outside any repository only.
expect 2 'inside a git repository'        sh -c "printf 'a\na\n' | '$PROV' sign keygen --out key.json"
expect 0 '^ed25519:[A-Za-z0-9+/]{43}=$'   sh -c "printf 'a\na\n' | '$PROV' sign keygen --out '$WORK/new.json'"
cd "$EXAMPLE_DIR"

if [ "$failures" -ne 0 ]; then
	echo "$failures acceptance step(s) failed"
	exit 1
fi
echo "all acceptance steps passed"
