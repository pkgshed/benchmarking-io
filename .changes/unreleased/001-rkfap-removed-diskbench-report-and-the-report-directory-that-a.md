---
kind: Removed
breaking: true
---
* `diskbench report`, and the `report` directory that a run wrote, with its `index.html`, `report.json` and CSV files. A run now leaves its run directory and its run archive. To look at a run, start `diskbench serve` and open the archive in its page. To compare runs, open their archives in the same page. The CSV files of a run are in the `csv` directory of its archive.
* `diskbench viewer`, which wrote the viewer page to a file. Use `diskbench serve` instead.
