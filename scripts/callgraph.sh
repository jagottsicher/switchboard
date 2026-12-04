#!/bin/sh
# Regenerates docs/images/callgraph.svg, the call graph of switchboard from its command package.
#
# It builds go-callvis at a pinned commit, with a patch that makes its output reproducible (see
# .github/callgraph-patches/README.md), in a temporary directory, and runs it on the repository.
# The CI workflow "Callgraph and code index" runs the same script and fails if
# scripts/callgraph-check.sh finds that the committed file shows a different graph.
#
# The patch and the approach are taken from github.com/jagottsicher/breakthrough (Apache-2.0,
# same author).
set -eu

CALLVIS_COMMIT=67a26605e208542065d44b34a28948dde3af8d1c
X_TOOLS=v0.49.0

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

git clone -q https://github.com/ofabry/go-callvis.git "$work/go-callvis"
cd "$work/go-callvis"
git checkout -q "$CALLVIS_COMMIT"
git apply "$root/.github/callgraph-patches/go-callvis-determinism.patch"
# Build with the Go version of switchboard: go-callvis cannot load packages that need a newer Go
# than the one it was built with.
toolchain=$(cd "$root" && go env GOVERSION)
GOTOOLCHAIN=$toolchain go get golang.org/x/tools@"$X_TOOLS" >/dev/null 2>&1
GOTOOLCHAIN=$toolchain GOBIN="$work/bin" go install .

cd "$root"
mkdir -p docs/images
"$work/bin/go-callvis" \
	-focus github.com/jagottsicher/switchboard/cmd/switchboard \
	-file docs/images/callgraph \
	-rankdir TB \
	./...
rm -f docs/images/callgraph.gv
