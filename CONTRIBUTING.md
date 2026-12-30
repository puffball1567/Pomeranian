# Contributing

Pomeranian is an experimental C++-targeting source language. Please keep source
syntax/type checking, KIR validation and native emission separate. Split work
by language feature and keep public comments understandable without development
session context.

Contributions to Pomeranian are licensed under [Apache-2.0](LICENSE) with
the [additional permission for generated output](docs/generated-output-permission.md).
Identify separately licensed material and preserve its notices.

## Branch and release workflow

- Start feature, fix, documentation and CI branches from `devel`. Open their
  pull requests against `devel`. The branch requires the `go-checks` job and
  one approval. Merge commits and squash merges are allowed.
- Prepare a regular release on `release/vX.Y.Z` and merge that branch into
  `devel` through a pull request. Open a promotion pull request from
  `devel` to `main`. Use a merge commit and tag the resulting `main` commit
  when publishing the release.
- Use a same-repository `hotfix/*` branch based on `main` for an urgent fix.
  After the fix lands, synchronize it through a pull request from `main` to
  `devel`.
- The `main` Ruleset requires the `go-checks` and
  `Require approved main source` jobs. Only `devel` and `hotfix/*` from this
  repository are allowed as pull request sources for `main`. Changes to
  `main` go through a pull request, with deletion and force pushes blocked.

## Structure

- `frontend/cpp`: lexer, parser, source modules, type checking and KIR lowering.
- `kir`: IR validation, ownership analysis and backend emission.
- `internal/sourcecompiler`, `internal/sourcecli`: source-generation orchestration.
- `internal/cppbindings`, `internal/bindingcli`: explicit native declaration discovery.
- `internal/koichirogate`, `internal/bootstrap`: shared pre-compilation checks and
  source-distribution bootstrap.
- `internal/bundle`: build identities and implementation-input inventories.
- `internal/distribution`: verified local source snapshots and archive encoding.
- `internal/buildcli`, `internal/nativebuild`: hosted build options, checked
  generation/compilation and atomic executable publication.
- `internal/runcli`, `internal/nativerun`: temporary checked builds, program
  streams/status and execution cleanup.
- `internal/projectconfig`: project discovery, versioned settings and validation;
  `internal/buildcli/project.go` resolves project settings into native options.
- `internal/projectcache`: local checked objects, input fingerprints and cleanup.
- `internal/toolchain`: checked compiler installation, release lookup and version selection.
- `internal/sourcepackages`, `internal/sourcepackagecli`: Git source packages,
  version selection, lock files, installed snapshots and dependency commands.
- `internal/checkcli`, `internal/nativebuild/check.go`: shared checked generation
  followed by native syntax analysis without linking or execution.
- `internal/emitcli`, `internal/sourceartifact`: source profiles, protected inputs
  and atomic C++/KIR/header output.
- `internal/cppfrontendtest`: source-to-native differential and memory tests.
- `tools/pomec`, `tools/pomeranian-bindings`: public CLIs.

## Verification

Run the focused Go checks used by the fast CI job:

```sh
go test -buildvcs=false -count=1 -timeout=20m ./internal/bootstrap ./internal/bundle \
  ./internal/distribution ./internal/koichirogate \
  ./internal/buildcli ./internal/nativebuild \
  ./internal/runcli ./internal/nativerun \
  ./internal/projectconfig ./internal/projectcache ./internal/toolchain \
  ./internal/sourcepackages ./internal/sourcepackagecli \
  ./internal/checkcli ./internal/emitcli ./internal/sourceartifact \
  ./internal/sourcecompiler ./internal/sourcecli ./internal/bindingcli \
  ./internal/cppbindings ./tools/pomec ./tools/pomeranian ./tools/pomeranian-bindings \
  ./tools/pomeranian-bootstrap ./tools/pomeranian-dist ./tools/coverage-report
```

