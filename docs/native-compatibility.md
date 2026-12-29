# Troubleshooting native dependency errors

Hosted builds use Clang on Linux x86-64. Most projects can use the
[default settings](project-files.md).

## A dependency reports an unresolved setting

Check the dependency's build instructions or ask its maintainer for the
missing value. If the error names `demo` and its maintainer confirms Clang,
merge the following settings into `pomec.json`.

```json
{
  "native": {
    "compatibility": {
      "demo": { "compiler": "clang" }
    }
  }
}
```

Use the exact dependency key from the error. Run `pomec install` again
for Git dependencies or `pomec install -source vcpkg` for a vcpkg manifest.
Then retry the build.

## A dependency requires another compiler

Choose a release that supports Clang. Project settings can fill in missing
information but cannot override a known conflict. Changing a setting does
not rebuild an external binary or establish ABI compatibility.
