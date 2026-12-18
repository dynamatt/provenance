# Release keys

The public halves of the keys that sign a release's `SHA256SUMS`
(DES-0025), one minisign public key file each, named by key ID:
`<ID>.pub`. Every `.pub` here is built into the binary, and
`provenance verify artifact` trusts a manifest signed by any of them unless
`--key` names another.

`go run ./tools/releasekey` makes a key: it writes the public half here and
prints the secret half once, for the release workflow's
`RELEASE_SIGNING_KEY` secret. A retired key stays here, so the releases it
signed still verify.
