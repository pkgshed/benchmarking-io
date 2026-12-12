---
kind: Added
---
* The viewer page reads the results in plain words. Each test card holds its readings below its charts, closed until the reader opens them: what the numbers show, with the numbers they rest on, and what they likely mean, such as where a sweep stops gaining throughput, how the page cache changes a test, how many synced writes a drive takes, how long the latency tail is, how steady a long run stays, and whether the drive slowed down when it got hot. A conclusion after the tests lists the most notable readings and sums up how each run compares with the baseline. Notices warn about results faster than the link of the disk carries, and about tests that the CPU limited.
* The run details say what an NVMe drive counted written during the run and how far its wear indicator rose.
* In a comparison, a difference smaller than how much the runs varied from second to second shows as a hollow dot in the chart of the tests relative to the baseline, and the test card and the conclusion say so.
