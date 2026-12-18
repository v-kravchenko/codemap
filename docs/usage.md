# Using codemap

The commands in more depth, the wrapper and build hook a project commits, and codemap in CI.
Settings are in [config.md](config.md), the `--json` of each command in [json.md](json.md).

## Commands

```sh
codemap init [--gradle CMD]                        # once, and after build files change
codemap wrapper [--version V]                      # codemapw and the build hook for the project
codemap build [--app A] [--variant V] [--out SNAPSHOT] [--jobs N] [--force]  # default: <app>-<variant>.snap in snapshot_dir
codemap used-by|uses|impact|changes|diff|crash|nav-path|graph|screens|find|build --info ... [--app A] [--variant V] [--json]
codemap modules [MODULE...] [--base REF] [--json]  # the modules a change reaches, from the Gradle model
codemap modules --graph [MODULE...] [--all-edges]  # the module dependency graph, as a Mermaid flowchart
codemap COMMAND --help                             # its options; one it does not take is an error
codemap version                                    # the release, or dev for a build from a checkout
```

### nav-path

The cheapest way to a screen. `--via SCREEN` a way through given screens, `--ways` one way through
each screen that opens it, `--from SCREEN` a way from a screen the user is on, `--entry deeplink` a
way from one kind of entry, `--avoid 'Debug*'` a way around some screens.

### graph

What a screen opens, as a Mermaid flowchart. `--to SCREEN` only the ways to a screen, `--in` what
opens it, `--module feature/cards` one feature's map, `--avoid GLOB` without some screens;
`--direction TB` draws it top to bottom (`LR`, `RL`, `TB`/`TD`, `BT`).

Without a screen, the whole graph: every way one screen opens another, a line each; with `--json`
each way's ids, `via`, the code it shares with other screens and its lines, plus the navigators, the
base classes whose code opens screens and the entries.

### impact and changes

`changes` takes the change from git against the base branch (`--base`, else `changes.base` in
codemap.yml), from a diff (`--diff`) or from a list of files (`--files`).
`changes --base-db base.snap` tells what the change adds and removes, from the map of the base
(`build --out base.snap` on a checkout of it): routes and nested screens included.
`impact --to X` and `changes --to X` give the whole way from the change to one screen or symbol,
each step with its kind and line: why the change reaches it.

### modules

`modules` takes the change as `changes` does, or the modules named, and lists the modules it
reaches through the declared project dependencies in `codemap.model.json`: the changed ones and
those depending on them, each with the way (`app compile <- feature/cart <- core/network`). It reads
no map and needs nothing compiled, so CI can choose which modules to test before building. A test
dependency reaches only the tests of the module declaring it, a change to tests alone only its
module, and a changed build file outside the modules (settings, a version catalog, build-logic)
every module ([decisions/0039](decisions/0039-modules-by-the-gradle-model.md)).

`modules --graph` draws the declared dependencies between the modules as a Mermaid flowchart: every
module, or what the modules named depend on (`--in`: what depends on them, `--depth N` steps). It
leaves out the dependencies another way leads to too, so a large project's graph reads, and says how
many; `--all-edges` draws every dependency the build declares, and `--json` has them all
([decisions/0041](decisions/0041-module-graph-reduced-by-default.md)).

### Narrowing an answer

