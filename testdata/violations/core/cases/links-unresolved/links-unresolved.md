---
id: ERR-0017
type: ErrorClass
title: A link to no entity
rule: links/unresolved
severity: error
examples:
  - file: core/cases/links-unresolved/links-unresolved-violation.md
    expect: violation
  - file: core/cases/links-unresolved/violation.csv
    expect: violation
  - file: core/cases/links-unresolved/links-unresolved-clean.md
    expect: clean
---
In a link field and in a wikilink.
