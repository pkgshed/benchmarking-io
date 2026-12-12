# Development

This guide is for people who change `diskbench`. It shows how to build `diskbench`, run its tests, and check a change before you send it, and it explains how the viewer page, the changelog, and the releases work.

## Before you begin

You need the following:

- Go 1.27 or later. The Go tools of the project, such as the linter, are pinned in the repository and need no installation.
- [just](https://just.systems), which runs the tasks of the project.
- To build `diskbench` with the viewer page, and to change the page: [bun](https://bun.sh) and [Node.js](https://nodejs.org), in the versions that [Viewer page](#viewer-page) names.

The tests need neither fio nor a disk.

## Build, test, and check

`diskbench` comes in two builds:

- With the viewer page: the build tag `viewer` embeds the built frontend. The releases and the container image are this build.
- Without the viewer page: a plain `go build` or `go install`, which needs only Go. It runs benchmarks and writes archives, and its `serve` command fails with an error.

To build `diskbench` with the viewer page into the repository root, run the following command:

```sh
just build
```

`just build` builds the frontend first. With the `viewer` tag and without a built frontend, the Go build fails, so a build never leaves the page out by accident. To build without the viewer page, run `go build ./cmd/diskbench`.

To run the Go tests of the build without the viewer page, run the following command:

```sh
just test
```

Before you send a change, run every check that CI runs:

```sh
just check
```

`just check` lints and tests the Go code in both builds, lints and tests the viewer page, validates the change files, and fails when a generated file is out of date. It needs bun and Node.js. A change that users notice also needs a change file; see [Changelog](#changelog).

## Tasks

The [justfile](../justfile) holds the common tasks. To list them, run `just`. The following recipes are the main ones:

| Recipe | Effect |
| --- | --- |
| `just build` | Builds the frontend, then `diskbench` with the viewer page into the repository root. |
| `just check` | Runs every check: Go lint and tests in both builds, the change files, frontend lint, types, and tests, and the freshness of generated files. |
| `just lint`, `just test` | Lints the build without the viewer page with the rules in [`.golangci.yml`](../.golangci.yml), and tests it. They need only Go. |
| `just lint-viewer`, `just test-viewer` | Lints and tests the build with the viewer page, after building the frontend. |
| `just fmt` | Formats the Go and frontend code. |
| `just update-golden` | Rewrites the golden files under `testdata/` after an intended output change. |
| `just generate-types` | Generates the TypeScript types of the report data from `internal/report/model.go` again. |
| `just generate-licences` | Collects the licence texts of the Go modules in `diskbench` into `internal/licences/go-modules.json`. Run it after a Go dependency changes. It needs `jq`. |
| `just frontend-dev` | Serves the viewer page with live reload, with the run of the Go test fixture already open. |
| `just frontend-build` | Builds the viewer page into `internal/viewer/dist`. |
| `just demo-run` | Runs a short benchmark on tmpfs and writes its archive, so that you can check changes to the viewer page without wearing a disk. |
| `just change` | Records a change for the changelog; see [Changelog](#changelog). |
| `just changes` | Checks the change files and the changelog. |

golangci-lint, tygo, wlz, and frz are pinned in their own modules below [`tools`](../tools), and run through `go tool`, so they need no separate installation. Recipes longer than a few lines live in [`scripts`](../scripts).

## Code layout

The code is organized as follows:

| Path | Responsibility |
| --- | --- |
| `cmd/diskbench` | Command-line interface |
| `suite` | Built-in job files and profiles, embedded into the binary |
| `internal/jobfile` | Job file header, sections, reporting groups, and duration estimates |
| `internal/profile`, `internal/catalogue` | Profiles and suite loading |
| `internal/target` | Target inspection, device resolution through sysfs, and safety checks |
| `internal/runner` | Running fio, the monitor, and `smartctl`; the run manifest |
| `internal/fio` | Parsing the JSON+ output, logs, and histograms of fio |
| `internal/results`, `internal/headline` | Loading runs, timeline analysis, and the headline number of each test |
| `internal/report` | The run document and its CSV files |
| `internal/archive` | Run archives |
| `internal/viewer` | The built viewer page, embedded with the `viewer` build tag, and the handler that serves it |
| `web/viewer` | The viewer page: a Solid and TypeScript app with routes |

## Tests

The tests use recorded fio output and need neither fio nor a disk. They follow the arrange, act, assert pattern with testify, and load their inputs from `testdata/` directories. Large expected outputs, such as the CSV exports and the plan text, are golden files that `gotest.tools/v3/golden` compares. After an intended change, review the diff of `just update-golden`.

The frontend tests use vitest. They cover the formatting, data access, comparison, readings, archive reading, and chart building code.

## Viewer page

The viewer page, which `diskbench serve` serves, lives in [`web/viewer`](../web/viewer): a [Solid](https://www.solidjs.com) app in TypeScript, built with Vite into a page with separate script and style files. It draws its charts with a tree-shaken build of [Apache ECharts](https://echarts.apache.org). The frontend tools need [bun](https://bun.sh) and [Node.js](https://nodejs.org), which runs Vite and vitest. The `packageManager` field of `web/viewer/package.json` names the bun version, `web/viewer/.nvmrc` names the Node.js version, and the lockfile pins every package.

### Build and embedding

The build writes the page and its assets into `internal/viewer/dist`, which isn't committed. The `internal/viewer` package embeds that directory when the `viewer` build tag is set, and reports that the page is missing otherwise. The page holds no run: its reader opens run archives in it.

The page starts with a small script: its shell, with the empty state and the archive reader. Everything that shows runs, in `web/viewer/src/RunView.tsx`, loads when the reader opens the first archive. The chart library is part of that module, so code that the shell imports must not import a chart.

### Routes

The page has routes, which [Solid Router](https://github.com/solidjs/solid-router) shows. `web/viewer/src/router.ts` lists them:

- `/`: the viewer.
- `/about`: the About page.
- Every other address: a not-found page.

The root layout in `web/viewer/src/App.tsx` stays mounted while the reader moves between routes, and it holds the open runs, so that they stay open.

Within the viewer, the part of the address after `#` names a section or a test card of the report by its anchor, such as `#random-performance--4-kib-random-write-qd32`. `web/viewer/src/model/anchors.ts` makes the anchors from the titles on the page. The router follows the links to them, so Back returns to where the reader was. `web/viewer/src/address.ts` adds what the router leaves out: a link to the address that the page is at already scrolls there again, and a shared address leads to its part once the report first shows. The router marks a link as the current page whatever follows its `#`, so a link within the page sets `aria-current` itself.

### Styles, controls, and font

The page takes its styles from [UnoCSS](https://unocss.dev) and its wind4 preset, which follows the class names of Tailwind CSS 4. The components carry the utility classes. `web/viewer/uno.config.ts` names the colours of the theme and the shortcuts that several components share, such as `card` and `data-table`. `web/viewer/src/base.css` holds what utilities can't carry: the colour tokens of the light and dark themes, which the charts read as well, the defaults of plain elements, and the chart tooltips, which ECharts builds outside the components. UnoCSS finds the classes in the source files, so a class name must appear there in full, and not be put together at runtime.

The menus, selects, toggle buttons, and hints come from [Kobalte](https://kobalte.dev), a library of accessible controls without styles, and the icons come from [Lucide](https://lucide.dev). `web/viewer/src/components/ui.tsx` wraps the controls of Kobalte, so that the other components never use Kobalte directly. Import each icon from its own module, such as `@lucide/solid/icons/sun`.

The page sets all of its text in [Commit Mono](https://commitmono.com), from the Fontsource package. The build bundles the font with the page, because the security policy loads fonts only from the server. The charts draw their text on a canvas and measure it once, so `web/viewer/src/main.tsx` loads the weights of the font before the page renders.

### Readings

The readings of the report live in `web/viewer/src/model/readings`, with one pure function for each kind of reading. Each threshold is a named constant with a comment that gives its reason, and each reading has tests for the cases in which it stays silent.

### Server

`diskbench serve` serves the files of the build, and the page for every address that could be a route. A path that looks like a file, with an extension or below `assets`, isn't found when the build lacks it. The server serves nothing else.

The server writes its version into the `diskbench-version` meta element of the page, which the app bar shows. The page source holds the placeholder `dev` there, which the development server keeps, and the server refuses a build whose page lacks that element.

The assets carry a hash of their content in their names, so browsers may keep them, and browsers always check the page itself again. The content security policy of the server allows scripts and styles only from the server, and forbids the page every connection, so an opened archive can't leave the browser. The page therefore has no inline scripts or styles.

### Report data

[tygo](https://github.com/gzuidhof/tygo) generates the TypeScript types of the report data from the Go model, so that both sides change together. The Go tests keep the document of a sample run as the golden file `internal/report/testdata/run-report.json.golden`, and the frontend tests and the development server use it as their data. Merging runs and comparing them happen only in the page, in `web/viewer/src/model`.

The page reads archives with its own small zip reader in `web/viewer/src/archive`, on the `DecompressionStream` of the browser. It reads only the entries that it needs, and checks their size limits and checksums. The Go tests keep the archive of the sample run as the golden file `internal/archive/testdata/fixture.diskbench.zip.golden`, and the frontend tests read the same file, so a format change on either side fails a test.

### Licence notices

A build plugin, `web/viewer/build/notices.ts`, collects the licence texts of every package that ends up in the build, including the code that loads on demand. It writes them next to the page in two files:

- `third-party-licences.txt` holds the notices of the viewer packages as text, for `diskbench licences`.
- `third-party-licences.js` is a script module with one entry per dependency: the viewer packages, and the Go modules from `internal/licences/go-modules.json`. The About page loads that module, and lists the dependencies, each with its notice closed until the reader opens it. The page loads a script module because the security policy forbids it to fetch a file.

The build fails when a package has no licence text.

`diskbench licences` prints the licence texts of everything third-party in the binary. The texts of the Go modules, and of the Go standard library and runtime, come from `internal/licences/go-modules.json`. The file is committed, because a plain `go install` must find it, and `just check` fails when it's out of date. The texts of the viewer packages come from the frontend build, so only a build with the viewer page prints them.

## Changelog

[`CHANGELOG.md`](../CHANGELOG.md) lists the changes of each release. [wandelzeug](https://github.com/pkgshed/wandelzeug) writes it from change files in `.changes/unreleased`, one Markdown file per change, so that branches don't conflict over the changelog. Its configuration is [`.changes/wandelzeug.yaml`](../.changes/wandelzeug.yaml).

When users of `diskbench` notice a change, such as a new option, a changed default, or a fixed bug, record it on the same branch:

```sh
just change
```

`just change` runs `wlz new`, which asks for the kind of the change, such as `Added` or `Fixed`, and the text of its entry. To record a change without questions, pass both as options:

```sh
just change --kind Added --body "* TEXT"
```

Replace `TEXT` with the entry as users read it, for example `` `--keep-data` for `run`, which keeps the data file after the run``. The kinds `Changed` and `Fixed` also take `--breaking` or `--no-breaking`. Commit the change file together with the change. Refactoring, tests, and CI need no change file.

`just check` validates the change files and the changelog. Don't edit the changelog between its `wlz` markers by hand: wandelzeug writes the releases there from the change files.

## Continuous integration and releases

Three GitHub Actions workflows in [`.github/workflows`](../.github/workflows) start on events. Two of them call a fourth, `goreleaser.yml`, which holds the GoReleaser steps. The following table lists the three:

| Workflow | Runs on | Effect |
| --- | --- | --- |
| CI | Pushes to `main`, pull requests | Runs `just check`. |
| Release | Pushed version tags such as `v1.2.0` | Runs the CI checks, then calls `goreleaser.yml` to build, sign, and publish the release with [GoReleaser](https://goreleaser.com): the archives, the container image, and the notes from the changelog. |
| Release rehearsal | Pushes to `main`, pull requests | Calls `goreleaser.yml` without publishing: releases the pending changes with frz in the runner's checkout, runs the GoReleaser steps, and builds and checks the container image. |

The workflows install the tool versions that the repository names: Go from `go.mod`, Node.js and bun as [Viewer page](#viewer-page) describes, and `just` from the CI workflow. `goreleaser.yml` needs Node.js and bun as well, because a release includes the viewer page: GoReleaser builds the frontend first, and then builds the binaries with the `viewer` tag. GoReleaser and cosign are the exceptions to the `tools` modules: their versions are pinned in `goreleaser.yml`, and their actions install them there.

[`.goreleaser.yaml`](../.goreleaser.yaml) configures the release: `tar.gz` archives for Linux on amd64 and arm64, a checksum file, and the container image. The description of each GitHub release holds the notes of its version from the changelog, which `frz notes` renders. The configuration fixes timestamps, owners, and file modes, so that rebuilding a commit gives identical archives.

The [`Dockerfile`](../Dockerfile) describes the container image: an Alpine Linux base, pinned by its digest, with fio and smartmontools, pinned by their versions. GoReleaser copies the binaries that it built into the image, for amd64 and arm64, and pushes the image to the GitHub container registry as `ghcr.io/pkgshed/diskbench`, with the version and `latest` as its tags. A pre-release doesn't move `latest`. The workflow also pins the QEMU and BuildKit images that build the image.

GoReleaser signs each archive, the checksum file, and the pushed image with cosign, as [Verify a release](verify.md) describes. The release workflow grants the job the identity token that cosign signs with, so the repository holds no signing key.

The rehearsal runs `frz release` in the runner's checkout. When no change is pending, it records a stand-in change first. It then builds the release with its notes, without publishing, and checks that the binary reports the new tag, that it includes and serves the viewer page, and that the archives match their checksums. [`scripts/check-viewer.sh`](../scripts/check-viewer.sh) checks the viewer page.

GoReleaser builds images only while it publishes, so the rehearsal builds them with a snapshot, which pushes nothing. [`scripts/check-image.sh`](../scripts/check-image.sh) then checks that the amd64 image includes the viewer page and runs three short jobs in it, and that the arm64 image starts `diskbench` and fio under emulation. The rehearsal installs cosign but signs nothing, because every signature goes into the public log of Sigstore.

When the rehearsal and CI pass on a commit of `main`, releasing that commit succeeds, except for the signing, the login to the registry, and the push of the image, which only a release runs.

## Release

Releases use [freigabezeug](https://github.com/pkgshed/freigabezeug), which runs wandelzeug as its changelog engine, as [`.changes/freigabezeug.yaml`](../.changes/freigabezeug.yaml) configures. frz runs the engine as the `wlz` on `PATH`. `just release` builds the pinned wlz into the ignored `bin` directory and puts it first on `PATH`, so you need no wlz of your own. To run `frz` yourself, without `just`, install wlz 0.5.0 or later.

To release the pending changes of `main` after its CI and rehearsal passed, follow these steps:

1. Check the release without changing anything:

   ```sh
   just release --dry-run
   ```

   The output names the version, which the kinds of the pending changes decide, for example `0.1.0`.

2. Release the pending changes:

   ```sh
   just release
   ```

   frz has wandelzeug write the release into `CHANGELOG.md` and delete its change files. It commits the result as `release VERSION`, and tags the commit with an annotated tag such as `v0.1.0`. git signs the tag when `tag.gpgSign` is on. frz pushes nothing.

3. Push the release commit and its tag:

   ```sh
   git push --atomic origin main TAG
   ```

   Replace `TAG` with the tag that frz created, for example `v0.1.0`. The tag starts the release workflow, which signs and publishes the GitHub release and the container image.

To see the notes of a release as its GitHub release shows them, run `just release-notes VERSION`, for example `just release-notes 0.1.0`. `diskbench --version` of a released binary reports its tag.
