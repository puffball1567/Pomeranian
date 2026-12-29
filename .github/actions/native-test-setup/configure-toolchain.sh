#!/usr/bin/env bash
set -euo pipefail

checker=$1
clang=/usr/bin/clang++-14
root="$RUNNER_TEMP/pome-native-toolchain"
target=$(g++-11 -dumpmachine)
crt=$(g++-11 -print-file-name=crtbegin.o)
test -f "$crt"
mkdir -p "$root/bin" "$root/lib/gcc/$target"

# Point both Clang and libclang at one complete GCC installation. GCC's
# include_next wrappers require a consistent search order across headers.
ln -s "$(dirname "$crt")" "$root/lib/gcc/$target/11"
ln -s /usr/include "$root/include"

# The frontend snapshot hashes its compiler entry point. Include the underlying
# Clang identity in the launcher so a compiler update invalidates that hash.
clang_sha=$(sha256sum "$clang" | cut -d ' ' -f 1)
{
  printf '#!/usr/bin/env bash\n# Clang SHA-256: %s\n' "$clang_sha"
  cat <<'LAUNCHER'
exec /usr/bin/clang++-14 "--gcc-toolchain=${0%/bin/clang++}" "$@"
LAUNCHER
} > "$root/bin/clang++"

cat > "$root/bin/koichiro" <<'LAUNCHER'
#!/usr/bin/env bash
args=()
while (( $# )); do
  args+=("$1")
  if [[ $1 == -- ]]; then
    shift
    args+=("--gcc-toolchain=${0%/bin/koichiro}" "$@")
    break
  fi
  shift
done
exec "$POME_CI_KOICHIRO_BINARY" "${args[@]}"
LAUNCHER
chmod +x "$root/bin/clang++" "$root/bin/koichiro"

"$root/bin/clang++" -std=c++20 -E -dM -x c++ -include bits/c++config.h /dev/null |
  grep -Fx '#define _GLIBCXX_RELEASE 11'
printf '%s\n' "$root/bin" >> "$GITHUB_PATH"
printf 'POME_CI_KOICHIRO_BINARY=%s\nKIR_KOICHIRO=%s/bin/koichiro\n' "$checker" "$root" >> "$GITHUB_ENV"
