# Install and switch pomec

The installer builds the compiler from source on Linux x86-64.
Install Go 1.23 or newer, Clang with C++20 and libstdc++, and libclang.
The verified host uses Go 1.26.10 and LLVM 14. Git is required to fetch
additional compiler releases. See [system requirements](getting-started.md#requirements).

## Install using Go

Use a release published with the `github.com/puffball1567/pomeranian`
module path. For v0.3.1, install from a source checkout below.

```sh
go run github.com/puffball1567/pomeranian/tools/pomec@latest self install
export PATH="$HOME/.local/bin:$PATH"
pomec doctor
```

To install the Go launcher as a separate step, use `go install`.

```sh
go install github.com/puffball1567/pomeranian/tools/pomec@latest
go_bin=$(go env GOBIN)
if [ -z "$go_bin" ]; then
  go_path=$(go env GOPATH)
  go_bin="${go_path%%:*}/bin"
fi
"$go_bin/pomec" self install
export PATH="$HOME/.local/bin:$PATH"
pomec doctor
```

Keep Go's binary directory distinct from the managed install directory,
which defaults to `~/.local/bin`. If they coincide, use the `go run` command
above for a first installation. The downloaded Go launcher is a separate
file from the managed installation.

Replace `@latest` with a published tag to pin the Go launcher. With a
numeric release tag, `self install` uses that same release by default and
verifies its published manifest before building. Use `self install --version X.Y.Z`
to select a different compiler during setup.

## Updating across Koichiro versions

For source releases with managed checker selection, the verified target
bootstrap uses the Koichiro version and checksums pinned by that release.
The selector keeps each verified checker version in its own directory.
An older launcher may report a mismatch when its pinned checker differs
from the version required by the selected release.

To upgrade from such a launcher, set `tag` to the desired published version
and use that release's launcher once. Unset any Koichiro override to use the
checksum-verified release binary.

```sh
tag=vX.Y.Z
env -u KIR_KOICHIRO go run "github.com/puffball1567/pomeranian/tools/pomec@$tag" self update --version "$tag"
pomec doctor
```

Use `self install` in place of `self update` for a first installation.

## Install from a checkout

From a trusted Git checkout at a release tag, run the following commands.

```sh
sh scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
pomec version
pomec doctor
pomec run examples/quickstart/main.pome
```

The example prints `42`. If `~/.local/bin` is already on PATH, skip the
export. Otherwise add it to your shell profile to keep it across sessions.
The script leaves shell profiles and system directories unchanged. To
choose a different installation directory, use an absolute path, for
example `POMEC_BIN="$HOME/tools/bin" sh scripts/install.sh`.

The script reads the checkout's exact release tag. For a source archive or an
untagged checkout, pass `--version` with the intended release number explicitly.
When read from standard input, the script installs through Go using `@latest`.

The installer in this checkout downloads the pinned Koichiro 0.6.4 Linux archive
and checks the SHA-256 of the archive, `koichiro` and `koichiro-c`. The official
checker needs glibc 2.35 or newer and a compatible libclang installation.
To reuse an existing Koichiro 0.6.4 build during installation, set `KIR_KOICHIRO` to the absolute
`koichiro` path before installation and keep `koichiro-c` beside it. Each
installed release records its checker path and both executable hashes.

### Change the tools for an installed compiler

Each new bundle includes an editable `pomeranian-tools.local.json` initialized
from the [local settings template](../internal/bootstrap/pomeranian-tools.local.example.json).
For a managed install, find it under
`~/.local/bin/pomec-releases/current/` or the equivalent directory under
your configured `POMEC_BIN`. Edit the file to select a compatible checker
already installed on your machine.

```json
{
  "version": 1,
  "tools": {
    "koichiro": "/opt/koichiro/bin/koichiro"
  }
}
```

Keep `koichiro-c` beside the selected checker. You can also set `tools.cxx`
to select a C++ compiler. Omit either field to inherit its installation
default. Explicit CLI and project tool selections still take precedence.
`pomec doctor` shows the selected tools. Native builds still require a valid
Koichiro report and stop on Red findings. Each installed compiler version has
its own local settings file.
Selecting an already installed release reuses that
bundle. Changing the installer pin affects new builds only.
To build an earlier release that requires a different checker, run its
versioned Go launcher.

The first build checks the frontend with Koichiro before compiling C++.
It uses up to four parallel compiler jobs by default. Use
`sh scripts/install.sh --jobs 2` on memory-constrained hosts.

Installation shows named phases and updates the active terminal
line as C++ translation units finish. Koichiro runs as a single analysis and
reports phase transitions when its static controls and report checks complete.
Redirected output keeps plain phase and compilation milestone lines.

## Manage the compiler

Run `pomec versions --remote`, then pass a version from the list to
`pomec use X.Y.Z`. Versions with a leading `v` work too. Exact selection
accepts published versions marked as prereleases by GitHub. The manager
builds the requested version if needed and retains previously installed versions.

| Command | Effect |
| --- | --- |
| `pomec version` | Print the active compiler version. |
| `pomec versions` | List retained versions, newest first. An asterisk marks the active version. |
| `pomec versions --remote` | List eligible GitHub releases, including labeled prereleases. |
| `pomec self update --check` | Check for a newer stable compiler without changing the selection. |
| `pomec self update` | Install and select a newer stable version, keeping previous versions. |
| `pomec self update --version X.Y.Z` | Install and select an exact newer release, including published prereleases. |
| `pomec self install --version X.Y.Z` | Install and select an exact release during setup. |
| `pomec use X.Y.Z` | Switch to a retained release or build it if missing. |
| `pomec use --offline X.Y.Z` | Require a locally retained version. No network or build. |

Use `pomec install` and `pomec update` for [project packages](source-packages.md).
Compiler selection applies to all shells and projects using the same
launcher. It does not change project files. Restart long-running compiler
clients after a switch.

The remote list accepts published numeric tags from v0.3.0 onward with a
`build-manifest.json` and SHA-256 digest. Use `pomec use` to choose a specific
version, including older releases. Automatic updates look for newer stable releases.

## Existing bundles and offline switching

To register a trusted, locally bootstrapped bundle without rebuilding,
use a v0.3.1 or newer manager and point it at the whole directory.

```sh
pomec self install --from /absolute/path/to/build/pomeranian-v0.3.0
pomec versions
pomec use --offline 0.3.1
```

If the launcher is not installed yet, run
`go run -buildvcs=false ./tools/pomec self install --from /path/to/bundle`
from this checkout. The directory must contain the build manifest, tool
settings, three executables and license files. Keep the external checker
and C++ compiler at the paths recorded in the bundle.

## Uninstall the compiler

Preview the exact files, then confirm removal at the prompt.

```sh
pomec self uninstall --dry-run
pomec self uninstall
```

The default answer is no. Use `--yes` for unattended removal. A full
uninstall removes the launcher, the selected version link, managed releases
and the automatically installed Koichiro. It preserves projects, source
bundles, external tools, added files and files whose contents have changed
since installation. Review any paths marked `Keep`. Shell profile edits
remain under your control.

To reclaim space while keeping the compiler, run
`pomec self uninstall --version v0.3.0`. Switch to another release first
if the target is active. Both `--dry-run` and `--yes` work with `--version`.
Use `pomec uninstall NAME` to remove a dependency from a project.

## Verification and storage

Remote builds use the official repository and check the downloaded manifest
against its GitHub asset digest. The checked-out compiler sources must match
the manifest before building. The selected release's own bootstrap runs
the Koichiro gate. These checks depend on the authenticity of the upstream
release. A local `--from` bundle or `--source` tree is executable input
and must come from a trusted source.

Versions are stored under `pomec-releases` beside the launcher. The installer
checks artifact hashes, recorded tool paths and hashes, the reported compiler
version and `doctor` before activation. A single link selects the complete
bundle. Failed checks leave the previous selection active. Older compilers
retain a separate copy of the manager for switching back. A pre-existing
unmanaged `pomec` is preserved. Use a different `POMEC_BIN` to try the
manager alongside it.

Retained versions occupy disk space until removed. Project cleanup with
`pomec clean` does not delete installed compilers.

See [compiler installation verification](verification/compiler-installation.md) for tested versions and results.
