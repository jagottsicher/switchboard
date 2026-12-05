#!/bin/sh
# Regenerates docs/images/chat-demo.svg and docs/images/chat-demo.gif from the same frames: the
# demo test renders the SVG and writes the frames as cells, and tools/demogif, a module of its
# own, draws them into the GIF. The GIF is the file to upload where SVGs are changed on upload,
# such as the media library of WordPress.
#
# It needs DejaVu Sans Mono (and finds Noto Sans Mono and DejaVu Sans as fallbacks) under
# /usr/share/fonts/truetype; set FONTS to another directory with the same layout.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

cd "$root"
DEMO_GIF="$work/cells.json" go test -tags demo ./internal/tui -run '^TestDemoChat$' -count=1 >/dev/null
cd "$root/tools/demogif"
go run . -in "$work/cells.json" -out "$root/docs/images/chat-demo.gif" -fonts "${FONTS:-/usr/share/fonts/truetype}"
ls -l "$root/docs/images/chat-demo.svg" "$root/docs/images/chat-demo.gif"
