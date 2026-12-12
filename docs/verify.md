# Verify a release

Every release is signed with [cosign](https://github.com/sigstore/cosign). The signing uses no key: the workflow that builds the release signs with its GitHub identity, and [Sigstore](https://www.sigstore.dev) records each signature in its public transparency log. To verify a download, you need cosign 3 or later.

Each archive of a release, and its `checksums.txt`, has a signature next to it: a file with the same name and the ending `.sigstore.json`. To verify an archive, download it with its signature into one directory, and run the following command there:

```sh
cosign verify-blob \
  --certificate-identity "https://github.com/pkgshed/diskbench/.github/workflows/goreleaser.yml@refs/tags/TAG" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --bundle ARCHIVE.sigstore.json \
  ARCHIVE
```

Replace `TAG` with the tag of the release, such as `v0.1.0`, and `ARCHIVE` with the name of the archive, such as `diskbench_0.1.0_linux_amd64.tar.gz`. cosign prints `Verified OK` when the workflow of this repository signed exactly this file for exactly this tag. A file that changed, or a signature from another repository, workflow or tag, fails.

To verify the container image, run the following command:

```sh
cosign verify \
  --certificate-identity "https://github.com/pkgshed/diskbench/.github/workflows/goreleaser.yml@refs/tags/TAG" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  ghcr.io/pkgshed/diskbench:VERSION
```

Replace `VERSION` with the version of the image, such as `0.1.0`, and `TAG` with its tag, such as `v0.1.0`.
