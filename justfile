# Common project tasks. Run `just` to list them.

golangci_lint := "go tool -modfile=tools/golangci-lint/go.mod golangci-lint"
tygo := "go tool -modfile=tools/tygo/go.mod tygo"
wlz := "go tool -modfile=tools/wandelzeug/go.mod wlz"
frz := "go tool -modfile=tools/freigabezeug/go.mod frz"
frontend := "web/viewer"

# frz runs the wlz on PATH as its changelog engine. The recipes that run
# frz build the pinned wlz into this directory and put it first on PATH,
# so a release never depends on a wlz that happens to be installed.
tool_bin := justfile_directory() / "bin"

# List the recipes.
default:
    @just --list

# diskbench comes in two builds. The "viewer" build tag includes the
# viewer page, whose frontend build needs bun and Node.js. Without the
# tag, as "go install" builds it, diskbench needs only Go and has no
# serve command that works.

# Build diskbench with the viewer page into the repository root.
build: frontend-build
    go build -tags viewer -o diskbench ./cmd/diskbench

# Run the Go tests of the build without the viewer page.
test:
    go test ./...

# Run the Go tests of the build with the viewer page.
test-viewer: frontend-build
    go test -tags viewer ./...

# Rewrite the golden files of the packages that use them.
update-golden:
    go test $(grep -rl --include='*_test.go' --exclude-dir=node_modules 'gotest.tools/v3/golden' . | xargs -n1 dirname | sort -u) -update

# Run the static checks of the Go code of the build without the viewer page.
lint:
    {{golangci_lint}} run ./...

# Run the static checks of the Go code of the build with the viewer page.
lint-viewer: frontend-build
    {{golangci_lint}} run --build-tags viewer ./...

# Format the Go and frontend code.
fmt: frontend-install
    {{golangci_lint}} fmt ./...
    cd {{frontend}} && bun run lint --write

# Run every check: Go in both builds, change files, frontend, and the freshness of generated files.
check: lint test changes frontend-check lint-viewer test-viewer check-generated

# Tidy the main module and the tool modules.
tidy:
    go mod tidy
    cd tools/golangci-lint && go mod tidy
    cd tools/tygo && go mod tidy
    cd tools/wandelzeug && go mod tidy
    cd tools/freigabezeug && go mod tidy

# Without options, wlz asks for the kind and the text. With options, it
# asks nothing, for example:
#   just change --kind Fixed --no-breaking --body "* A crash when the target is a symlink"
[doc("Record a change for the changelog with the pinned wlz.")]
[positional-arguments]
change *ARGS:
    {{wlz}} new "$@"

# Check the unreleased change files and the changelog.
changes:
    {{wlz}} check

# frz has wlz write the pending changes into the changelog, commits them
# as "release VERSION", and tags the commit. It pushes nothing. With
# --dry-run, it only runs the checks of the release:
#   just release --dry-run
[doc("Release the pending changes with the pinned frz.")]
[positional-arguments]
release *ARGS: build-wlz
    PATH={{quote(tool_bin)}}:"$PATH" {{frz}} release "$@"

# The GitHub release of a version shows the same notes.
[doc("Print the notes of a released VERSION, such as 1.2.0.")]
release-notes VERSION: build-wlz
    PATH={{quote(tool_bin)}}:"$PATH" {{frz}} notes {{quote(VERSION)}}

# Build the pinned wlz into the directory that the frz recipes put on PATH.
[private]
build-wlz:
    go build -modfile=tools/wandelzeug/go.mod -o {{quote(tool_bin / "wlz")}} github.com/pkgshed/wandelzeug/cmd/wlz

# Generate the TypeScript types of the report data from the Go model.
generate-types:
    {{tygo}} generate

# Install the pinned frontend dependencies.
frontend-install:
    cd {{frontend}} && bun install --frozen-lockfile

# Build the viewer page into the Go viewer package, where a build with the viewer tag embeds it.
frontend-build: frontend-install
    cd {{frontend}} && bun run build

# Lint, type-check and test the frontend.
frontend-check: frontend-install
    cd {{frontend}} && bun run lint && bun run typecheck && bun run test

# Serve the viewer page with live reload, on the data of the Go test fixture.
frontend-dev: frontend-install
    cd {{frontend}} && bun run dev

# Collect the licence texts of the Go modules in diskbench, for "diskbench licences".
generate-licences:
    scripts/generate-licences.sh

# Fail when the committed types or licence texts differ from their sources.
check-generated: generate-types generate-licences
    git diff --exit-code -- {{frontend}}/src/model/generated.ts internal/licences/go-modules.json

# Run a short benchmark on tmpfs and write its archive; the numbers measure memory.
demo-run:
    scripts/demo-run.sh

# Remove the built binary.
clean:
    rm -f diskbench
