---
id: ERR-0043
type: ErrorClass
title: Two entities with one identity
rule: content/duplicate-identity
severity: error
examples:
  - file: core/cases/content-duplicate-identity/a/0123456789ab.md
    expect: violation
  - file: core/cases/content-duplicate-identity/b/0123456789ab.md
    expect: violation
  - file: core/cases/content-duplicate-identity/content-duplicate-identity-clean.md
    expect: clean
---
An entity's identity is its file's name, whatever its folder (DES-0059): two files named alike in two folders are one identity, so history would follow them as one entity. Each file is reported, naming the others.
