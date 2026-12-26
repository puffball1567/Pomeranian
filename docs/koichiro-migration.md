# Migrating to Koichiro

Use this guide when upgrading a Pomeranian project or installation that used
the previous checker.

## Rebuild the compiler bundle

Install Koichiro [v0.6.0](verification/koichiro-v0.6.0.md) with `koichiro-c`
alongside `koichiro`, then run these commands from the Pomeranian repository root.
Choose an unused directory for `-out`.

```sh
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-bootstrap \
  -koichiro /path/to/koichiro -out build/pomeranian-koichiro
build/pomeranian-koichiro/pomec doctor
```

If `koichiro` is on PATH, omit `-koichiro /path/to/koichiro`. Bootstrap records
the selected path in `pomeranian-tools.json` and the checker digest in the
build manifest. Use the newly built `pomec` for the updated project.

## Update project files, source and scripts

| Use | Previous spelling | Koichiro spelling |
| --- | --- | --- |
| Checker executable | `kenbi` or `kenbi.exe` | `koichiro` or `koichiro.exe` |
| Checker selection in `pomec` and bootstrap | `-kenbi` | `-koichiro` |
| Checker selection environment variable | `KIR_KENBI` | `KIR_KOICHIRO` |
| Optional libclang override in the checker | `KENBI_LIBCLANG` | `KOICHIRO_LIBCLANG` |
| Project and installed-tool JSON | `tools.kenbi` | `tools.koichiro` |
| Additional checks in CLI and project JSON | `-kenbi-checks`, `kenbiChecks` | `-koichiro-checks`, `koichiroChecks` |
| Pomeranian and C/C++ opt-in comments | `// @kenbi` | `// @koichiro` |
| C/C++ file-wide opt-in | `// @kenbi file` | `// @koichiro file` |
| Checker report identity | `"tool": "kenbi"` | `"tool": "koichiro"` |
| Standard C library contract package ID | `kenbi.c-library` | `koichiro.c-library` |

See [project settings](project-files.md#fields-and-precedence) and
[source annotations](source-koichiro-annotations.md) for the current syntax.

## Regenerate saved artifacts

Regenerate stored KIR from the updated source with `pomec emit -emit kir`.
The following command regenerates the quickstart program's KIR.

```sh
build/pomeranian-koichiro/pomec emit -emit kir -o build/main.kir.json \
  examples/quickstart/main.pome
```

KIR v2 carries the renamed checker requirements and rejects earlier versions
and unknown fields. Recreate release manifests and verification reports with
the new bundle.

The verification scripts accept `--koichiro`, and their report readers use the
new tool identity. The [v0.4.0 verification record](verification/koichiro-v0.4.0.md)
identifies the release and exercised checks.
