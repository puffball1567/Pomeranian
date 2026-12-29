# Building a Pomeranian library package

`pomec package` builds a static library by default. The optional
`--c-shared` mode builds a shared library for C consumers. The implementation
and headers come from one resolved module. CMake configures the Clang C++20 build with Ninja. Koichiro checks the
generated translation unit using the CMake compilation database before Ninja
builds it. The command publishes the installation prefix only after the checks,
build and installation succeed.

The supported platform is Linux x86-64 with Clang and `libstdc++`.

Install CMake and Ninja. Use the Koichiro and Clang selections from
[compiler setup](getting-started.md), or override them with `-koichiro` and
`-cxx`.

```sh
pomec package -library command_api -o dist/command_api examples/compiler-commands/library.kirsrc
```

The installation contains `include/command_api.hpp`, `lib/libcommand_api.a`
and the CMake files exporting `command_api::command_api`. The example selects
`add` with `export c`, so it also installs `include/command_api.h`.
When using the archive from C, compile the caller as C and use the C++ driver
for the final link. A separate CMake
project can use the installation prefix from any directory.

```cmake
find_package(command_api CONFIG REQUIRED)
target_link_libraries(my_app PRIVATE command_api::command_api)
```

Set the consumer's `CMAKE_PREFIX_PATH` to the installed prefix. The imported
target supplies the header directory, archive, C++20 requirement and explicit
project compile definitions. The package can be moved as a unit.

## A shared library for a C11 project

Select functions with [`export c`](cpp-source-cabi.md). The
[example](../examples/c-abi-package/api.pome) includes a C++-only function
and three C exports. Use a fresh output directory for each package.

```sh
pomec package --c-shared -library sample -o dist/sample examples/c-abi-package/api.pome
cmake -S examples/c-abi-package -B build/c-client -G Ninja -DCMAKE_PREFIX_PATH="$PWD/dist/sample"
cmake --build build/c-client
./build/c-client/client
```

The [C11 client](../examples/c-abi-package/client.c) prints `C ABI OK`.
The package provides `include/sample.h`, `lib/libsample.so` and the CMake
target `sample::sample`. No C++ header or C++ compiler is required in this
consumer project. The host must provide the runtime libraries used by the
shared object, including any dynamic dependencies.

To keep the setting in a project, use the following `pomec.json` beside
`api.pome` and run `pomec package -project pomec.json`. Use
`--c-shared=false` to override the setting for one build.

```json
{
  "version": 1,
  "entry": "api.pome",
  "package": {"name": "sample", "output": "dist/sample", "cShared": true}
}
```

At least one C export is required. The linker limits public symbols to
the selected names. Before publishing, pomec compares the installed header
with the generated declarations and checks the defined dynamic symbols in
the ELF file. C++ helpers and ordinary exports stay private. These checks
apply to this build. Keep exported names, signatures and semantics compatible
when replacing a library used by existing clients.

## Third-party dependencies

Keep a `vcpkg.json` manifest with the library project when it uses vcpkg.
Choose a baseline and any version overrides needed by the project. List the
corresponding CMake imported targets in the Pomeranian project file.

```json
{
  "version": 1,
  "entry": "api.pome",
  "package": {
    "name": "command_api",
    "output": "dist/command_api",
    "vcpkgManifest": "vcpkg.json",
    "dependencies": ["fmt=fmt::fmt"]
  }
}
```

```sh
pomec package -project pomec.json
```

Set `VCPKG_ROOT` during toolchain setup, or pass `-vcpkg-root`. CMake uses the
vcpkg toolchain and the `x64-linux` triplet when the manifest is selected.
Package paths in `pomec.json` are relative to the file. Use
`-cmake-dependency PACKAGE=PACKAGE::TARGET` to add a declared target from the
command line. Plain `libraryDirs` and `libraries` apply to executable builds.

For static libraries with third-party dependencies, give the consumer a matching
vcpkg manifest and toolchain configuration. The installed package resolves
its declared dependency targets through CMake. Use the same architecture,
C++ standard library, dependency versions and ABI-affecting options on both
sides of the link.

## Managing vcpkg dependencies

The package-management commands can run in a C or C++ project with no
Pomeranian source files. Install a local vcpkg CLI and select it with
`VCPKG_ROOT`, `-vcpkg-root` or `PATH`.

After a successful install, update, upgrade or uninstall, the CLI refreshes
the selected triplet in `pomec.lock.json` beside the vcpkg manifest.
vcpkg resolves the registry and packages.

```sh
pomec search -source vcpkg sqlite
pomec install vcpkg:sqlite3
pomec install -source vcpkg
pomec outdated -source vcpkg
pomec update -source vcpkg -dry-run
pomec update -source vcpkg
pomec upgrade -source vcpkg --dry-run
pomec uninstall vcpkg:sqlite3
```

A named install adds ports to the standard `vcpkg.json`, initializing the
builtin registry baseline for a new manifest. An install without a name
restores the current manifest without changing its baseline. Update refreshes
the configured registry baselines for the project. In manifest mode
`upgrade -source vcpkg` performs the same operation as `update -source vcpkg`.
Both respect explicit version requirements and overrides. The command
`pomec outdated -source vcpkg` runs the same preview as
`pomec update -source vcpkg --dry-run`. Preview only
checks for baseline changes. Individual port updates
can be expressed as version constraints in the manifest. Uninstall removes a
direct declaration and lets vcpkg reconcile the remaining dependency graph.

The commands use `vcpkg.json` in the current directory, the manifest selected
by `pomec.json`, or the path passed to `-vcpkg-manifest`. Use `-triplet` to
match the triplet in your build. Commit `vcpkg.json` and any accompanying
`vcpkg-configuration.json`. CMake can use those files with the regular vcpkg
toolchain. Set `VCPKG_INSTALLED_DIR` in CMake to the project's
`vcpkg_installed` directory to reuse the installed tree with the same
triplet and toolchain. If vcpkg reports an error during a manifest edit,
`pomec` restores the previous manifest and registry configuration. A
subsequent install reconciles the installation tree against those files.

## Pomeranian package resolution

Use [source package commands](source-packages.md) to install Pomeranian source
from Git, manage locked versions and import a dependency by name. The native
package command installs a library for CMake consumers.
