# cascade

[![ci](https://github.com/hariprakazz/cascade/actions/workflows/ci.yml/badge.svg)](https://github.com/hariprakazz/cascade/actions/workflows/ci.yml)

Cascade finds the packages in a monorepo that are affected by a git change. It builds the dependency graph from real imports (Go), `Cargo.toml` (Rust) and `dub.json` (D), then walks it in reverse from the packages that changed.

Most CI pipelines rebuild everything on every push. Cascade outputs only the packages affected, directly or transitively.

## example

Run on gohugoio/hugo for a commit that touched `tpl/collections`:

    $ cascade --packages-dir . --base b44b698ec~1 --head b44b698ec

     cascade results
    ─────────────────
      ▸ commands
      ▸ create
      ▸ hugolib
      ▸ resources/images/imagetesting
      ▸ tpl/collections
      ▸ tpl/tplimplinit
    ─────────────────
      ✔ 6 affected  •  186 skipped  •  77µs

## install

    brew tap hariprakazz/cascade https://github.com/hariprakazz/cascade
    brew install hariprakazz/cascade/cascade

Without installing: `go run . --base=main`

## usage

    cascade --base=main
    cascade --base=main --head=HEAD --format=json
    cascade --base=main --packages-dir=apps
    cascade --base=main --packages-dir=.

flags:

- `--base`, base ref to diff against (default `HEAD~1`)
- `--head`, head ref (default `HEAD`)
- `--format`, `plain` (default), `json`, or `github-matrix`
- `--packages-dir`, directory containing packages, relative to repo root (default `packages`, use `.` for packages at the root)

`--format=github-matrix` prints a JSON array of affected package names that a matrix strategy can consume directly. See `.github/workflows/affected-build.yml.example` for a setup with one job that runs cascade and a second job that builds each affected package.

## how packages are found

A package is any directory under `--packages-dir` that holds a non-test `.go` file, a `Cargo.toml` or a `dub.json`. Its name is its path relative to that directory, with slashes, so `markup/goldmark` is a package of its own, separate from `markup`. A changed file belongs to the longest package directory that contains it. Files outside the packages directory (docs, CI config, `go.mod`) are ignored. Directories starting with `.` or `_`, and `testdata`, `vendor` and `node_modules`, are skipped.

Go imports are matched against the module path in the target repo's own `go.mod`. Build constraints are respected for the host OS, and `_test.go` files are excluded from the graph.

## git handling

- renamed files: both the old and the new path are mapped to their packages (`git diff --name-status`)
- merge commits: when `--base` is left at `HEAD~1` on a merge, cascade resolves the merge base instead of the first parent
- shallow clones: cascade runs `git fetch --unshallow` before diffing
- rebases and detached HEAD: a plain diff between two resolved commits does not depend on how they were produced

## benchmark

### gohugoio/hugo

Run at commit `b3d0a6df0` with `--packages-dir .`. Cascade finds 192 packages. For 8 recent non-merge commits, its affected set was compared against a reverse-dependency calculation built separately from `go list` with the same rules (non-test imports, host OS build tags). All 8 matched.

| commit | area | files | packages changed | affected |
|---|---|---|---|---|
| `61e3122e3` | common/urls | 2 | 1 | 117 |
| `b44b698ec` | tpl/collections | 2 | 1 | 6 |
| `c9ac14cd2` | markup/goldmark | 6 | 5 | 88 |
| `89d292190` | resources/page | 2 | 1 | 60 |
| `d3d8d0f2a` | hugolib | 2 | 1 | 4 |
| `5fa3adb47` | markup/goldmark | 3 | 2 | 79 |
| `4918c1cf7` | tpl/tplimpl | 4 | 2 | 45 |
| `6a4c7d542` | resources/page | 4 | 4 | 91 |

One change affected between 4 and 117 of the 192 packages. A run takes about 36 ms on a MacBook Air (502 ms on the first, cold run). That time covers cascade only, not `go list`, and is not a comparison against another tool.

The cross-check uses the same rules as cascade, so it validates the graph and the traversal. It does not show that the affected set is the right set of things to test.

To reproduce:

    git clone https://github.com/gohugoio/hugo /tmp/hugo
    git clone https://github.com/hariprakazz/cascade /tmp/cascade
    cd /tmp/cascade && go build -o /tmp/cascade-hugo .
    cd /tmp/hugo
    python3 /tmp/cascade/benchmark/hugo-crosscheck.py 61e3122e3 b44b698ec c9ac14cd2

The script checks out each commit it is given, then returns to `master`.

### synthetic fixture

`benchmark/generate.sh` builds a reproducible 11-package Go, Rust and D repo with real cross-package dependencies: `./benchmark/generate.sh /tmp/bench-repo`. A change to the core package affects 9 of 11 packages, and a leaf plus mid-tier change affects 3 of 11.

## limitations

- Go imports only, with build tags for the host OS. A directory whose files are all excluded still counts as a package: Hugo's `deploy` sits behind the `withdeploy` tag, so cascade counts 192 packages where `go list` counts 191.
- Test files are excluded, so a package used only by another package's tests is not marked affected.
- Go files directly in the packages directory (Hugo's root package), `go.mod`, `go.sum` and non-Go files report nothing, so a dependency bump affects no package.
- Vendor and cgo are not handled.
- Rust and D dependencies are matched by bare name, so they only link to top-level package names.
- The Hugo benchmark covers 8 commits.

## status

27 tests (unit and end to end) cover graph traversal, import parsing for all three languages, build constraints, test-file exclusion, nested packages and the git cases above. CI runs on Linux and macOS.

## roadmap

- `--visualize`, print the dependency tree
