# Koichiro v0.6.4 verification

[Koichiro v0.6.4](https://github.com/puffball1567/koichiro/releases/tag/v0.6.4)
points to `101e13fa46ff22e7f4c16993cd6ff080abcd23e4`. Both official Linux
x86-64 executables report that commit in their Go 1.26.10 build metadata.
The archive matched both the GitHub release digest and the published
`SHA256SUMS`.

| Verified artifact | SHA-256 |
| --- | --- |
| Linux x86-64 archive | `a05b52ccb12452f99d648e629720ddc4126f189946fa9c66e09cb392b4ee9681` |
| `koichiro` | `de0536d6eb9e29be8ede31f7af6255a551f91b3d830d5251310e9cb69a3c536b` |
| `koichiro-c` | `ad0f06e4b14928502a2726c08ea102be8221bb5bce5b62956503ce269ffdb8e4` |

## Changes since v0.6.0

Koichiro v0.6.4 reads each contract in a combined annotation such as
`@owns @borrows(p)`. Earlier releases could skip a contract or attach
the wrong arguments. Versions v0.6.2 through v0.6.4 also add checks for
supported x86-64 inline assembly, including memory effects, and improve
how ownership analysis follows C struct members. Pomeranian uses the
ordinary checker report for native builds.

## Pomeranian verification

On Linux x86-64 with Go 1.26.10, Clang 14.0.0 and libclang 14.0.0:

- The managed bootstrap downloaded the pinned archive into an empty cache
  and verified both executable hashes before use.
- Static positive controls passed. Koichiro checked 251 frontend
  translation units with ownership, bounds and initialization enabled.
  It reported 119 modeled memory functions, 36 verified and zero Red.
- The quickstart, modules and native strings matched the handwritten C++
  reference at O0 and O2, including ASan/UBSan and full Valgrind.
- The compiler command matrix checked rejection of Red diagnostics before
  native compilation. The C and C++ binding packages passed with v0.6.4,
  including C struct and callback contract discovery.
- A clean managed installation selected v0.6.4. Changing
  `pomeranian-tools.local.json` selected a separate v0.6.0 installation.
  The quickstart printed `42` with both checker selections. Switching back
  to the installed default preserved the bundle's recorded tool settings
  and receipt.