Native work uses the [Koichiro v0.6.4 release build](docs/getting-started.md#select-a-fixed-koichiro-release).
The KIR and frontend tests use `build/koichiro-v0.6.4/koichiro` by default.
Keep `koichiro-c` in the same directory.
They check its version before use. Keep `KIR_KOICHIRO` unset for the default
installation. Use an explicit path for comparisons with other releases.
The frontend package runs the shared mandatory gate before compilation. Keep
ownership, bounds and initialization enabled; never turn findings into skips or
add unsafe vouches to force acceptance. Invalid static controls are analyzed,
not executed.

```sh
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeStringArrays.*|Koichiro.*)$' -count=1 -v -timeout=30m
```

On hosts with limited memory, set `GOMAXPROCS=2` and pass `-p=1` to
`go test`. This bounds the number of concurrent native compilation workers
and runs test packages one at a time. Use `-v` to see the checker and
compiler stages as they run.

Batch related changes and run their focused groups, followed by relevant
regressions. Use independent handwritten C++ for new native behavior comparisons. Compare
observable values, effects and status under defined operations. Model any
Pomeranian-specific behavior explicitly in the reference.
Use ASan/UBSan and full Valgrind on native ownership changes; unsupported LSan
runtimes must be reported as skips without leak-free credit. Preserve historical
verification records and add scoped new evidence with reproducible commands.

**Linux native regression** runs for pull requests targeting `devel` or
`main`. For a branch without a pull request, include `[native-ci]` in the
tip commit message or dispatch the workflow in GitHub Actions.
The workflow builds the ordinary, ASan/UBSan and LSan frontend binaries
once per profile and shares them across 16 frontend test jobs. The jobs
validate the flags, compiler and source fingerprints against their own
checkout. Koichiro runs before native compilation. Frontend and KIR suites
are divided by top-level test name, and each test's subtests stay in its job.
The frontend sharder balances past test durations across jobs. Tests without
a timing estimate use the default weight, including newly added tests.
Retained tests that need Nim report a skip when Nim is unavailable.

For scalar C ABI changes, extend the three [native parity fixtures](examples/native-parity)
together. The [verification guide](docs/verification/native-parity.md) covers
result comparisons, machine-code checks and the optional memory profiles.

### API cost review

For a new high-level API or a change to a hot implementation, follow the
[zero-cost abstraction and measurement policy](docs/api-performance.md).
Include a matching handwritten C++ baseline, the actual release measurements
and any remaining overhead in the review. When optimizing, record both
revisions with the same workload and toolchain. Investigate additional
allocations or a repeatable slowdown and rerun the checks after a fix.
Keep wall-clock thresholds out of shared CI unless the runner is controlled.
The [worked example](docs/verification/api-cost.md) includes an executable
check for Box allocation elimination.

### Koichiro updates

At the start of compiler or checker integration work, compare the selected
Koichiro checkout's commit and version with the
[latest verified baseline](docs/getting-started.md#requirements). Check for
local source edits so the version string, commit and actual checker binary
can be distinguished. Koichiro revisions can change without a version bump.

When the intended revision changes, review the changes to JSON reports,
annotations, native borrow contracts and supported targets. Build Koichiro in
release mode from the intended source revision and pass its `koichiro` path
explicitly to Pomeranian. Record both executable hashes when the checker uses
a separate C/C++ frontend. Recheck the frontend and the public command matrix, including
rejection of Red, missing reports and unsafe vouches. Run relevant native-import
tests when contracts change. Review new features against
[Pomeranian's integration boundaries](docs/koichiro-configured-safety.md).

After verification passes, record the commit, reported version, checker SHA256,
tested profiles and findings in a new record. Update the baseline link and
revision in the getting-started guide. Treat working-tree experiments separately
from a validated revision so they can be reproduced.
The managed installer and Linux CI read the same
[release defaults](internal/buildinfo/koichiro-defaults.json).

### Release smoke tests

For the public source-distribution smoke matrix (Python 3 and Valgrind required):

```sh
python3 scripts/verify-bootstrap.py --bundle build/pomeranian \
  --koichiro "<path-to-koichiro>" --report build/release-smoke.json
```

It checks a relocated bundle and driver symlink, versions without native tools
on PATH, KIR/C++ generation, simple/module/native-library examples, error paths,
ASan/UBSan and full Valgrind. The native compiler and checker must match the
bundle's recorded tool hashes. Scratch files are removed on success or failure;
the requested JSON report is written only after the complete matrix succeeds.
This local smoke matrix is separate from the fast Go CI definition.

For `pomec build`, the [native build guide](docs/native-build.md) documents the
handwritten C++, ASan/UBSan and Valgrind matrix. It also exercises failed builds
against an existing executable. The fast Go job emulates tool processes to
verify checker/compiler ordering and cleanup; it executes no invalid native
control program.

The schema-3 report binds the build manifest, implementation inputs, example
sources, C++ reference, verification script and tool identities. Use
[local source candidates](docs/source-distribution.md) to archive those checked
inputs. Earlier verification records remain historical evidence and
cannot satisfy this candidate gate.

The root `go test ./...` also includes retained Go/Nim development assets and
has additional tool requirements. A fast CI pass is not that complete matrix.
Remove task-owned temporary sources, binaries and caches after verification.
