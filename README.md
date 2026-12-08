# codemap

<img src="docs/assets/social-preview.png" alt="codemap: what an Android change affects, up to the screens, and how users reach them" width="100%">

[![CI](https://github.com/v-kravchenko/codemap/actions/workflows/ci.yml/badge.svg)](https://github.com/v-kravchenko/codemap/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/v-kravchenko/codemap)](https://github.com/v-kravchenko/codemap/releases/latest)
[![Coverage](https://codecov.io/gh/v-kravchenko/codemap/graph/badge.svg)](https://codecov.io/gh/v-kravchenko/codemap)
[![Go](https://img.shields.io/github/go-mod/go-version/v-kravchenko/codemap)](go.mod)
[![License](https://img.shields.io/github/license/v-kravchenko/codemap)](LICENSE)

**What an Android change affects, up to the screens, and how users reach them.**

codemap reads the compiled classes, resources and manifests of an Android project and answers what
a code review, a QA plan or a CI job asks: which screens a change touches, how a user gets to a
screen, what a screen opens. One static binary, no Gradle plugin, answers in ~50 ms.

```
$ codemap impact CartViewModel.total
Changed:
  CartViewModel.total()  app  app/src/main/java/navapp/impact/GenericDi.kt:22

Screens: 1  (fragment 1)

Fragments
  CartFragment                                       app
      CartViewModel.total() -> CartFragment.onViewCreated()
```

`codemap graph MainActivity --to InfoDialog` draws how a user gets there, as Mermaid that GitHub and
GitLab render:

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

- **Impact up to the screens.** From changed code through calls, overrides, DI, resources and
  navigation to the Activities, Fragments, dialogs and Compose routes it reaches, with the path to
  each.
- **How a user gets there.** The cheapest way to a screen from the launcher, a push or a deep link.
  Navigation XML, Navigation Compose, Navigation 3 and Intents work out of the box.
- **Built for CI and agents.** Every command has a stable, versioned `--json`. A merge request
  becomes the screens to test; a stack trace, R8-obfuscated too, the screens it ran for.
- **Fast.** A 35,000-class app with 1,600 screens maps in ~3 s from the classes Gradle already
  compiled. Queries never start Gradle or touch the network.
- **Any project, no code changes.** What differs between projects lives in a `codemap.yml` and
  built-in presets.

## Quick start

```sh
curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh | sh
cd my-android-app
./gradlew assembleDebug                  # codemap reads the compiled classes
codemap build                            # writes build/codemap/debug.snap
codemap screens                          # the screens it found
codemap impact CheckoutViewModel.submit  # what a change to it reaches
codemap changes --base origin/main       # the screens your branch touches
```

> [!NOTE]
> codemap reads `.class` files, not sources: compile the variant first. A query warns when the map
> is older than the sources or some modules were not compiled.

## Install

| Way | Command |
|---|---|
| Linux, macOS, CI | `curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh \| sh` |
| Go | `go install github.com/v-kravchenko/codemap/cmd/codemap@latest` |
| Binaries | Linux, macOS and Windows on [Releases](https://github.com/v-kravchenko/codemap/releases/latest) |
| In a project | `codemap wrapper`: a committed `codemapw` and a Gradle hook that keeps the map fresh |

Pinning a version, verifying the download and the wrapper: [docs/usage.md](docs/usage.md).

## Commands

| Command | Answers |
|---|---|
| `impact SYMBOL...` | what a change to classes, methods or fields reaches, up to the screens |
| `changes` | the same for a change: git against the base branch, a diff or a list of files |
| `used-by SYMBOL...`, `uses SYMBOL` | what uses a symbol directly, and what it uses |
| `nav-path SCREEN` | how a user gets to a screen: the cheapest way from an entry, and the branches |
| `graph [SCREEN]` | what a screen opens, as a Mermaid flowchart; without a screen, the whole graph |
| `screens [FILTER]` | the screens by kind, with their hosts, content and previews |
| `find PATTERN` | classes, members, resources and routes whose name matches a regexp |
| `crash [-\|FILE]` | where a stack trace ran, and the screens and components it ran for |
| `diff` | what one map has and another has not: two variants, or two revisions |
| `build`, `init`, `wrapper`, `config` | the map, the project model, the wrapper, `codemap.yml` |

`codemap COMMAND --help` lists the options; [docs/usage.md](docs/usage.md) goes through them.

## In CI

Add codemap after the step that compiles the app:

```yaml
- uses: actions/checkout@v7
  with:
    fetch-depth: 0                       # changes needs the base branch
# ... the project's JDK and Android SDK setup
- run: ./gradlew assembleDebug
- run: |
    curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh | sh
    echo "$HOME/.local/bin" >> "$GITHUB_PATH"
- run: codemap build
- run: codemap changes --base origin/${{ github.base_ref }} --json > screens.json
```

`screens.json` follows [docs/json.md](docs/json.md): a pull request comment, labels or a test plan
are a few lines of `jq` over it.

## How it compares

- **Find Usages** in Android Studio answers one symbol at a time and stops at the call sites.
  codemap follows a whole diff on to the screens, and runs in CI.
- **Affected-module tools** work at module level: a change to a shared module marks every module
  depending on it. codemap works at the level of methods and screens.
- **Dependency-graph plugins** show how modules depend on each other. codemap shows how screens open
  each other and what code each one runs.

> [!IMPORTANT]
> codemap is static analysis: reflection, deep links built at run time and code inside libraries
> are not followed, and one map holds one build variant. [docs/limitations.md](docs/limitations.md)
> lists what it does not see.

## Configuration

Without a `codemap.yml`, codemap runs on the `android` and `nav2-compose` presets. Other presets
cover dagger-android, Navigation Compose string routes, Navigation 3 and events over Flow or
LiveData; `codemap config print` shows the settings in effect. Every setting:
[docs/config.md](docs/config.md).

## Documentation

| | |
|---|---|
| [docs/usage.md](docs/usage.md) | the commands in depth, the wrapper and build hook, CI |
| [docs/config.md](docs/config.md) | every setting of `codemap.yml`, the presets, `codemap init` |
| [docs/json.md](docs/json.md) | the `--json` contract of each command, exit codes |
| [docs/limitations.md](docs/limitations.md) | what the map does not see or gets wrong |
| [ARCHITECTURE.md](ARCHITECTURE.md) | the parts, the data flow, the rules of the walks |
| [docs/decisions](docs/decisions) | why it is built this way (ADRs) |
| [CHANGELOG.md](CHANGELOG.md), [ROADMAP.md](ROADMAP.md) | what changed, what is planned |

## Contributing

Issues and pull requests are welcome: [CONTRIBUTING.md](CONTRIBUTING.md) has the checks and the
rules, [SECURITY.md](SECURITY.md) how to report a vulnerability. This project follows a
[Code of Conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE)
