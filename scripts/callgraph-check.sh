#!/bin/sh
# Checks that docs/images/callgraph.svg in the working tree shows the same call graph as the
# committed file. Run it after ./scripts/callgraph.sh.
#
# The layout of graphviz uses floating point, and a spline can take a slightly different route on
# another machine for the same graph. So the check ignores the geometry attributes (coordinates
# and sizes) and compares everything else: every node, edge, label and tooltip.
set -eu

file=docs/images/callgraph.svg
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

strip() {
	sed -E 's/ (d|points|x|y|cx|cy|rx|ry|width|height|viewBox|transform)="[^"]*"//g'
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git show "HEAD:$file" | strip >"$work/committed"
strip <"$file" >"$work/generated"
if ! diff -u "$work/committed" "$work/generated"; then
	echo "$file is out of date; run ./scripts/callgraph.sh and commit the result" >&2
	exit 1
fi
