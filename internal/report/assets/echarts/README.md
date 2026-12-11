# Apache ECharts

This directory vendors the minified browser build of [Apache ECharts](https://echarts.apache.org/) so that generated reports work offline. The diskbench binary embeds `echarts.min.js` into every HTML report.

- Version: 6.1.0
- Source: the `dist/echarts.min.js` file of the npm package `echarts@6.1.0`
- npm tarball SHA-1: `ae0f68590f5ebbd728d900907c27acde7c5456d1`
- `echarts.min.js` SHA-256: `b66b25aeb4df84e33199dc21694014d336d222cbd9deb0e5a7c14bd6aa0d0fd0`

Apache ECharts is licensed under the Apache License 2.0, see `LICENSE` and `NOTICE`. It embeds parts of d3.js under the BSD 3-Clause licence, see `LICENSE-d3`.

To update, download the new package with `npm pack echarts@<version>`, copy `package/dist/echarts.min.js`, `package/LICENSE`, `package/NOTICE` and `package/licenses/LICENSE-d3` here, and update the version and checksums above.
