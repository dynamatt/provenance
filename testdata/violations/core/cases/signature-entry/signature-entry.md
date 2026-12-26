---
id: ERR-0046
type: ErrorClass
title: A signature that is not valid
rule: signature/entry
severity: error
tested_elsewhere: true
---
A file in `signatures/` that isn't an entry, was changed since it was signed, or whose timestamp doesn't verify; or an entry another was made on top of that is no longer there (DES-0040). `TestTampering` in `internal/signing` shows it.
