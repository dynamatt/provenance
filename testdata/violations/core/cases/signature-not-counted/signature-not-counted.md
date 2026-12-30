---
id: ERR-0047
type: ErrorClass
title: A signature its signer could not make
rule: signature/not-counted
severity: warning
tested_elsewhere: true
---
A valid signature that counts for nothing, because its signer wasn't an approved signer, or didn't hold its role, when it was made (DES-0041). `TestParallelBranches` in `internal/signing` makes one.
