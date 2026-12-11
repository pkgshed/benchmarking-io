# Common project tasks. Run `just` to list them.

golangci_lint := "go tool -modfile=tools/golangci-lint/go.mod golangci-lint"
tygo := "go tool -modfile=tools/tygo/go.mod tygo"

# List the recipes.
default:
    @just --list

# Build the diskbench binary into the repository root.
build:
    go build -o diskbench ./cmd/diskbench

# Run all tests.
test:
    go test ./...

# Rewrite the golden files of the packages that use them.
update-golden:
    go test $(grep -rl --include='*_test.go' 'gotest.tools/v3/golden' . | xargs -n1 dirname | sort -u) -update

# Run the static checks.
lint:
    {{golangci_lint}} run ./...

# Format the Go code and sort its imports.
fmt:
    {{golangci_lint}} fmt ./...

# Check the syntax of the report script; needs Node.js.
check-js:
    node --check internal/report/assets/report.js

# Run the static checks and all tests.
check: lint test

# Tidy the main module and the tool modules.
tidy:
    go mod tidy
    cd tools/golangci-lint && go mod tidy
    cd tools/tygo && go mod tidy

# Generate the TypeScript types of the report data from the Go model.
generate-types:
    {{tygo}} generate

# Build a sample report from a short run on tmpfs; the numbers measure memory.
demo-report:
    scripts/demo-report.sh

# Vendor another Apache ECharts release, for example `just update-echarts 6.1.0`.
update-echarts version:
    scripts/update-echarts.sh {{version}}

# Remove the built binary.
clean:
    rm -f diskbench
