# Native build requirements

Version 1 of [pomec.json](project-files.md) supports hosted Linux x86-64
(`linux-x86_64`) with Clang, C++20 and `libstdc++`. Use `clang++` for
the C++ driver. See [compiler setup](getting-started.md) for prerequisites
and [native builds](native-build.md) for command examples.

## Linking an existing library

Check that the library matches the target architecture. If the interface
passes C++ objects such as `std::string`, both sides need compatible C++
standard libraries and ABI settings. This applies to static and shared
libraries.

For a [C interface](cpp-source-cabi.md), compile the C caller as C. When
linking it with generated C++ objects or a static Pomeranian archive, use
the C++ driver for the final link. Release opaque handles through the API
that created them.

Koichiro checks the generated C++ translation unit. Linking a prebuilt
library does not verify its implementation.
