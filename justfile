set allow-duplicate-variables

# Optional modules: mod? allows `just fetch` to work before .just/remote/ exists.
import? '.just/remote/go.just'
import? '.just/remote/md.just'
import? '.just/remote/just.just'

# No documentation site, so md formats every markdown file in the repository.
md_site_dir := ""

# The check of this repository, after the shared slow checks of the go
# module. CI runs each slow check in its own job.
go_extra_slow_checks := "extension-step-check"

# --- Fetch ---

# List the recipes
default:
    @just --list

# Fetch shared justfiles from osapi-justfiles
#
# It clones the latest commit of main from github.com. The raw URL of a branch
# is cached for five minutes, so a run just after a merge got the old modules
# and said nothing (osapi-io/osapi-justfiles#108). raw.githubusercontent.com
# also answered 503 for more than a minute on 25 December 2026. A clone has
# neither problem. The commit goes to .just/remote/VERSION, so a build records
# what it used.
fetch:
    #!/usr/bin/env bash
    set -euo pipefail
    src=$(mktemp -d)
    trap 'rm -rf "$src"' EXIT
    for try in 1 2 3; do
        git clone -q --depth 1 https://github.com/osapi-io/osapi-justfiles "$src" && break
        [ "$try" = 3 ] && exit 1
        sleep 10
    done
    sha=$(git -C "$src" rev-parse HEAD)
    mkdir -p .just/remote
    for module in go md just; do
        cp "$src/$module/$module.just" .just/remote/
    done
    echo "$sha" > .just/remote/VERSION
    echo "osapi-justfiles $sha"

# --- Top-level orchestration ---

# Install all dependencies
deps:
    just go-deps

# Run all tests
#
# md-fmt-check runs here, not in go_slow_checks: CI checks markdown in its own
# workflow, and the Go check jobs have no uv. Without it, a page that is not
# formatted passed the local gate (osapi-io/gohai#790).
test:
    just go-test
    just md-fmt-check

# Build and run the typed steps that osapi extension generate writes
#
# gen/step of an extension module calls HostStep of this repository. osapi
# does not build it, so this check does. It generates testdata/acme with the
# osapi of go.mod, builds it against this checkout, and runs its plan test
# against a fake API.
extension-step-check:
    #!/usr/bin/env bash
    set -euo pipefail
    root=$PWD
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    cp -R testdata/acme "$tmp/acme"
    cd "$tmp/acme"
    # The osapi of go.mod: path version, then => dir for a replace.
    set -- $(go -C "$root" list -m github.com/osapi-io/osapi)
    go mod edit -require "github.com/osapi-io/osapi@$2" \
        -replace "github.com/osapi-io/osapi-orchestrator=$root"
    if [ "${3:-}" = "=>" ]; then
        go mod edit -replace "github.com/osapi-io/osapi=$(cd "$root" && cd "$4" && pwd)"
    fi
    # The module imports its gen packages, which do not exist yet.
    go mod tidy -e >/dev/null 2>&1
    go tool osapi extension generate >/dev/null
    [ -f gen/step/step.go ] || { echo "osapi extension generate wrote no gen/step" >&2; exit 1; }
    go vet ./...
    go test -count=1 ./...

# Generate code
generate:
    just go-generate

# Format, lint, and generate before committing
ready:
    just generate
    just md-fmt
    just go-fmt
    just go-vet
    just just-fmt
