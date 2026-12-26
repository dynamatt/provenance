---
id: ERR-0044
type: ErrorClass
title: An entity file renamed by hand since HEAD
rule: content/identity-changed
severity: warning
tested_elsewhere: true
---
An entity whose file was renamed since HEAD, other than to its own identity's digits as `fmt` names it, has a new identity, and its history starts again (DES-0059). The check compares the working tree with HEAD, so a committed example can't show it: `TestIdentityChanged` in `internal/load` and a step in `scripts/acceptance.sh` do.
