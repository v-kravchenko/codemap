---
name: codemap
description: 'Code map of an Android app built from its compiled classes, resources and manifests (codemap CLI): what a change reaches up to the screens (impact, changes), who uses a symbol (used-by, uses), how a user reaches a screen (nav-path), what a screen opens (graph), the screens with their host, content and previews (screens), the screens a crash stack trace ran for (crash), the modules a change reaches (modules). Use when: blast radius of a change, which screens or previews to check after an edit, callers of a class, method or field across modules, the way to a screen for a device run or a bug repro, dead-screen candidates, which screens a Crashlytics trace ran for. NOT for: reading or explaining code itself, text search in non-code files, behaviour at runtime.'
license: Apache-2.0
---

# codemap: the code map of an Android app

codemap answers questions about an Android project from a map of its **compiled classes**,
resources and manifests: every screen (activities, fragments, dialogs, Compose routes, previews,
layouts), symbol and call. A query reads the map in a fraction of a second and never runs Gradle.

It sees what grep cannot: a call through an interface to its implementation, Kotlin getters and
`$default` overloads, generated navigation directions, the host Activity of a route. It does not
see code it was not built from: see Limits.

## Running it

- `./codemapw` when the project has it (it pins a release; `codemapw.cmd` on Windows), else
  `codemap` on PATH. Below, `codemap` stands for either.
- No map yet (`error.kind` `map`): compile the app's debug variant. With the build hook
  (`gradle/codemap.gradle` applied in `settings.gradle`) that build writes the map; without it run
  `codemap init` once, then `codemap build`. Setup and settings: `references/setup.md`.

## Quick routing

| Question | Command |
|---|---|
| Who calls, reads or types these symbols (any module) | `used-by SYMBOL... --no-di` |
| Whose code a call is: the method a lambda was written in, a base class calling a hook, a screen | `used-by SYMBOL... --json`: `target`, `source`, `constructor`, `supertype`, `screens` |
| What this symbol calls | `uses SYMBOL` |
| Which screens a change to a symbol can reach | `impact SYMBOL... [--no-paths]` |
| Why a change reaches one screen: the whole way, each step with its line | `impact SYMBOL --to SCREEN` |
| Which screens and previews my branch or working tree touches | `changes [--kind all]` |
| How a user gets to a screen (a device run, a bug repro) | `nav-path SCREEN [--entry launcher\|deeplink\|intent\|push]` |
| What a screen opens / what opens it | `graph SCREEN [--depth N]`, `graph SCREEN --in` |
| A screen's host, content composable and previews; the route drawing a composable | `screens FILTER [--kind all]` |
| Screens hosted in an Activity | `screens --host SomeActivity` |
| Screens no entry reaches (dead-screen candidates) | `screens --unreachable` |
| Where a crash ran and for which screens | `crash trace.txt` (`-` for stdin, `--mapping mapping.txt` for R8) |
| Which modules a change reaches, whose tests to run (Gradle model, nothing compiled) | `modules [--base REF]`, `modules MODULE...` |
| Module dependencies as a Mermaid flowchart | `modules --graph [MODULE...] [--in]` |
| The exact name of a symbol, resource or route | `find REGEX [--type class\|method\|field\|resource]` |
| Members of classes, their visibility, what they override | `find . --type method --owner REGEX --json` |
| Screens and opens one variant or revision has and another has not | `diff --base OTHER.snap` |

`codemap COMMAND --help` lists the options; an option a command does not take is an error.
`--module GLOB` narrows `impact`, `changes`, `used-by`, `uses`, `screens` and `find` to some modules
(`feature/cards`, `'!feature/debug'`, `**/impl`).

## Naming symbols

- Short names work when unique: `TopicsRepository`, `TopicsRepository.getTopics`,
  `ForYouNavKey`. A member needs its class (`TopicsRepository.getTopics`, not `getTopics`); a bare
  name finds classes and top-level functions only. A Kotlin property name answers for the field and its `getX`/`setX` together;
  name `Foo.getX` for the reads alone.
- Ambiguous: exit 2, `ambiguous`. Qualify the name (`com.example.feature.Foo`) or add `--all`.
- Not found: exit 2 with a hint; run `find`. With `--json` its `reason` says why: `not_compiled`
  (compile that module), `not_input` (tests, build files: not in the map).
- A top-level function lives in its file class: `find ForYouScreen` shows
  `ForYouScreenKt.ForYouScreen`.
- Modules are **directories** (`app`, `feature/foryou/impl`), not Gradle paths.

