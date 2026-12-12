---
kind: Changed
breaking: true
---
* A `diskbench` that `go install` builds no longer includes the viewer page, and `diskbench serve` fails in it with a message that says so. The release archives and the container image include the viewer page. To look at runs, install one of them.
