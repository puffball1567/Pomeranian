#!/bin/sh
# Install from the checkout containing this script, or fetch the pinned tag
# when the installer is read from standard input.
set -eu
version=0.3.2
for tool in go clang++; do
    command -v "$tool" >/dev/null || { echo "Missing required tool: $tool" >&2; exit 1; }
done
case "$0" in
    */install.sh|install.sh)
        root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
        ;;
    *)
        work=$(mktemp -d)
        trap 'rm -rf -- "$work"' EXIT
        root="$work/pomeranian"
        git clone --quiet --depth 1 --branch "v$version" https://github.com/puffball1567/pomeranian.git "$root"
        ;;
esac
cd "$root"
GOWORK=off GOFLAGS= GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomec self install \
    --source "$root" --version "$version" "$@"
bin=${POMEC_BIN:-"$HOME/.local/bin"}
case ":${PATH-}:" in
    *":$bin:"*) ;;
    *) printf 'Add %s to PATH to run pomec from any directory.\n' "$bin" ;;
esac
