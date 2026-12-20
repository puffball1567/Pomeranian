# Numeric array initialization and Koichiro arena contracts

The direct vector initializer for scalar literals used to take precedence
over the selected allocation contract. A declaration carrying `@arena` or
`@arena_alloc` now follows its requested construction path even for empty
arrays and arrays of constants. Ordinary numeric literals retain direct
vector initialization.

## Verification on 2026-12-19

The [machine-readable results](koichiro-arena-literals.json) include input
digests, tool identities, construction paths and memory reports. The Linux
x86-64 run used Clang 14 and official Koichiro 0.4.4 from release commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The development checkout at `6ad5259` included subsequent coverage and
loop changes and local C analysis and IR changes.

- Koichiro verified all 19 modeled memory functions in the generated unit,
  including four builders across three numeric array families.
- Removing release and moving release before slot access in static controls
  produced leak and expired-borrow findings for each builder. Only the
  valid programs were executed.
- The handwritten C++ and generated programs both printed `42`.
  ASan and UBSan passed at `-O0` and `-O2`, and LSan passed at `-O2`.
  Valgrind found zero errors and zero bytes at exit for the generated
  clients, the ordinary array comparison and the native frontend.

## Reproduction

```sh
go test -buildvcs=false -count=1 ./kir -run 'Test(KoichiroArena|CPPDynamicScalarLiterals)'
python3 -B scripts/verify-koichiro-arena.py --driver "$pomec" --koichiro "$checker" \
  --koichiro-revision c7d83e383290f446916c45ff8b383e33d7d84fb3 --report arena.json
```
