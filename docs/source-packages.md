# Source packages

Pomeranian source packages are Git repositories that expose an entry module
and publish Semantic Versioning tags. A project imports a dependency by its
installed name.

```sh
pomec install mathkit
pomec run -project pomec.json
```

```ts
import { twice as scaleByTwo } from "mathkit";

function result(): int64 {
  return scaleByTwo(21);
}
```

Named imports can use `as` to bind an exported function, constant or type
under a local name. `import type { Word as Result } from "mathkit"` imports
only the type. The alias has module scope and uses the defining declaration's
signature, value or type identity. Aliases also work with relative modules
and supported standard modules. Two imports cannot bind the same local name.

## Installing by name

Set `sourceRegistry` in `pomec.json` to a local catalog path or an HTTPS URL.
A relative catalog path resolves from the project file.

```json
{
  "version": 1,
  "entry": "main.pome",
  "sourceRegistry": "./pomec.registry.json"
}
```

The catalog maps import names to Git repositories and optional entry paths,
descriptions and search keywords.

```json
{
  "version": 1,
  "packages": {
    "mathkit": {
      "repository": "https://example.org/pomeranian/mathkit.git",
      "entry": "src/index.pome",
      "description": "Numeric array helpers",
      "keywords": ["math", "arrays"]
    }
  }
}
```

`pomec install mathkit` selects the latest stable release and saves a caret
range based on that version. To specify a version or range, use
`pomec install 'mathkit@^1.2.0'`. You can install several catalog names in one
command. A local catalog can also point to local Git repositories. Relative
repository paths in a local catalog resolve from the catalog file. HTTPS
catalogs refer to HTTPS Git repositories.

To install directly from Git, pass the repository and version.

```sh
pomec install mathkit ../mathkit '^1.2.0'
```

Use an HTTPS Git URL or an explicit local repository path. A relative path
starting with `./` or `../` resolves from the project file. The entry defaults
to `index.pome` if the catalog omits it or the repository was supplied directly.
Set `-entry src/api.pome` before the package name to override the entry.

## Finding packages

```sh
pomec search sqlite
pomec search -source vcpkg sqlite
pomec search -source pomeranian numeric helpers
```

With a query, `pomec search` checks the public vcpkg registry, Conan Center,
GitHub and GitLab.com. It also checks the configured Pomeranian catalog if a
project supplies one. Public searches can run outside a project. Results are
grouped by source and include the package or repository name, its location,
and a version or description when available. vcpkg results include the
`vcpkg:` prefix so the name can be passed to `pomec install`. A query can find
the same library in more than one source.

| `-source` | What is searched |
| --- | --- |
| `pomeranian` | Package names, keywords and descriptions in the project's configured catalog |
| `vcpkg` | Port names and baseline versions in the official curated registry |
| `conan` | Published recipe names on Conan Center, with one result per name |
| `github` | Public repositories in GitHub's repository search |
| `gitlab` | Public projects in GitLab.com's projects API |

The Pomeranian catalog requires every query word to match. Exact names rank
first, followed by name and keyword matches. With no query, the command lists
the available package catalogs alphabetically and skips repository searches.
The default limit is 20 results per source. `-limit 0` displays all fetched
matches. GitHub and GitLab.com return up to the first 100 results each. The
heading for each source shows how many matches are displayed and the match
count available from that source.

Search sends queries to the selected public search APIs. Use
`-source pomeranian` to restrict search to the project catalog. A failing source
is reported separately and successful sources still display their results.
An empty result is successful and displays a zero count. If every selected
source fails, the command exits with an error.

