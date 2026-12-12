# Verify a release

This guide is for people who want to check that a `diskbench` download comes from the release workflow of this project. Every release is signed with [cosign](https://github.com/sigstore/cosign). The signing uses no key: the workflow that builds the release signs with its GitHub identity, and [Sigstore](https://www.sigstore.dev) records each signature in its public transparency log.

## Before you begin

- cosign 3 or later.

## Verify a release archive

Each archive of a release, and its `checksums.txt`, has a signature next to it: a file with the same name and the ending `.sigstore.json`. To verify an archive, follow these steps:

1. Download the archive and its signature into one directory.
2. In that directory, run the following command:

   ```sh
   cosign verify-blob \
     --certificate-identity "https://github.com/pkgshed/diskbench/.github/workflows/goreleaser.yml@refs/tags/TAG" \
     --certificate-oidc-issuer https://token.actions.githubusercontent.com \
     --bundle ARCHIVE.sigstore.json \
     ARCHIVE
   ```

   Replace the following:

   - `TAG`: the tag of the release, such as `v0.1.0`.
   - `ARCHIVE`: the filename of the archive, such as `diskbench_0.1.0_linux_amd64.tar.gz`.

   When the release workflow of this repository signed exactly this file for exactly this tag, cosign prints the following:

   ```text
   Verified OK
   ```

   A file that changed, or a signature from another repository, workflow, or tag, fails the check.

To verify `checksums.txt`, run the same command with `checksums.txt` in place of `ARCHIVE`.

## Verify the container image

To verify the container image, run the following command:

```sh
cosign verify \
  --certificate-identity "https://github.com/pkgshed/diskbench/.github/workflows/goreleaser.yml@refs/tags/TAG" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  ghcr.io/pkgshed/diskbench:VERSION
```

Replace `VERSION` with the version of the image, such as `0.1.0`, and `TAG` with its tag, such as `v0.1.0`.