`--module GLOB` keeps the answer of `impact`, `changes`, `used-by`, `uses`, `screens` and `find` to
some modules, as `.gitignore` takes directories: `feature/cards` with the modules under it,
`'!feature/debug'` everything but, `**/impl` every `impl` ([json.md](json.md#module-globs)).
`screens --unreachable` lists the screens no entry of the manifest reaches, and where the way back
ends; `screens --host X` the screens an Activity hosts; `screens CreateConfirmScreen` the route that
draws a composable; `find --type class` one kind of symbol, `find . --owner 'ViewModel$'` the
members of matching classes; `used-by A B` several symbols at once, `used-by --no-di` without
generated DI code.

### crash

`crash trace.txt` reads a crash's stack trace (Crashlytics, logcat or Java; stdin with `-`) and
answers where it threw, where the trace entered the app's code, and the screens and components it
ran for: those of the own frame reaching the fewest, so a shared helper that threw does not list
every screen using it ([decisions/0029](decisions/0029-crash-screens-by-the-narrowest-frame.md)). `--mapping mapping.txt`
reads an obfuscated trace by the build's R8 mapping.

### Apps, variants and freshness

A map is of one app and one of its variants, as an APK is. `build --variant release` builds the map of
another variant next to the configured one (`build/codemap/app-release.snap`); a query reads it with
`--variant release`. In a build with several apps (a sample next to the product), `build --app :samples:demo`
builds the map of another one (`build/codemap/samples-demo-debug.snap`), and a query reads it with
`--app :samples:demo`; the main app is the one with the most project dependencies, or `app` in codemap.yml.
`diff --base build/codemap/app-release.snap` lists the screens, manifest entries and opens one map has
and the other has not: two variants, or two revisions.

`build` skips a map built by the same binary from the same inputs (`--force` rebuilds it). Queries
check whether the map is older than the sources and warn of modules not compiled when it was built
(`--strict`: exit 3 when the answer touches a changed file or modules are missing). `changes` and
`modules` with no change given (`--diff`, `--files`, a `MODULE`, or `--graph`) need git; nothing else does (`build` records HEAD when there is one).

## The wrapper and the build hook

`codemap wrapper` writes four files to commit with the project:

- `codemapw` and `codemapw.cmd` download this release once (to `$CODEMAP_HOME`, default
  `~/.cache/codemap` or `%LOCALAPPDATA%\codemap`) and check it against the sha256 in
  `codemap-wrapper.properties`;
- `gradle/codemap.gradle` is the build hook.

Apply the hook at the end of `settings.gradle` (`apply from: 'gradle/codemap.gradle'`; in `.kts`,
`apply(from = "gradle/codemap.gradle")`) and each build keeps the map fresh: the configuration
writes the project model (no `codemap init`), and a build that compiles a variant, even up to date,
runs `codemapw build --variant` for it before it ends. A failure is a warning, `CODEMAP_SKIP=1` skips
it. A stalled download is cut after two minutes, a failed one is not tried again by the hook for 15
minutes, and the build waits on codemap 3 minutes at most
([decisions/0018](decisions/0018-wrapper-and-build-hook.md)). After a pull, a build is all a developer needs
before `./codemapw screens`.

`--version` picks another release, `--distribution-url` a mirror. Keep `build/codemap` and
`codemap.model.json` out of git.

## In CI

The job compiles the app, installs codemap, builds the map and runs `changes` against the base
branch: the [README](../README.md#in-ci) has the GitHub Actions steps. Check out with the base
branch's history (`fetch-depth: 0`), or `git merge-base` finds no base. Pin a release with
`CODEMAP_VERSION=X.Y.Z` before `sh`, so a new codemap does not change the answers under a running
pipeline. The `--json` follows [json.md](json.md): a comment on the pull request, labels or a gate
are a few lines of `jq` over it. `modules --json` gives the modules to test or lint from the Gradle
model alone, before the compile: `jq -r '.affected[].path'`.

## Colors

On a terminal, the text answers color screens, symbols, modules and headings (not `graph` and
`modules --graph`, whose text is Mermaid).
`NO_COLOR=1` turns colors off; `CLICOLOR_FORCE=1` or `FORCE_COLOR=1` keeps them through a pipe
(`codemap impact X | less -R`). Files, pipes and `--json` are plain (decisions/0044).

## Install options

`install.sh` takes `CODEMAP_VERSION` (pin a release), `CODEMAP_INSTALL_DIR` (default
`~/.local/bin`) and `CODEMAP_QUIET=1` (errors only); it checks the download against the release's
checksums, and warns, quiet or not, when another codemap comes earlier in PATH. A release archive is attested: `gh attestation verify codemap_*.tar.gz -R
v-kravchenko/codemap` checks it was built by this repository.

## Profiling

```sh
CODEMAP_TIMES=1 codemap build                      # time of each stage on stderr
CODEMAP_PROFILE=/tmp/cpu.prof codemap impact X     # CPU profile of a build or a query
GOGC=400 codemap build                             # faster, about twice the memory
```
