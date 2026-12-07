# codemap

<img src="docs/assets/social-preview.png" alt="codemap: what an Android change affects, up to the screens, and how users reach them" width="100%">

[![CI](https://github.com/v-kravchenko/codemap/actions/workflows/ci.yml/badge.svg)](https://github.com/v-kravchenko/codemap/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/v-kravchenko/codemap)](https://github.com/v-kravchenko/codemap/releases/latest)
[![Coverage](https://codecov.io/gh/v-kravchenko/codemap/graph/badge.svg)](https://codecov.io/gh/v-kravchenko/codemap)
[![Go](https://img.shields.io/github/go-mod/go-version/v-kravchenko/codemap)](go.mod)
[![License](https://img.shields.io/github/license/v-kravchenko/codemap)](LICENSE)

**What an Android change affects, up to the screens, and how users reach them.**

codemap reads the compiled classes, resources and manifests of an Android project and answers
questions a code review, a QA plan or a CI job asks: which screens does this change touch, how does
a user get to that screen, what does it open. One static binary, no Gradle plugin needed, answers
in ~50 ms.

```
$ codemap impact CartViewModel.total
Changed:
  CartViewModel.total()  app  app/src/main/java/navapp/impact/GenericDi.kt:22

Screens: 1  (fragment 1)

Fragments
  CartFragment                                       app
      CartViewModel.total() -> CartFragment.onViewCreated()

$ codemap nav-path InfoDialog
Cheapest way to InfoDialog (launcher):
  MainActivity              MainActivity.onCreate
  -> ViewsActivity          @navigation/views_graph
  -> ListFragment           ListFragment.onViewCreated
  -> DetailFragment         DetailFragment.onViewCreated
  -> InfoDialog
```

`codemap graph MainActivity --to InfoDialog` draws the same way as a Mermaid flowchart, which GitHub
and GitLab render in Markdown:

```mermaid
flowchart LR
  n1(["MainActivity"])
  n2["ViewsActivity"]
  n3["ListFragment"]
  n4["DetailFragment"]
  n5["InfoDialog"]
  n1 -->|"onCreate"| n2
  n2 -->|"@navigation/views_graph"| n3
  n3 -->|"onViewCreated"| n4
  n4 -->|"onViewCreated"| n5
```

## Why codemap

- **Impact up to the screens.** `impact` and `changes` follow calls, overrides, dependency injection,
  resources and navigation from the changed code to the Activities, Fragments, dialogs and Compose
  routes it reaches, with the path to each, and say whether the screen uses the code directly or
  only through a shared opener or base class.
- **How a user gets there.** `nav-path` finds the cheapest way to a screen from the launcher, a
  push or a deep link; `graph` draws what a screen opens. Navigation XML, Navigation Compose
  (typed and string routes), Navigation 3 and Intents are understood out of the box.
- **Built for CI and agents.** Every command has a stable, versioned `--json`
  ([docs/json.md](docs/json.md)); `changes --base origin/main` turns a merge request into the
  screens to test, `crash` turns a stack trace, obfuscated too (R8 mapping), into the screens it ran for.
- **Fast and self-contained.** A map of a large app (~35k classes, ~1600 screens) builds in ~3 s
  from the classes Gradle already compiled; queries read a mapped snapshot and never start Gradle
  or touch the network.
- **Any project, no code changes.** What differs between projects (screen base classes,
  navigation calls, the variant) lives in a `codemap.yml` and built-in presets.

## Quick start

```
curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh | sh
cd my-android-app
./gradlew assembleDebug                # codemap reads the compiled classes
codemap build                          # writes build/codemap/debug.snap
codemap screens                        # the screens it found
codemap impact CheckoutViewModel.submit # what a change to it reaches
codemap changes --base origin/main     # the screens your branch touches
```

> [!NOTE]
> codemap reads `.class` files, not sources: compile the variant first. A query warns when the map
> is older than the sources or some modules were not compiled.

## Install

On Linux or macOS, in CI too (`CODEMAP_VERSION=0.15.2` pins a release, `CODEMAP_INSTALL_DIR`
changes the directory, default `~/.local/bin`, `CODEMAP_QUIET=1` keeps it to errors; the download
is checked against the release's checksums):

```
curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh | sh
```

A binary for Linux, macOS or Windows from [Releases](https://github.com/v-kravchenko/codemap/releases/latest)
(`gh attestation verify codemap_*.tar.gz -R v-kravchenko/codemap` checks it was built here), or
with Go:

```
go install github.com/v-kravchenko/codemap/cmd/codemap@latest
```

<details>
<summary><b>In a project: codemapw and the build hook</b></summary>

`codemap wrapper` writes four files to commit with the project: `codemapw` and `codemapw.cmd`,
which download this release once (to `$CODEMAP_HOME`, default `~/.cache/codemap` or
`%LOCALAPPDATA%\codemap`) and check it against the sha256 in `codemap-wrapper.properties`, and
`gradle/codemap.gradle`. Applied at the end of `settings.gradle` (`apply from:
'gradle/codemap.gradle'`; in `.kts`, `apply(from = "gradle/codemap.gradle")`), it makes each
build of the project keep the map fresh: the configuration writes the model (no `codemap init`),
and a build that compiles a variant, even up to date, runs `codemapw build --variant` for it
before it ends (a failure is a warning, `CODEMAP_SKIP=1` skips it). A stalled download is cut after
two minutes, a failed one is not tried again by the hook for 15 minutes, and the build waits on codemap
3 minutes at most (docs/decisions/0018). After a pull, a build is all
a developer needs before `./codemapw screens`. `--version` picks another release, `--distribution-url` a mirror;
keep `build/codemap` and `codemap.model.json` out of git.

</details>

## Commands

| Command | Answers |
|---|---|
| `impact SYMBOL...` | what a change to classes, methods or fields reaches, up to the screens |
| `changes` | the impact of a change: git against the base branch, a diff or a list of files |
| `used-by SYMBOL...`, `uses SYMBOL` | what uses a symbol directly, and what it uses |
| `nav-path SCREEN` | how a user gets to a screen: the cheapest way from an entry, and the branches |
| `graph [SCREEN]` | what a screen opens, as a Mermaid flowchart; without a screen, the whole graph |
| `screens [FILTER]` | the screens by kind, with their hosts, content and previews |
| `find PATTERN` | classes, members, resources and routes whose name matches a regexp |
| `crash [-\|FILE]` | where a stack trace ran, and the screens and components it ran for |
| `diff` | what one map has and another has not: two variants, or two revisions |
| `build`, `build --info` | build the map (skipped when nothing changed); what it holds |
| `init`, `wrapper`, `config` | the project model, the wrapper and build hook, `codemap.yml` |

```
codemap init [--gradle CMD]                        # once, and after build files change
codemap wrapper [--version V]                      # codemapw and the build hook for the project
codemap build [--variant V] [--out SNAPSHOT] [--jobs N] [--force]  # default: <variant>.snap in snapshot_dir
codemap used-by|uses|impact|changes|diff|crash|nav-path|graph|screens|find|build --info ... [--variant V] [--json]
codemap COMMAND --help                             # its options; one it does not take is an error
codemap version                                    # the release, or dev for a build from a checkout
CODEMAP_TIMES=1 codemap build                      # time of each stage on stderr
CODEMAP_PROFILE=/tmp/cpu.prof codemap impact X     # CPU profile of a build or a query
```

<details>
<summary><b>More on the commands</b></summary>

`nav-path` shows the cheapest way to a screen; `--via SCREEN` a way through given screens, `--ways`
one way through each screen that opens it, `--from SCREEN` a way from a screen the user is on,
`--entry deeplink` a way from one kind of entry, `--avoid 'Debug*'` a way around some screens.

`graph` draws what a screen opens as a Mermaid flowchart; `--to SCREEN` only the ways to a screen,
`--in` what opens it, `--module feature/cards` one feature's map, `--avoid GLOB` without some screens;
`--direction TB` draws it top to bottom (`LR`, `RL`, `TB`/`TD`, `BT`).
`graph` without a screen gives the whole graph: every way one screen opens another, a line each;
with `--json` each way's ids, `via`, the code it shares with other screens and its lines, plus the
navigators, the base classes whose code opens screens and the entries (docs/json.md).

`--module GLOB` keeps the answer of `impact`, `changes`, `used-by`, `uses`, `screens` and `find` to
some modules, as `.gitignore` takes directories: `feature/cards` with the modules under it,
`'!feature/debug'` everything but, `**/impl` every `impl` (docs/json.md, Module globs).
`screens --unreachable` lists the screens no entry of the manifest reaches, and where the way back
ends; `screens --host X` the screens an Activity hosts; `screens CreateConfirmScreen` the route that
draws a composable; `find --type class` one kind of symbol, `find . --owner 'ViewModel$'` the
members of matching classes; `used-by A B` several symbols at once, `used-by --no-di` without
generated DI code.

`changes --base-db base.snap` tells what the change adds and removes, from the map of the base
(`build --out base.snap` on a checkout of it): routes and nested screens included.

`crash trace.txt` reads a crash's stack trace (Crashlytics, logcat or Java; stdin with `-`) and
answers where it threw, where the trace entered the app's code, and the screens and components it
ran for: those of the own frame reaching the fewest, so a shared helper that threw does not list
every screen using it (docs/decisions/0029). `--mapping mapping.txt` reads an obfuscated trace
by the build's R8 mapping.

`build --variant release` builds the map of another variant next to the configured one
(`build/codemap/release.snap`); a query reads it with `--variant release`.
`diff --base build/codemap/release.snap` lists the screens, manifest entries and opens one map has
and the other has not: two variants, or two revisions.
`build` skips a map built by the same binary from the same inputs (`--force` rebuilds it). Queries
check whether the map is older than the sources and warn of modules not compiled when it was built
(`--strict`: exit with an error when the answer touches a changed file or modules are missing). `changes` needs git; nothing else does (`build` records HEAD when there is one).

</details>

## How it compares

- **Find Usages in Android Studio** answers one symbol at a time and stops at the call sites;
  codemap follows the change on to the screens, for a whole diff at once, and runs in CI.
- **Affected-module tools** (Gradle plugins that pick the modules to test) work at module level: a
  change to a shared module marks every module that depends on it. codemap works at the level of methods and screens.
- **Dependency-graph plugins** show how modules depend on each other; codemap shows how screens
  open each other and what code each one runs.

It is static analysis: reflection, deep links built at run time and code inside libraries are not
followed, and one map holds one build variant. [docs/limitations.md](docs/limitations.md) lists
what the map does not see or gets wrong.

## Configuration

Without a `codemap.yml`, codemap runs on the `android` and `nav2-compose` presets; [docs/config.md](docs/config.md) has every setting.

<details>
<summary><b>Project model: codemap init</b></summary>

`codemap init [--gradle CMD]` runs Gradle once (`help` with `codemap.gradle`, configuration
only, nothing compiled; `--gradle gw` or `$CODEMAP_GRADLE` for another launcher) and writes
`codemap.model.json`: the modules with their Gradle paths, and for every variant the class
directories (the compile tasks' outputs), sources, resources and manifests of its source sets. With
the model `build` takes the modules of `variant` from it, names the modules of the app not compiled
with the tasks that compile them (the app's, when they compile with it), and stops when the build files (settings, build scripts, version catalogs,
gradle.properties, included builds) changed since `init`. Without it the modules are found by
walking the tree for `build.class_dirs`. The build hook (`codemap wrapper`) writes the model on
each configuration instead, and `build` takes it over when it is newer than the build files.

</details>

<details>
<summary><b>Settings: codemap.yml and presets</b></summary>

`codemap.yml` at the root (next to `settings.gradle`) holds what is particular to the project: the
variant, the class directories, the screen base classes, the navigation calls, the nav-path costs.
`extends` merges built-in presets first (`internal/config/presets/*.yml`); lists add up
from the presets to the file, except `build.class_dirs`, `build.source_sets` and `changes.base`,
which replace; a scalar set later wins. Unknown keys are errors. Without the file the tool runs on
`extends: [android, nav2-compose]`. The map keeps the settings it was built with: `build` rebuilds
when they change, the queries read them from the map.

```
codemap config check    # the file and its presets load, patterns compile
codemap config print    # the settings after the presets
codemap config schema   # codemap.schema.json (editors: yaml-language-server)
```

Class names are dotted (`com.example.Base`, `Outer$Inner`); `navigation.register`,
`navigation.open` and `navigation.graph` are `Class.member` globs: `*` is a run of word characters,
the last dot parts the class from the member, `name$default` matches too.

Presets:

| Preset | For |
|---|---|
| `android` | Activity, Fragment and DialogFragment bases; class dirs of AGP 8 and 9 |
| `dagger-android` | the screen bases of dagger-android |
| `nav-events` | a route handed over a Flow or LiveData opens it (the others extend it) |
| `nav2-compose` | Navigation Compose, type-safe: `composable<T>`, `navigation<T>(startDestination = S)`, `navigate(Route)` |
| `nav2-compose-strings` | Navigation Compose, string routes: `composable("post/{id}")`, `navigate("post/$id")` |
| `nav3` | Navigation 3: `entry<T>`, `is T -> NavEntry(key)`, `backStack.add(key)`, a call taking a `NavKey` |

`navigation.typed_routes` (nav2-compose, nav3): a route is the class of the class literal (or the
`is` check) before a `register` call; an object or a constructor call handed to an `open` call, or
left in a method, opens it. The route's own code, its sealed parent's and the deep links built from
a URI at run time do not count. `navigation.string_routes`: a route is the string constant before a
`register` call; `{arg}` and the parts of a string template match any path segment, `?query` is
left out; a route kept in a variable or passed as `Any` is not seen. `navigation.graph`: a nested
graph from its start route and its own route; opening the graph opens the start route.

</details>

## Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md): the parts, the data flow, the rules of the walks, invariants
- [docs/config.md](docs/config.md): every setting of `codemap.yml` and the presets
- [docs/json.md](docs/json.md): the `--json` contract of each command, exit codes
- [docs/limitations.md](docs/limitations.md): what the map does not see or gets wrong
- [docs/decisions](docs/decisions): why it is built this way (ADRs)
- [ROADMAP.md](ROADMAP.md): what is planned
- [CHANGELOG.md](CHANGELOG.md): what changed in each release

## Contributing

Issues and pull requests are welcome: [CONTRIBUTING.md](CONTRIBUTING.md) has the checks and the
rules, [AGENTS.md](AGENTS.md) how the code is laid out, [SECURITY.md](SECURITY.md) how to report a
vulnerability. This project follows a [Code of Conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE)
