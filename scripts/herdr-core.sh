#!/bin/sh
# Downloads the version of herdr-core that the integration tests run against into the directory $1,
# checks it, and prints the path of the program. It neither installs nor starts anything. Running
# switchboard does not need this.
set -eu

version=0.1.23
case "$(uname -s)-$(uname -m)" in
Linux-x86_64) target=linux-x86_64 sum=c2779a183d8dae5183e08a3492b7fcb24e95d5da26386428365a884a9c02066d ;;
Linux-aarch64) target=linux-aarch64 sum=7ea2d4a3ed1d5b8b93331f72666aabf6e219dc73c1791a84ab4ff4a6ef93483d ;;
Darwin-arm64) target=macos-aarch64 sum=42627cb9328d181b80aaa82f64e4f404fd7df12f9f8c723269d7208d5ea76d09 ;;
Darwin-x86_64) target=macos-x86_64 sum=e0fb56a1ed6209bfff082ad78344e2b5847fbe3122db55df355d5bbb4c2a8e33 ;;
*)
	echo "there is no herdr-core for this machine" >&2
	exit 1
	;;
esac

mkdir -p "$1"
archive=$1/herdr-core.tar.gz
curl -fsSL --retry 3 -o "$archive" "https://releases.herdr.dev/core/$version/herdr-core-$target.tar.gz"
if command -v sha256sum >/dev/null; then
	echo "$sum  $archive" | sha256sum -c - >&2
else
	echo "$sum  $archive" | shasum -a 256 -c - >&2
fi
tar -xzf "$archive" -C "$1"
echo "$(cd "$1" && pwd)/herdr-core"
