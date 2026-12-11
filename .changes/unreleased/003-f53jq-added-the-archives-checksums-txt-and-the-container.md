---
kind: Added
---
* The archives, `checksums.txt` and the container image of each release are signed with cosign, without a key, through the GitHub identity of the release workflow. Each signed file has its signature next to it as `FILE.sigstore.json`. To verify a download, see "Verify a release" in the README.
