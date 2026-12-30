---
id: ERR-0048
type: ErrorClass
title: An entity whose own signatures change what it shows
rule: signature/unsettled
severity: error
tested_elsewhere: true
---
An entity whose content depends on its own approval, such as a document that lists the approved documents: signing it changes what was signed, so no signature of it can hold (DES-0040). `TestQueriesOverStatus` in `internal/signing` shows it.
