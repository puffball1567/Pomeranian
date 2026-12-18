#!/bin/sh
# Install from the checkout containing this script, or use the published Go
# module when the installer is read from standard input.
set -eu
for tool in go clang++; do
    command -v "$tool" >/dev/null || { echo "Missing required tool: $tool" >&2; exit 1; }
done
case "$0" in
    */install.sh|install.sh)
        root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
        if [ -e "$root/.git" ] && tag=$(git -C "$root" describe --tags --exact-match --match 'v[0-9]*' HEAD 2>/dev/null); then
            set -- --version "$tag" "$@"
        fi
        cd "$root"
        GOWORK=off GOFLAGS= GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomec self install \
            --source "$root" "$@"
        ;;
    *)
        GOWORK=off GOFLAGS= GOTOOLCHAIN=local go run github.com/puffball1567/pomeranian/tools/pomec@latest \
            self install "$@"
        ;;
esac
bin=${POMEC_BIN:-"$HOME/.local/bin"}
case ":${PATH-}:" in
    *":$bin:"*) ;;
    *) printf 'Add %s to PATH to run pomec from any directory.\n' "$bin" ;;
esac
