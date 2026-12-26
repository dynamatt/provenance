# Violations

One example of everything `provenance validate` reports, and next to each,
the same thing written correctly, which must not be reported. The example
repository (`provenance-example`) shows a design history file that passes.
This folder shows each way one can fail.

```bash
make build
bin/provenance validate --path testdata/violations/core           # 79 errors, 9 warnings
bin/provenance validate --path testdata/violations/broken-schema  # 11 errors
```

The expected reports are `testdata/validate/violations-core.txt` and
`violations-broken-schema.txt`.

## Layout

- `core/` is a repository holding every check but one.
  - `cases/<rule>/` holds one check. `cases/schema-required/` is
    `schema/required`. In each folder, every file named for the folder,
    since an entity's identity is its file's name, whatever its folder
    (DES-0059), and two files named alike would be one identity:
    - `<rule>.md` is an `ErrorClass` entity: the rule, its severity and
      its examples, each a file marked `violation` or `clean`.
    - `<rule>-violation*.md` and `<rule>-clean.md` are the entity
      examples.
    - A check that compares the working tree with HEAD
      (`content/identity-changed`) or judges the ledger (`signature/…`:
      one signature makes the whole project a signed one) can't be shown
      by a file here: its class says `tested_elsewhere: true` and lists no
      examples, and its description names its tests.
  - A CSV example (`violation.csv`, `clean.csv`) is a type's source
    file, its type declared in `schema/` and named for its case
    (`schema/CsvRowViolation.yaml`).
  - The examples that can't be entities are in `schema/`, `templates/`
    and `rules/`,
    named for their case (`schema/FormulaViolation.yaml`,
    `schema/FormulaClean.yaml`), and the class file lists them.
  - Most entity examples are `Widget`s (`schema/Widget.yaml`), which has
    a field of each kind.
- `broken-schema/` is a repository for `schema/file`. A schema that can't
  be loaded stops every check made against it, so it can't share a
  repository with them. Its `ErrorClass` is in `core/cases/schema-file/`.

Example paths in a class file are relative to this folder (`core/…`,
`broken-schema/…`).

## What the tests hold it to

`internal/validate/violations_test.go`:

- Each `violation` file is reported for its class's rule, at its class's
  severity.
- Each `clean` file is not reported at all.
- Every class has at least one of each.
- Every rule ID the code reports (`"content/…"`, `"links/…"`, `"schema/…"`,
  `"rules/…"`, `"signature/…"` in `internal/`) has a class, and every class's rule is in the
  code.
- The whole report matches `testdata/validate/violations-*.txt`, which
  `scripts/acceptance.sh` also checks against the binary.

## Adding a check

When validate gets a new check:

1. Add `core/cases/<rule>/` with a `<rule>.md` (the next `ERR-NNNN`), a
   `<rule>-violation.md` and a `<rule>-clean.md`. Use the next free `WID-NNNN`, or put the
   example in `schema/`, `templates/` or `rules/` if it can't be an
   entity. A clean rule file must match nothing, or it reports the
   entities it matches.
2. A clean example must be clean for every check, not only its own.
3. Run `make golden-update` and look at the diff in
   `testdata/validate/violations-core.txt`.