Search reads metadata without fetching repositories or writing dependency
state. See [vcpkg dependency management](library-packages.md#managing-vcpkg-dependencies)
for adding native ports and sharing the manifest with CMake.

## Checking available versions

Use `pomec outdated` to compare the project lock with published Git tags.
It reads the lock and lists remote tags once per distinct repository in the
selected graph. It does not fetch source snapshots or write project state.

```sh
pomec outdated
pomec outdated mathkit
pomec outdated --all --json
```

```text
PACKAGE  CURRENT  WANTED  LATEST  REQUIREMENT  ACTION
mathkit  1.0.0    1.1.0   2.0.0   "^1.0.0"     update
```

`WANTED` is the highest tag that satisfies the saved requirement, including
eligible prereleases. `LATEST` is the highest stable release. A missing
candidate appears as `-` in the table or an empty string in JSON.
`--all` includes current packages and transitive dependencies, using paths
such as `mathkit/core`. The default lists only direct packages with an
available change or a missing match. JSON output is an array, empty when
there are no results.

| Action | Meaning |
| --- | --- |
| `update` | A newer version fits the saved constraint. For a transitive dependency, update its direct ancestor. |
| `upgrade` | A newer stable version requires changing the direct constraint. |
| `parent` | A transitive requirement excludes the newer stable version. Check for a parent release with a wider range. |
| `no-match` | No published tag satisfies the saved requirement. Check whether the release was removed. |
| `current` | No newer eligible release was found. |

For vcpkg, use
`pomec outdated -source vcpkg` to preview registry baseline changes.
The Git table and JSON options do not apply to that command.

## Installing and updating

Run the commands from the project directory or pass `-project` explicitly.

| Command | Effect |
| --- | --- |
| `pomec install NAME[@VERSION] ...` | Look up new names in the configured catalog. With an existing name, use its locked repository. |
| `pomec install NAME REPOSITORY VERSION` | Resolve the dependency and its declared dependencies, then save their exact revisions. |
| `pomec install` | Restore every locked dependency, repairing a damaged source snapshot from the pinned revision. |
| `pomec update [NAME ...]` | Upgrade the selected direct dependencies and the packages they use within their declared constraints. With no names, update all direct dependencies. |
| `pomec upgrade [NAME ...]` | Select newer stable releases of direct dependencies, including major versions outside the saved range. Omit names to select all. |
| `--dry-run` on Git install, update or upgrade | Preview the proposed changes without modifying the project. |
| `pomec uninstall NAME ...` | Remove the named direct dependencies and all source snapshots that are no longer reachable from the remaining dependencies. |

For example, a package locked to `^1.2.0` can move to `1.9.0` with
`update`. If the latest stable release is `2.3.0`, `upgrade` can move to it
and save `^2.3.0`. This also applies to exact pins. A requirement that
already permits the selected version stays unchanged. Both commands honor
the transitive constraints in the selected releases. A failed resolution
or a conflict with project settings leaves the existing lock intact.

```sh
pomec install --dry-run mathkit
pomec update --dry-run mathkit
pomec upgrade --dry-run mathkit
```

A preview can contact package repositories. Review the proposed versions
before applying a change. The actual update resolves the available releases
again. If a build reports an unresolved compiler setting, see
[native dependency errors](native-compatibility.md).

The supported selectors use complete `major.minor.patch` versions. Git tags
can use a leading `v`. Tag precedence follows [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html).

| Selector | Effect |
| --- | --- |
| `1.2.3` or `=1.2.3` | Select that version. |
| `^1.2.3` or `~1.2.3` | Select a compatible version at or above the given version. |
| `>=1.2.0 <2.0.0` | Require every comparison in the group to match. Comparisons can use `>`, `>=`, `<`, `<=` or `=`. |
| `^1.2.0 \|\| ^2.1.0` | Allow a version matching either range. |
| `*` | Allow any stable version. |

A comparison group accepts prereleases for a version only when a selector in
that group includes a prerelease with the same major, minor and patch numbers.
For example, `>=2.0.0-rc.1 <2.0.0` allows later 2.0.0 release candidates.
Use `pomec install 'mathkit@2.0.0-rc.2'` for an exact prerelease.

Build metadata does not affect version precedence. An exact selector such as
`1.2.3+linux.1` selects that specific build label. When eligible tags share
precedence, the resolver prefers a tag without a build label. Reinstalling
the same request restores its existing pin, and updates preserve the commit
at the same precedence even when a Git tag moves.

Commit `pomec.lock.json`. It records the consumer's version requirements,
selected versions, commit IDs, entry paths and source checksums. Keep
`.pomec/` out of version control. A fresh checkout restores source files
with `pomec install`. Once a package is installed, restoring or updating it
uses the Git repository and source entry recorded in the lock, even if the
catalog changes. To change a package's Git repository, supply the new
repository explicitly with `pomec install NAME REPOSITORY VERSION`.
Installation copies Pomeranian source, package manifests, build metadata
and license files. It executes no lifecycle hooks from the package.
Remove secrets and private paths from build files and compilation databases
before publishing a package.

## Declaring a library's dependencies

Put a `pomec.package.json` file at the root of the library repository and
commit it with the source before creating a release tag.

```json
{
  "version": 1,
  "dependencies": {
    "core": {
      "repository": "https://example.org/pomeranian/core.git",
      "version": "^1.2.0",
      "entry": "src/index.pome"
    }
  }
}
```

The library can then use `import { scale } from "core";`. Omit `entry` for
`index.pome`. Packages fetched over HTTPS declare their dependencies with
HTTPS Git URLs. A local package can also refer to another local Git repository.
Relative paths are based on the declaring repository.

An application's imports see its direct dependencies. Each library's imports
see the dependencies in its own manifest. Two libraries can use different
versions of the same Git repository. The project lock captures both
resolutions. Cyclic dependency graphs are rejected.

## Building

`pomec build -project pomec.json` and the other project source commands
resolve package names against the lock and verify installed source checksums.
Each installed package resolves relative imports within its own source
snapshot. Standard library imports are available inside packages. The normal
source validation and Koichiro checks apply when the combined program is built.
Package imports use the same exported declaration support and graph limits as
relative source imports.

This package profile supports versioned Git releases on Linux and explicitly
configured catalogs. CMake/vcpkg dependency declarations belong to
[native library packages](library-packages.md).
