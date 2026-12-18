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

On [Now in Android](https://github.com/android/nowinandroid), with no setting, the screens a change
to an interface method reaches, and the code way to each:

<img src="docs/assets/impact.png" alt="codemap impact UserDataRepository.setNewsResourceViewed on Now in Android: BookmarksNavKey, ForYouNavKey, SearchNavKey and TopicNavKey, each through its ViewModel and screen" width="100%">

To repeat it on a pinned commit of Now in Android, and check each answer against its sources with
`grep`: [docs/nowinandroid.md](docs/nowinandroid.md).

`codemap graph MainActivity --to InfoDialog` draws the way to a screen as Mermaid, which GitHub and
GitLab render (here on the test app):

```mermaid
flowchart TB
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

**1. Install** (Linux, macOS; Windows and other ways below)

```sh
curl -fsSL https://raw.githubusercontent.com/v-kravchenko/codemap/main/install.sh | sh
```

**2. Compile the app**: codemap reads the compiled classes

```sh
./gradlew assembleDebug
```

**3. Build the map** (`build/codemap/app-debug.snap`, ~3 s on a large app)

```sh
codemap build                             # an app with flavors: --variant freeDebug
```

**4. Ask**

```sh
codemap screens                           # the screens it found
codemap impact CheckoutViewModel.submit   # what a change to it reaches
codemap changes --base origin/main        # the screens your branch touches
```

> [!TIP]
> Rebuild the map after each compile, or let `codemap wrapper`'s Gradle hook do it. A query warns
> when the map is older than the sources or some modules were not compiled.

## Install

Besides `install.sh` above (Linux, macOS, CI), with Go:

```sh
go install github.com/v-kravchenko/codemap/cmd/codemap@latest
```

Binaries for Linux, macOS and Windows are on
[Releases](https://github.com/v-kravchenko/codemap/releases/latest). `codemap wrapper` adds a
committed `codemapw` and a Gradle hook that keeps the map fresh. Pinning a version, verifying the
download and the wrapper: [docs/usage.md](docs/usage.md).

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
| `modules [MODULE...]` | the modules a change reaches through the Gradle dependencies; `--graph` draws them |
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

## With AI agents

[skills/codemap](skills/codemap/SKILL.md) is an [Agent Skill](https://agentskills.io): it tells
Claude Code, Codex, Cursor and other agents which command answers which question, when an answer is
stale and how to read it. Add it to a project:

```sh
npx skills add v-kravchenko/codemap
```

or copy the directory into the project's skills directory and add what the project's setup needs
([decisions/0046](docs/decisions/0046-agent-skill-in-the-repository.md)).

## How it compares

- **Find Usages** in Android Studio answers one symbol at a time and stops at the call sites.
  codemap follows a whole diff on to the screens, and runs in CI.
- **Affected-module tools** work at module level: a change to a shared module marks every module
  depending on it. codemap answers that too (`modules`, before compiling), and goes on to the methods
  and screens.
- **Dependency-graph plugins** show how modules depend on each other. codemap shows how screens open
  each other and what code each one runs.

> [!IMPORTANT]
> codemap is static analysis: reflection, deep links built at run time and code inside libraries
> are not followed, and one map holds one build variant. [docs/limitations.md](docs/limitations.md)
> lists what it does not see.

## Configuration

Without a `codemap.yml`, codemap runs on the `android` and `nav2-compose` presets, and on
`dagger-android` or `nav3` when the build files name their library; it maps the debug variant of the
main app (`demoDebug` of a flavored one, from the model `codemap init` or the build's hook writes;
`debug` without one). Other presets cover Navigation Compose string routes and
events over Flow or LiveData; `codemap config print` shows the settings in effect. Every setting:
[docs/config.md](docs/config.md).

## Documentation

- [**Usage**](docs/usage.md): the commands in depth, the wrapper and build hook, CI
- [**Configuration**](docs/config.md): every setting of `codemap.yml`, the presets, `codemap init`
- [**JSON output**](docs/json.md): the `--json` contract of each command, exit codes
- [**Limitations**](docs/limitations.md): what the map does not see or gets wrong
- [**Architecture**](ARCHITECTURE.md): the parts, the data flow, the rules of the walks
- [**Decisions**](docs/decisions): why it is built this way (ADRs)
- [**Changelog**](CHANGELOG.md) and [**Roadmap**](ROADMAP.md): what changed, what is planned

## Contributing

Issues and pull requests are welcome: [CONTRIBUTING.md](CONTRIBUTING.md) has the checks and the
rules, [SECURITY.md](SECURITY.md) how to report a vulnerability. This project follows a
[Code of Conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE)
