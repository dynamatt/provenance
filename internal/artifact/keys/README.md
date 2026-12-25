# Release keys

One key signs every release's `SHA256SUMS` (DES-0025); a release does not
get a key of its own. Its public half is here, a minisign public key file
named by key ID: `<ID>.pub`. There is more than one file only when the key
is being replaced, or has been. Every `.pub` here is built into the binary, and
`provenance verify artifact` trusts a manifest signed by any of them unless
`--key` names another.

`go run ./tools/releasekey` makes a key: it writes the public half here and
prints the secret half once, for the release workflow's
`RELEASE_SIGNING_KEY` secret. Make one only to replace the key.

What happens to the old key's file depends on why it was replaced:

- **Retired**, its secret never exposed: keep the file, so the releases it
  signed still verify.
- **Leaked**, or possibly so: delete the file, so new binaries don't trust
  what someone else may sign with it. The releases it signed then fail to
  verify with new binaries, and binaries already released still trust it.

A new key is also published on the website's *Verifying a binary* page
(`provenance-website`, `content/docs/concepts/verifying-a-binary.md`), in
the same pull request's epic, so the two copies can be checked against
each other.
