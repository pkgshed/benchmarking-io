---
kind: Changed
breaking: true
---
* `--name TEXT` names a run, and `--label` now takes a label as `KEY=VALUE`. Replace `--label TEXT` with `--name TEXT`. `run.json` and the run document of an archive hold the name of a run as `name` instead of `label`, in schema version 2. `diskbench` and the viewer page still read the run directories and the archives of version 0.1.0.
