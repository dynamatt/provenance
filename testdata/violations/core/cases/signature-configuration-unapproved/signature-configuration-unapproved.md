---
id: ERR-0045
type: ErrorClass
title: A schema, rule or template changed since it was approved
rule: signature/configuration-unapproved
severity: error
tested_elsewhere: true
---
Once a project has signatures, its schema, rules and templates are approved by a signature of their own, `provenance sign --configuration`; a file added, changed or removed since is reported until the configuration is signed again (DES-0060). `TestConfiguration` in `internal/signing` shows it.
