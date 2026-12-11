# Common project tasks. Run `just` to list them.

golangci_lint := "go tool -modfile=tools/golangci-lint/go.mod golangci-lint"
tygo := "go tool -modfile=tools/tygo/go.mod tygo"
frontend := "web/report"

# List the recipes.
default:
    @just --list

# Build the diskbench binary into the repository root.
build:
    go build -o diskbench ./cmd/diskbench

# Run all Go tests.
test:
    go test ./...

# Rewrite the golden files of the packages that use them.
update-golden:
    go test $(grep -rl --include='*_test.go' --exclude-dir=node_modules 'gotest.tools/v3/golden' . | xargs -n1 dirname | sort -u) -update

# Run the static checks of the Go code.
lint:
    {{golangci_lint}} run ./...

# Format the Go and frontend code.
fmt: frontend-install
    {{golangci_lint}} fmt ./...
    cd {{frontend}} && bun run lint --write

# Run every check: Go, frontend, and the freshness of generated files.
check: lint test frontend-check check-generated

# Tidy the main module and the tool modules.
tidy:
    go mod tidy
    cd tools/golangci-lint && go mod tidy
    cd tools/tygo && go mod tidy

# Generate the TypeScript types of the report data from the Go model.
generate-types:
    {{tygo}} generate

# Install the pinned frontend dependencies.
frontend-install:
    cd {{frontend}} && bun install --frozen-lockfile

# Build the report page into the Go report package, which embeds it.
frontend-build: frontend-install
    cd {{frontend}} && bun run build

# Lint, type-check and test the frontend.
frontend-check: frontend-install
    cd {{frontend}} && bun run lint && bun run typecheck && bun run test

# Serve the report page with live reload, on the data of the Go test fixture.
frontend-dev: frontend-install
    cd {{frontend}} && bun run dev

# Fail when the committed types or frontend build differ from their sources.
check-generated: generate-types frontend-build
    git diff --exit-code -- {{frontend}}/src/model/generated.ts internal/report/frontend/index.html

# Build a sample report from a short run on tmpfs; the numbers measure memory.
demo-report:
    scripts/demo-report.sh

# Remove the built binary.
clean:
    rm -f diskbench
