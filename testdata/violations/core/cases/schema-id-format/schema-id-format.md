---
id: ERR-0004
type: ErrorClass
title: An ID that is not the type's form
rule: schema/id-format
severity: error
examples:
  - file: core/cases/schema-id-format/schema-id-format-violation.md
    expect: violation
  - file: core/cases/schema-id-format/violation-page-name.md
    expect: violation
  - file: core/schema/NoPrefix.yaml
    expect: violation
  - file: core/schema/DuplicatePrefixA.yaml
    expect: violation
  - file: core/schema/DuplicatePrefixB.yaml
    expect: violation
  - file: core/cases/schema-id-format/violation-row.csv
    expect: violation
  - file: core/cases/schema-id-format/schema-id-format-violation-manual.md
    expect: violation
  - file: core/cases/schema-id-format/schema-id-format-violation-hex.md
    expect: violation
  - file: core/cases/schema-id-format/schema-id-format-clean.md
    expect: clean
  - file: core/cases/schema-id-format/schema-id-format-clean-manual.md
    expect: clean
  - file: core/schema/IdFormatClean.yaml
    expect: clean
  - file: core/cases/schema-id-format/schema-id-format-clean-subtype.md
    expect: clean
---
An entity ID that is not `PREFIX-NNNN`, a CSV row's ID that doesn't start with `PREFIX-`, or an ID that cannot be a page name; a manual ID (`ids: manual`) that isn't lower-case letters, digits and hyphens starting with a letter, or is twelve hex digits, a file's identity; a type with no `id_prefix`; two types with one `id_prefix`.