## Freshness: before trusting an answer

Every query compares the map with the sources and warns on stderr when it is older:

| Warning / `--json` `meta.index` | Action |
|---|---|
| none | trust the answer |
| out of date, "this answer does not use them" (`stale_inputs.affects_answer: false`) | use the answer; mention the stale map only if the question is about the changed code |
| out of date and the answer uses a changed file (`affects_answer: true`; `--strict` exits 3) | compile the modules it lists, rerun |
| modules not compiled (`missing_modules`) | the answer leaves those modules out: compile them, rerun |
| `stale_inputs.config: true` | `codemap.yml` changed since the build: `codemap build`, rerun |

1. **After editing code, compile before asking about it.** `impact`, `changes` and `used-by` about
   code changed in this session read the old classes until it compiles.
2. Compile only the modules the warning names (`:feature:foryou:impl:compileDebugKotlin`), not a
   whole assemble for the map. A directory's Gradle path is in `codemap.model.json` (`"dir"` and
   its `"path"`).
3. With the build hook, that compile rebuilds the map; without it, or when the build log says the
   map was not rebuilt, run `codemap build`.
4. Ask the user before compiling many modules (more than ~5) or a branch that does not compile;
   otherwise report the answer as stale and name the modules.

## Reading the answers

- `impact` and `changes` print the code way to each screen
  (`TopicsRepository.getTopics() -> GetFollowableTopicsUseCase.invoke() -> InterestsViewModel`).
  Read it before claiming a screen is affected: a way through a shared base class or a session
  check reaches every screen of that base, true but rarely what the user means. Ask about the
  narrower symbol actually changed, or narrow with `--module` or `--to SCREEN`.
- Each screen of `impact`, `changes` and `crash` has a `via`: `direct` (the screen's own code and
  what it calls), `opener` (a navigator many screens share), `hub` (a method naming many
  subtypes) or `base` (code a base class runs for its subclasses). `--direct` keeps the direct ones.
- The default screen kinds are activity, fragment, dialog and route; `--kind preview` or
  `--kind all` adds previews and layouts.
- `changes` diffs against the base branch (`changes.base` in `codemap.yml`, by default
  `origin/main`, then `main`) plus the working tree; `--base REF`, `--files FILE` or `--diff -` give the change
  instead. "Not covered" lists files the map does not read (build files, scripts, deleted files):
  judge those by hand.
- `nav-path` gives the cheapest forward way from an entry. A `~push~>` step needs a notification,
  a deep link or a server task, not a tap; a `~auto~>` step is one the screen takes by itself. From
  the launcher the way runs through onboarding (a fresh install); for a signed-in user start at
  the main screen: `--from MainActivity`. Steps name code, not button labels: find the label in
  the opener's source and strings. `--avoid 'Debug*'` drops screens, `--via X` forces one,
  `--verbose` shows every way with the code of each step.
- `screens --unreachable` lists candidates, not a verdict: a screen opened by reflection, a
  library or a deep link alone is listed too. Check each before deleting.
- For scripts and exact numbers use `--json`: a stable contract with `schema_version`. Exit 0 OK,
  2 user error (`error.kind`: `usage`, `map`, `input`, `git`, `not_found`, `ambiguous`,
  `not_reached`), 3 only with `--strict`.

## Limits: where the map is blind

The map holds one app and one variant (the main app's debug by default) and the project's own classes, so:

- **Not seen**: reflection, deep links resolved from a URI at runtime (a Navigation 3 `UriDeepLinkMatcher` is followed), string routes kept in
  variables, a start route DI provides behind a qualifier, library internals, other variants' and flavors' code
  (`build --variant release`, then `diff`), another app of the build, a sample or a catalog
  (`build --app :NAME`, then the query with `--app :NAME`), back navigation and results (`popBackStack`,
  `setResult`).
- **Wide by design**: a shared base class, resource or `const val` reaches every reader; a crash in
  a coroutine or a callback has no frame of the screen that launched it.
- **"No callers" is not proof of dead code** when the symbol may be reached by reflection, XML
  (`android:onClick`, layouts of another variant), a test or a library callback. Back a deletion
  with `find` and a grep over `*.xml` and the test sources.

The full list: `docs/limitations.md` at https://github.com/v-kravchenko/codemap.

## Not for

- Reading or explaining code: open the files the answer points to (`path:line`).
- Text in non-code files (Gradle, YAML, scripts, strings): grep.
- What actually happens at runtime: run the app.
- Setting codemap up, its settings, upgrading the pinned release: `references/setup.md`.
