# cascade

[![ci](https://github.com/hariprakazz/cascade/actions/workflows/ci.yml/badge.svg)](https://github.com/hariprakazz/cascade/actions/workflows/ci.yml)

![demo](docs/demo.gif)

Cascade tells you which packages in your monorepo actually need rebuilding after a change.

Most CI pipelines rebuild everything on every push. That's slow and wasteful.
Cascade builds a real dependency graph from your code and traces which packages
are truly affected, nothing more.

## how it works

change a file, cascade maps it to a package, walks the real dependency graph
(parsed from actual imports, not hand-maintained config), outputs only the
packages affected, directly or transitively

## supported languages

- Go, parses real imports via `go/parser`, respects build constraints (`//go:build`),
  excludes `_test.go` files from the production dependency graph
- Rust, parses `Cargo.toml` `[dependencies]`
- D, parses `dub.json` `dependencies`

## correctness

Cascade handles the git edge cases that break naive diff-based detection:

- renamed files (`git diff --name-status`, not `--name-only`, so both old and
  new paths get mapped to their packages)
- merge commits (`--base` defaults to `HEAD~1`, which is ambiguous on a merge
  commit since it has two parents; cascade resolves the actual merge-base
  instead)
- shallow clones (CI checkouts are often `--depth 1`; cascade detects this and
  runs `git fetch --unshallow` automatically before diffing)
- rebases and detached HEAD, verified safe, since a plain `git diff` between
  two resolved commits doesn't care how they got there

The dependency graph is not hardcoded to this repo. `modulePrefix` is derived
from the target repo's own `go.mod`, and `--packages-dir` lets you point
cascade at any repo's actual package layout.

## nested packages

A package is any directory under `--packages-dir` that holds a non-test `.go` file, a `Cargo.toml` or a `dub.json`. Its name is its path relative to that directory, with slashes, so `markup/goldmark` is a package of its own, separate from `markup`. A changed file belongs to the longest package directory that contains it. Files outside the packages directory (docs, CI config, `go.mod`) are ignored. Directories starting with `.` or `_`, and `testdata`, `vendor` and `node_modules`, are skipped.

Use `--packages-dir=.` for a repo whose packages live at the root. The default `packages` layout behaves exactly as before.

## install

```bash
brew tap hariprakazz/cascade https://github.com/hariprakazz/cascade
brew install hariprakazz/cascade/cascade
```

## usage

```bash
cascade --base=main
cascade --base=main --head=HEAD --format=json
cascade --base=main --packages-dir=apps
```

or, without installing:

```bash
go run main.go --base=main
```

flags:
- `--base`, base ref to diff against (default `HEAD~1`)
- `--head`, head ref (default `HEAD`)
- `--format`, `plain` (default), `json`, or `github-matrix`
- `--packages-dir`, directory containing packages, relative to repo root (default `packages`, use `.` for packages at the root, nested packages supported)

`--format=github-matrix` outputs a plain JSON array of affected package names,
consumable directly in a matrix strategy. See
`.github/workflows/affected-build.yml.example` for a working setup: one job
runs cascade to generate the matrix, a second job fans out a build per
affected package.

## benchmark

### synthetic fixture

`benchmark/generate.sh` builds a reproducible 11-package multi-language fixture
repo (Go, Rust, D) with real cross-package dependency chains and real commit
history. Anyone can regenerate it and verify these numbers independently:

```bash
./benchmark/generate.sh /tmp/bench-repo
```

| change | affected | skipped | time |
|---|---|---|---|
| core package (imported by nearly everything) | 9 / 11 | 2 | 7µs |
| leaf + mid-tier package | 3 / 11 | 8 | 6µs |

A core-package change legitimately affects most of the graph, and cascade
reports that honestly instead of pretending otherwise. The real savings show
up on leaf and mid-tier changes, which are far more common day to day.

### real repo: gohugoio/hugo

Run at commit `b3d0a6df0` with `--packages-dir=.`. Cascade finds 192 packages. For 8 recent non-merge commits I compared its affected set against a reverse-dependency calculation built separately from `go list`, using the same rules (non-test imports, host OS build tags). All 8 matched exactly.

| commit | area (from subject) | files | packages changed | affected |
|---|---|---|---|---|
| `61e3122e3` | common/urls | 2 | 1 | 117 |
| `b44b698ec` | tpl/collections | 2 | 1 | 6 |
| `c9ac14cd2` | markup/goldmark | 6 | 5 | 88 |
| `89d292190` | resources/page | 2 | 1 | 60 |
| `d3d8d0f2a` | hugolib | 2 | 1 | 4 |
| `5fa3adb47` | markup/goldmark | 3 | 2 | 79 |
| `4918c1cf7` | tpl/tplimpl | 4 | 2 | 45 |
| `6a4c7d542` | resources/page | 4 | 4 | 91 |

One change affected between 4 and 117 of the 192 packages. The cascade process took about 36 ms per run on a MacBook Air (502 ms on the first, cold run). That measures cascade only, not `go list`, and is not a comparison against another tool.

The cross-check shares cascade's rules, so it validates the graph and the traversal. It does not prove the affected set is the right set of things to test.

To reproduce:

    git clone https://github.com/gohugoio/hugo /tmp/hugo
    git clone https://github.com/hariprakazz/cascade /tmp/cascade
    cd /tmp/cascade && go build -o /tmp/cascade-hugo .
    cd /tmp/hugo
    python3 /tmp/cascade/benchmark/hugo-crosscheck.py 61e3122e3 b44b698ec c9ac14cd2

The script checks out each commit it is given, then returns to `master`.

limits:

- Go imports only, with build tags for the host OS. A directory whose files are all excluded still counts as a package: Hugo's `deploy` sits behind the `withdeploy` tag, so cascade counts 192 packages where `go list` counts 191.
- Test files are excluded, so a package used only by another package's tests is not marked affected.
- Go files directly in the packages directory (Hugo's root package), `go.mod`, `go.sum` and non-Go files report nothing. Dependency bumps therefore affect no package.
- Vendor and cgo are not handled.
- Rust and D dependencies are matched by bare name, so they only link to top-level package names.
- Eight commits is a small sample.

## status

27 passing tests (unit and end to end) cover graph traversal, import parsing across all three
languages, build-constraint filtering, test-file exclusion, and the git edge
cases above. Building this in public alongside my GSoC 2026 work on the D
language's build tooling.

## roadmap

- [x] git diff-based change detection
- [x] real dependency graph from Go imports (not hand-maintained config)
- [x] build-constraint-aware parsing
- [x] Rust (`Cargo.toml`) support
- [x] D (`dub.json`) support
- [x] rename, merge-commit, and shallow-clone correctness
- [x] benchmark against a reproducible multi-language fixture
- [x] nested package support and a cross-checked run on gohugoio/hugo
- [x] `--format=github-matrix` and GitHub Actions integration
- [x] Homebrew install (tap points at this repo directly, no separate tap repo)
- [ ] `--visualize`, print the dependency tree
