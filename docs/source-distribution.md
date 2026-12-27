# Local source candidates

`pomeranian-dist` creates a local development source archive from a checked
compiler bundle and a completed native smoke report. It stages the source
and its verification evidence locally. The [project license](../LICENSE),
[generated-output permission](generated-output-permission.md) and
[third-party notices](../THIRD_PARTY_NOTICES.md) describe the applicable terms.

## Create a candidate

From the project root, with Go, Python 3, Clang/C++20, Valgrind and a selected
Koichiro release build available:

```sh
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-bootstrap \
  -koichiro "<path-to-koichiro>" -out build/pomeranian
python3 scripts/verify-bootstrap.py --bundle build/pomeranian \
  --koichiro "<path-to-koichiro>" --report build/release-smoke.json
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-dist \
  -bundle build/pomeranian -smoke-report build/release-smoke.json \
  -out dist/pomeranian-0.3.0-dev-candidate
```

The bundle and candidate output directories must be new. A previous bundle can
be retained by choosing a different build output and using it in both subsequent
commands. The initial smoke profile requires Linux x86_64, Clang and libstdc++.
The checker and native compiler must match the bundle's recorded hashes.
New bundle manifests identify the compiler artifact as `pomec`. Historical
manifests retain their recorded `pomeranian` identity; validation accepts either
complete artifact set and rejects mixed sets. The source archive and product
name remain Pomeranian.

The candidate directory contains:

- `pomeranian-<version>-source.tar.gz`: source under one versioned prefix.
- `candidate.json`: sorted source-file hashes, sizes, normalized modes and
  build/report identities.
- `SHA256SUMS`: the source archive's SHA-256 checksum.

The archive also contains the same `candidate.json` and copies of
`release-evidence/build-manifest.json` and `release-evidence/smoke-report.json`.
Native executables, Koichiro and toolchains are not bundled. Use the extracted
source's [getting-started guide](getting-started.md) to build it.
Bootstrap writes the local tool paths to `pomeranian-tools.json` in the installed
bundle. The archive contains tool hashes in the manifest.

## Required evidence

The candidate gate verifies all recorded compiler artifacts and the complete
current implementation inventory against the build manifest. Modifying or
adding an implementation source requires a new checked build. The bootstrap
records the host, frontend flags and tool hashes; its child Go builds select the
local toolchain and recorded host independently of ambient workspace and Go
build flags.

A schema-3 smoke report must match that manifest, version and artifact/tool
hashes. Example sources, the handwritten C++ reference and the verification script
must still match the report.
The report must contain all three examples, all six execution modes per example,
all three Koichiro axes, matching C++ reference output, modeled native ownership
checks, clean full-Valgrind
summaries and both diagnostic checks. Old reports cannot be upgraded by copying
fields; rerun the smoke script. The matrix covers O0/O2 with UBSan, ASan+UBSan
and full Valgrind. It does not run LSan or establish whole-language safety.

The smoke runner records how many modeled memory functions Koichiro verified.
It can complete with zero findings while some calls still rely on unverified
implementations. The local archive gate additionally requires `verified == modeled`
for each example, the native header and the C++ reference. The native header and
`native-strings` must each have at least one modeled function. For a worked
comparison, see [native verification](verification/native-smoke-comparison.md).

Source inventories, evidence and artifacts are checked again before the staged
candidate becomes visible. Rejected or canceled attempts remove their staging
directory. Existing output directories are never intentionally replaced.
Hashes establish input consistency; these local records are not signed
attestations and do not authenticate their author.

## Archive profile and reproducibility

The snapshot includes `frontend`, `internal`, `kir`, `tools`, `testsupport`,
`integration`, `examples`, `docs`, `scripts` and `.github`, plus selected root
documentation, Go module and notice/license files when present. Retained
Go-to-Nim development assets under those roots remain in the source snapshot.
The source snapshot includes the full project license and the third-party
notice index, along with the verbatim Go license under `docs/licenses`.
Private configuration directories, Git metadata, `build`, `dist` and `tmp` are
outside the selected inventory. Symlinks, special files, hidden nested entries
and unrecognized source extensions are rejected rather than silently archived.
The profile limits the snapshot to 20,000 files and 256 MiB of source content.

Paths are relative and sorted. Archive owner IDs are zero, timestamps are fixed,
and modes normalize to 0644 or 0755 according to the source executable bits.
Identical source bytes, executable bits and evidence produce identical archive
bytes with the same compressor toolchain. This does not claim reproducible
native binaries across toolchains or hosts.

Every candidate remains marked `development-candidate` with
`redistributionApproved: false`. `licenseFileIncluded` records file presence
only; a license file alone does not change that status. Review both the source
inventory and release requirements before distributing any candidate.
