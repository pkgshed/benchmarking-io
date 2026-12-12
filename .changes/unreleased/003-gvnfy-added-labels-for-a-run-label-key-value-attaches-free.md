---
kind: Added
---
* Labels for a run: `--label KEY=VALUE` attaches free text to a run, such as `--label raid=raid10`, and can be repeated. `diskbench` records the labels in `run.json` and in the run archive, where `csv/labels.csv` lists them. A label may not use the key of a setting, such as `ioengine`, which has a flag of its own.
