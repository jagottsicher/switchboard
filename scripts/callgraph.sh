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

# Force the toolchain go.mod pins, read from go.mod itself rather than from "go env GOVERSION":
# that reports whichever Go is already running, and Go never downgrades on its own when the one
# installed is newer than go.mod requires. go-callvis embeds the exact source line of every
# standard-library function it reaches, and those lines shift between Go patch versions, so a
# locally installed Go newer than CI's toolchain regenerates a callgraph that never matches what
# CI commits. Exporting it here also covers the go-callvis invocation below, which shells out to
# "go list" on its own.
toolchain=go$(sed -n 's/^toolchain go//p' "$root/go.mod")
export GOTOOLCHAIN=$toolchain

git clone -q https://github.com/ofabry/go-callvis.git "$work/go-callvis"
cd "$work/go-callvis"
git checkout -q "$CALLVIS_COMMIT"
git apply "$root/.github/callgraph-patches/go-callvis-determinism.patch"
go get golang.org/x/tools@"$X_TOOLS" >/dev/null 2>&1
GOBIN="$work/bin" go install .

cd "$root"
mkdir -p docs/images
"$work/bin/go-callvis" \
	-focus github.com/jagottsicher/switchboard/cmd/switchboard \
	-file docs/images/callgraph \
	-rankdir TB \
	./...
rm -f docs/images/callgraph.gv
