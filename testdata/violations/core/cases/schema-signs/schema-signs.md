---
id: ERR-0049
type: ErrorClass
title: What a role may sign, given by a query that cannot run
rule: schema/signs
severity: error
tested_elsewhere: true
---
A row of the signer type's `signs:` that names a type or field the schema does not have, or a `signs:` under which nobody could approve a signer (DES-0039). It is tested elsewhere because a schema has one signer type. `TestSigns` in `internal/signing` shows it.
