# Changelog

What changed in each release, newest first ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/)).
Versions follow [SemVer](https://semver.org/); while they are 0.x a minor release may change the CLI.
The `--json` shape has a version of its own, `schema_version` (docs/json.md). A release takes its
notes from its section here (`tools/release-notes.sh`).

## [Unreleased]

## [0.19.0] - 2026-12-18

### Added

- Routes a DI module registers through a multibinding (a Hilt `@IntoSet` of Navigation 3 entries,
  an `@IntoMap` of tab graphs) are hosted by the screen reading the injected `Set` or `Map`, so
  `nav-path`, `screens` and `impact` go through it. The annotations are a new setting,
  `di.multibinding`; the `android` preset has Dagger's and Metro's (decisions/0047).
- A start route a plain `@Provides` returns (`@Provides fun start(): NavKey = Home`) is opened by
  the screen holding what DI fills with it, so `nav-path`, `graph` and `impact` go from the
  Activity to it instead of answering "unknown". Two new settings, `di.provides` and `di.inject`;
  the `android` preset has Dagger's, `javax.inject`'s, `jakarta.inject`'s and Metro's (decisions/0048).
- A Navigation 3 route a deep link decodes (`UriDeepLinkMatcher(uri, serializer<Product>())`) is a
  start screen of the screen making the matcher, so `nav-path` reaches it through the Activity's deep
  link and `screens --unreachable` no longer lists it: on the Navigation 3 recipes, 6 of 21
  unreachable screens; the 15 left are reached only from tests or through a Compose
  `AndroidFragment`. The `nav3` preset's `navigation.start` lists the matcher.
- `--app` on `build` and the queries, and `app` in codemap.yml: the app a map is of, by its Gradle
  path (`:app`) or directory, in a build with several (decisions/0050).
- `docs/nowinandroid.md`: codemap on a pinned commit of Now in Android, step by step, with each answer
  and a `grep` that checks it against the app's sources.

### Changed

- A map is of one app, as an APK is: in a build with several apps of one variant (a sample next to
  the product) it held them all, and a class of one name in two apps silently replaced the other
  (on the Navigation 3 recipes, `app`'s screen picker, so 150 of its screens had no way). The app is
  `--app` on `build` and the queries (its Gradle path, `:app`), `app` in codemap.yml, else the one
  with the most project dependencies; `meta.index.app` names it (`schema_version` 5.4.0). The map
  moves from `<variant>.snap` to `<app>-<variant>.snap`, as Gradle names the APK
  (`build/codemap/app-debug.snap`): a script reading the
  old path needs the new one. `build` warns of classes of one name in two modules (one replaced
  the other in the map). The build hook keeps each app's map fresh, a dynamic feature's in its app's map:
  rerun `codemap wrapper` to get it (decisions/0050).
- Generated DI code is known by the marker its generator puts on it (`@DaggerGenerated`, Hilt's
  `@OriginatingElement`, Metro's `@MetroImplMarker`, a factory's supertype), a new setting
  `di.generated`, instead of by Dagger's and Hilt's class names: Metro's factories and graph, and the
  Dagger factory of a `@Provides` not named `provide…`, are DI glue, so `impact` goes from what DI
  provides to the code it hands it to (a Room DAO now reaches its screens) and no longer walks
  through Metro's graph to the `Application` (decisions/0049). `crash` no longer gives a frame the
  status `generated`: what marks a class generated is in the class, and a frame of a class the map
  lacks (Hilt's components, compiled apart) is `not_found`.
- `build` warns of each class file it cannot read, with its path and what broke, instead of only
  counting it in `parse_errors`: a class left out takes its calls and screens with it.
- `impact` and `changes` no longer go from a screen class reached through its code (a base
  Activity's `onUserInteraction` ending a timed-out session) to code that only names its type (a
  helper casting the current Activity to the base), and from there to every route: a change to what
  the logout cleans up reached half of a 78-module app's screens as `direct`; what is left is the
  base's subclasses, `via: base`, which `--direct` leaves out (decisions/0052).
- The text of `impact` and `changes` lists what changed in the order of `--json` instead of the
  diff's, and symbols it names alike (the lambdas of one composable, overloads) as one entry with
  all their lines: a pull request to one screen of Now in Android went from 41 entries to 28.

### Fixed

- Kotlin's `access$…` accessors no longer take the line of their class's header: a change to the
  header (an annotation, the primary constructor) is the constructor's, not an accessor's named
  after a private member (`MainActivity.getViewModel()` on Now in Android), and an accessor reads
  on the line of the method it calls, or with no line for a field it reads.
- A route registered in a composable lambda that captures nothing (Compose keeps it in a
  `ComposableSingletons` field) is hosted by the Activity whose `setContent` reads that field;
  `screens` and `nav-path` showed it with no host.
- A route a class registers in its override of an interface's method (a feature's `Scene` bound
  `@IntoSet`, whose `register` a provider calls over the `Set`) is hosted by the screen reaching that
  call, and one an abstract base's override registers by the screens extending it: on a Navigation 3
  app six of its seven screens had no host (decisions/0051).

## [0.18.1] - 2026-12-17

### Added

- An Agent Skill, `skills/codemap`: Claude Code, Codex, Cursor and other agents learn which command
  answers which question, when an answer is stale and how to read it. A project adds it with
  `npx skills add v-kravchenko/codemap` (decisions/0046).

### Changed

- `used-by`, `uses`, `crash`, `find` and `modules` color their text answers as `impact` does
  (decisions/0044); `used-by`, `uses`, `crash` and `find` put each path on a line of its own under
  its symbol: the answer is about half as wide, and the path stays one a terminal links to.
- `impact` and `changes` put the path of each changed symbol and of each step of `--to` on a line
  of its own as well, with names and modules in columns, and color the answer of `--to`.
- `install.sh` warns when another codemap comes earlier in PATH and names its version, as an old
  `go install` in `~/go/bin` does, which would still run as codemap.

### Fixed

- `crash` puts a constructor's frame in the constructor, where it took the getter of a property the
  constructor declares, which shares its first line.
- `install.sh` takes a `CODEMAP_INSTALL_DIR` ending in a slash as the directory PATH names, where it
  asked to add to PATH a directory already there.

## [0.18.0] - 2026-12-17

### Added

- Colors on a terminal: `impact`, `changes`, `screens` and `nav-path` show screens, modules, the
  changed symbols and headings in colors and dim what explains them. `NO_COLOR` turns them off,
  `CLICOLOR_FORCE` or `FORCE_COLOR` on through a pipe; files, pipes and `--json` stay plain
  (decisions/0044).
- `navigation.start`: the calls whose route is the start screen of the screen running them
  (`NavHost`, `rememberNavBackStack` in the presets; a project's own function in `codemap.yml`). Of
  ways that cost the same, `nav-path` takes the one through the start screen, not the first by name:
  on Now in Android, MainActivity -> ForYouNavKey -> TopicNavKey, not through BookmarksNavKey
  (decisions/0045).
- A module only the debug variant takes (`debugImplementation`, such as a test manifest) has its
  screens marked `debug` in `graph`, as a debug source set's: from the Gradle model, with no setting.
  `build --info` lists them and the start routes (`debug_modules`, `start_routes`; schema 5.3.0).

### Changed

- The text of `impact`, `changes` and `crash` is narrower: the screen and module columns are as wide
  as their longest entry, not 50 and 28 characters; a way to a screen starts after the change when it
  is one symbol (`-> CartFragment.onViewCreated()`), as `Changed:` names it; the modules line names
  the three most affected and counts the rest (`--json` has them all).
- `nav-path` explains `~push~>` and `~auto~>` only when its answer has such a step: the line under
  every answer was longer than the answer.
- Without settings, codemap fits the project: a `codemap.yml` that names no variant (or none at all)
  maps the debug variant of the app with the most module dependencies in `codemap.model.json`
  (`demoDebug` of a flavored app, which had no `debug` to map), and without a `codemap.yml` the
  `dagger-android` and `nav3` presets are on when the build files name their library
  (decisions/0043). `codemap config check` says what it took.

### Fixed

- `nav-path` explains a step by the code that runs it, not by the screen making the ViewModel whose
  base runs it: a splash screen whose ViewModel opens the login from `onCreate()` and from
  `handleError()` showed `handleError > navigateToNextScreen`, now `checkNextFlow >
  navigateToNextScreen`. Steps such a making hid come back too: on a large app 42 screen-to-screen
  steps, making 23 ways shorter (Splash -> RestorePass, not through the login).
- A function calling an inline function of its own file has its own lines: the inline body copied
  into it (`screen {}`, a private `inline fun` helper) gave it the helper's lines, so `find` and
  `used-by` pointed at the helper and `changes` and `crash` matched its lines to the caller.
- `impact` of a whole class (and `changes` of its file) reaches the screens its members reach: a
  ViewModel whose constructor both names the class and calls it was taken as only naming it, and
  the walk stopped there, so on Now in Android `impact GetFollowableTopicsUseCase` answered no
  screen where its `invoke()` reaches ForYou and Interests (13 of 368 classes were short).
- `find` answers a pattern with alternatives (`Repository$|Dao$`), `\b` (`UserData\b`) or a class
  and its member (`LoadingWheelKt.NiaLoadingWheel`): each answered nothing, as the words of the
  pattern were all required, in order, in the symbol's own name.
- A method and its compiler-made twin (`invoke` and `invoke$default`, a bridge) print one line, not
  two: in `Changed:` and `changed` of `impact`, and in `used-by` and `uses`, which no longer list
  the twin as a user of the method; lines of `used-by` and `uses` that read the same are printed once.
- `find` without `--all` leaves out `ComposableSingletons` and the members the compilers add
  (`$stable`, `$VALUES`, `x$delegate`, `f$default`, bridges), not an `internal` member, whose name
  kotlinc ends in its module's (`refresh$app`); `used-by` shows Compose's read of
  `$stable` as `type`.
- A copy of an inline function (`$$inlined$map$1`) shows no line of the function's own file as one
  of the class's file (an import, a comment): its methods take only lines of their file.
- `changes --files` given a source file says so, where it read the file's lines as paths changed.
- `impact` with no screen prints `Screens: 0`, not `Screens: 0  ()`; the legend of `nav-path
  --verbose` no longer breaks mid-sentence.
- Gradle's Isolated Projects (`org.gradle.isolated-projects=true`, before Gradle 9.7
  `org.gradle.unsafe.isolated-projects`): `init` failed at once, and the
  build hook failed the project's own build, as the model script read every project from one place.
  Each project now describes itself (decisions/0042); `init` turns them off for its one run. Run
  `codemap wrapper` to update the hook's copy.
- The releases are built with Go 1.27.5: 1.27.4's `net/http` and `encoding/json` had four advisories
  (GO-2026-7038, -7049, -7051, -7052).
- `modules` and `--module` take a Gradle path without its leading colon, `core:data`, as Gradle's
  own messages print it; `modules core:data` answered that there was no such module.

## [0.17.0] - 2026-12-09

### Added

- `modules`: the modules a change reaches through the declared project dependencies of the Gradle
  model, from git, a diff, a list of files or modules named, each with its way; a test dependency
  reaches only the tests of its module, a changed build file every module. It reads no map, so CI
  can choose the modules to test before compiling (schema 5.2.0, error kind `model`). The model now
  has the dependencies of each module's tests: run `codemap wrapper` to update the hook's copy.
- `modules --graph [MODULE...]`: the declared dependencies between the modules as a Mermaid
  flowchart, every module or what the ones named depend on (`--in`: what depends on them, `--depth`),
  compile, runtime-only and, with `--tests`, test dependencies drawn apart. It leaves out the
  dependencies another way leads to too, so a large project's graph reads, and says how many;
  `--all-edges` draws them, and its `--json` has every edge with `implied`.
- `screens`, `nav-path`, `impact`: a fragment or dialog no navigation graph hosts gets as its host the
  Activity whose code makes it (a transaction, a `ViewPager2` page, a dialog a hosted fragment shows),
  when only one does; `screens --host` lists it.

### Fixed

- `nav-path`, `graph` and `screens --unreachable`: a project's own function in `navigation.graph`
  (`section(Cards) { ... }`) no longer opens the graph it registers, which made the graph's first
  screen look reachable from the host itself.
- `build` no longer leaves a plain Kotlin or Java (JVM) module out of the map, nor, for a flavored
  or extra build type (`freeDebug`, `benchmarkRelease`), the libraries without it: each module's
  classes are those of the variant the Android Gradle plugin matches, its build type or a JVM
  module's `main`, as `modules` takes them. A module the app depends on that no variant matches
  is named on stderr when the map is built.
- The variants of `codemap.model.json` are the apps' only: `--variant main` (a JVM module's) is an
  error, and so is the default `debug` of a flavored app, whose map had no class of the app: set
  `variant` in `codemap.yml` (`freeDebug`). The build's hook, when only a library or a JVM module
  compiled, rebuilds the maps of the apps' variants that take it, of those the app compiled once,
  instead of a map of the module's own variant; run `codemap wrapper` to update the hook's copy.

## [0.16.0] - 2026-12-08

### Added

- docs/usage.md: the commands in depth, the wrapper and build hook, codemap in CI; the README keeps
  the pitch, a quick start, the commands and the GitHub Actions steps.
- `changes --to TARGET`, as `impact --to`: the whole way from a diff to one screen or symbol, each
  step with its kind and line, so a reader asking why a merge request reaches a screen gets it in one
  query, not one `impact --to` per changed symbol. Its `--json` has `to`, `changed` and `steps`, then
  `not_covered` and `warnings` (schema 5.1.0). `--all` takes every match of an ambiguous target;
  not with `--base-db`.

### Changed

- `build` takes half the memory at its peak (2.7 to 1.3 GB on a 34,000-class project, as fast): it
  keeps one copy of the names classes share, smaller references of method code, lets go of the
  parsed classes once the map is made and leaves the collector at Go's default. `GOGC=400` in the
  environment trades memory for a little time.
- `nav-path` charges a step a screen takes by itself: its ViewModel, made when the screen is, starts
  a coroutine or a flow collector that opens the next screen (a status poll, a task queue run at
  start). Such a step costs `nav_path.costs.auto` (10) more, so the way a user taps through wins
  without a `push_markers` entry for each such method. On a large project 86 ways leave a task
  queue for the flows users take; projects without such steps are unchanged. Such a step is
  `~auto~>` in the text and its `way` is `auto own` or `auto shared` (schema 5.1.0).
- A push step of `nav-path` names the `nav_path.push_markers` entry it goes through: `marker` in
  `--json`, `(push marker X)` in the text, so a project marking more than pushes (a task queue, a
  server-shown button) sees which (schema 5.1.0).

### Fixed

- `nav-path`, `graph` and `screens --unreachable` missed three ways a screen opens another: through
  an `ActivityResultContract` that is an `object` (nested in the Activity it opens or not), from a
  ViewModel only the route's composable names (`XScreen(viewModel: XViewModel)`, the route
  registered in a DI module or a graph builder), and from a lambda that captures nothing, which
  Kotlin makes a singleton (`flow.collect { ... }` in a ViewModel). On a large project unreachable
  screens fall from 22 to 17. They read it from the map, which `build` redoes for a new codemap.
- `impact --to` a method, a field or a nested class gave a way to any other code of its file: a
  sibling method or top-level function counted as the target. Now the way ends at the symbol, and
  a class target at its own code (its nested classes and lambdas included).
- `changes` warned that a file saved in the second the map was built had been edited after it.
- `impact --to` and `changes --to` with two screens of the target's name took the nearest; now an
  `ambiguous` error lists them (`--all`: the nearest). Options of the full report (`--kind`, `--nav`,
  `--direct`, `--no-paths`, `--no-preview`) are refused with `--to` instead of ignored, and an empty
  value (`--to ""`) is an error, not the option left out.
- A lambda of an init block compiled by Kotlin 2 was named `_init_` in `nav-path` and `graph` hints;
  now `init`, as from earlier Kotlin.

## [0.15.2] - 2026-12-07

### Fixed

- A route whose content a hand-written DI module registers (`@Module` `@Provides` a graph of tabs)
  is reached from its content: `impact` and `changes` gave no screen for the code of such a tab,
  and `graph`, `nav-path` and `screens --unreachable` saw nothing the tab opens. On a large project
  with its main tabs registered that way, unreachable screens fall from 77 to 22 and `nav-path`
  goes through the tabs instead of a push. `graph`, `nav-path` and `--unreachable` read it from
  the map, which `build` redoes for a new codemap.
- Built with Go 1.27.4, which fixes the `net/http` vulnerability GO-2026-6859.

## [0.15.1] - 2026-11-04

### Changed

- `graph` and `impact` take a way's navigator from its dominators: the nearest node every way
  passes that `nav_path.hub_min` or more screens share. A way through code every screen calls (a
  state observer signing out) is `opener`, not `direct`, though a navigator some screens pass sits
  below it; and a change to one navigator reaches the screens behind another calling it as `opener`.
  On a large project 1,697 of 6,325 ways of `graph` turn `opener`; `nav-path` is unchanged. No
  rebuild needed.

## [0.15.0] - 2026-11-04

### Added

- `graph` without a screen gives the whole graph: every way one screen opens another, as `build`
  found them, none merged or cut, a line each; with `--json` the screens with the fields of
  `screens`, the ways with `via` (`direct`, `opener`, `base`, as `impact` names them), `shared` (the
  code every shortest way from the screen passes, with how many screens share it: a way every screen
  inherits, such as a logout, tells itself apart), `location` (the line of the call opening the
  screen) and `source_location`, the navigators, the base classes whose code opens screens (one row
  each, not an edge per subclass) and the entries. 0.1 s for 969 screens and 6,325 ways.
- A map of an older codemap of the same index major is read, not refused: what it lacks is left out
  of the answer, named in `meta.index.missing_columns` and warned of on stderr; a newer one's
  columns this binary does not know are skipped. A CI job using a map another job built no longer
  fails on a release that only adds to the map.

### Changed

- `graph --json` names nodes by `id` (a screen's `target`: two screens of one name in two modules
  differ) in `nodes`, `edges`, `roots`, `to` and `more`, gives each node the fields of `screens` and
  each edge `via`, `hub`, `base`, `shared`, `host`, `host_module`, `location`, `source_location`, and
  keeps every edge (`graph.max_edges` caps the Mermaid text only); `shared` (the target's name) and
  `edges_left_out` are gone (schema 5.0.0). The Mermaid text is unchanged.
- The map's format: columns by name, `index_version` 14.0, the line of each edge's code. A map of
  0.14.0 or older is refused once: rebuild it (the build hook does). `build` takes about 10% longer.

### Fixed

- `impact` and `changes` reach a preview declared in the screen's own class: a change to a member
  composable of a fragment or Activity lists the preview drawing it (`--kind preview`), as one of a
  top-level composable did; the walk goes on inside that class only.
- `used-by` no longer counts a preview declared in a screen's class as that screen's code (`screens`
  is empty, as for a top-level preview).

## [0.14.0] - 2026-11-04

### Added

- `screens` gives an Activity, fragment or dialog its `content`: the repo composables its own code
  calls (`setContent { }`, an overridden composable its base class calls), of any module, those its
  routes draw left out (schema 4.8.0). It is what the screen calls, not a claim that a shared body is
  the screen's: `previews` and `used-by` `screens` are unchanged. Rebuild the map to see it.

### Changed

- `install.sh` says each step on stderr (looking up the release, downloading, checking, installing)
  and shows curl's progress bar when stderr is a terminal, not in a CI log; `CODEMAP_QUIET=1` keeps
  it to errors.

## [0.13.1] - 2026-11-04

### Fixed

- `screens` gives an Activity or fragment the previews of the composables written in its own class
  (a private `@Composable` its `setContent` or an overridden composable calls, a preview declared
  beside it): they were left out, so such a screen had no `previews`. Rebuild the map to see them.

## [0.13.0] - 2026-11-02

### Added

- `used-by` takes several symbols, and each item of its `--json` says which one it uses (`target`)
  and what its code is to it: the method it was written in (`source`, a lambda or coroutine counting
  as the method creating it), whether that is a constructor (`constructor`) or a supertype's code
  calling a hook (`supertype`), and the screens whose own code it is (`screens`) (schema 4.7.0).
- `find --owner REGEX` keeps the members of matching classes; `find --json` gives each class, method
  and field its `visibility`, the repo methods it `overrides` and whether it is `synthetic`.
- The map keeps the `EnclosingMethod` of lambdas (index version 13): a map built by an earlier
  version must be rebuilt (`codemap build`, or the build hook).

## [0.12.1] - 2026-10-29

### Fixed

- `via: opener` takes the whole navigator class, not only the method screens share: a screen calling
  a method of the navigator no other screen calls (a splash routing a push) is `opener`, not
  `direct`; a change inside the navigator itself is `direct` for the screens behind it, as a change
  to a hub or a base is.

## [0.12.0] - 2026-10-29

### Added

- `impact`, `changes` and `crash` say for each screen what the change reaches it through, in
  `--json` `via` and in the text: `direct`, `opener` (a navigator shared by many screens), `hub` (a
  method naming many classes of one supertype) or `base` (code a base class runs for all its
  subclasses); `--direct` keeps the direct ones (schema 4.6.0). The answer is otherwise the same.
  New settings `impact.hub_subtypes` and `impact.base_subclasses`, set by the `android` preset: a map
  built by an earlier version is out of date for its settings until rebuilt (the build hook or
  `codemap build` does it).

## [0.11.0] - 2026-10-29

### Added

- A query that fails with `--json` prints an `error` object on stdout: its kind (usage, map, input,
  git, not found, ambiguous, not reached) and, for a symbol or file not found, why: a module not
  compiled, a file that is no input of the map, or not in the map (schema 4.5.0).

## [0.10.2] - 2026-10-29

### Fixed

- A query no longer calls the map out of date where its classes are not compiled, as in a CI job
  using a map built by another job from the same commit: a class directory with no class file is
  not compiled rather than changed, and the map is checked by the sources, resources and manifests
  alone; `meta.index.uncompiled` names those modules (schema 4.4.0).

## [0.10.1] - 2026-10-28

### Fixed

- A build no longer waits minutes on a stalled download of codemapw: the download has timeouts,
  the build hook skips a download that failed in the last 15 minutes, and the build waits on codemap
  3 minutes at most.

## [0.10.0] - 2026-10-28

### Added

- `crash [FILE]` reads a crash's stack trace, as Crashlytics exports it, logcat prints it or Java
  writes it, and answers where it threw, the entry into the app's code and the screens and
  components it ran for: those of the own frame reaching the fewest, so a shared helper that threw
  no longer stands for every screen using it. `--mapping` reads an obfuscated trace by the build's
  R8/ProGuard `mapping.txt`, inline chains and line ranges included (schema 4.3.0).

## [0.9.0] - 2026-10-28

### Added

- `impact` and `changes` list the components a change reaches next to the screens: the application,
  services, receivers and providers of the manifests, and the workers by `components.worker_bases`
  (WorkManager's in the `android` preset); `build --info` counts them. A change reaching only a push
  service or `Application.onCreate` no longer looks like it reaches nothing (`components`, schema
  4.2.0). Maps are rebuilt (index version 12).
- `nav-path` starts a way at a push too: a screen the code of a service or receiver taking a push
  opens (`nav_path.push_actions`, Firebase's in the `android` preset) gets a `push` entry instead of
  `outside`, and `--entry push` starts there.
- A query warns when codemap.yml or its presets give other settings than the map was built with,
  and with `--strict` exits 3: such a map may answer anything differently
  (`meta.index.stale_inputs.config`, schema 4.2.0).

## [0.8.0] - 2026-10-28

### Changed

- A preview drawing a body that its screen's composable calls in another file of the module goes
  with that screen (the one whose composable, Activity or fragment is in the preview's file, when
  several draw the body), and a composable returning a value (a theme getter, `remember*`) is no
  longer in `content` or links a preview to a screen. A route's preview no longer goes with the
  Activity or fragment hosting it too, and a route registered in an Activity's own NavHost without
  captures gets its `content`. Maps are rebuilt (index version 11).

## [0.7.0] - 2026-10-27

### Added

- `changes --base-db`: a top-level Kotlin function (a preview) moved to another file of its package
  is no longer a screen added and one removed: `screens[].moved_from` names it and its location in
  the base (schema 4.1.0).

### Changed

- A module no app depends on (a test helper, `testImplementation` only) is no longer missing from
  the map, so `--strict` does not fail on it; the build's hint for modules not compiled names the
  app's compile tasks instead of each module's. `codemap init` (or `codemap wrapper` for the hook)
  writes the module dependencies this needs.

## [0.6.0] - 2026-10-27

### Added

- `changes --base-db FILE` takes the code map of the base: `changed[].status`, `screens[].added`
  and `removed` come from the two maps by node id and member name, routes and nested screens
  included; `meta.refs.base_map` names its commit and variant, and a map of another commit or
  variant warns (exit 3 with `--strict`).
- `codemap diff --base FILE` compares two maps: the screens, manifest entries and opens between
  screens that only one has, so a debug-only screen or a release-only path shows without reading
  both maps' answers; for two revisions too.

### Removed

- `changes` no longer reads the base's text to tell added from modified and to find removed
  screens: those regular expressions missed routes, nested classes and moved declarations, and
  misjudged a dozen statuses on a real project. Without `--base-db`, `changed[].status` and
  `removed` are `null`.
- `screens[].status` of `changes`: `screens[].added` says whether the screen is new, `depth`
  whether it changed itself (0) or through what it uses.
- `changes --format targets`: `--json` with a JSON tool gives the same lines.
- `schema_version` 4.0.0.

## [0.5.0] - 2026-10-27

### Added

- A map built while modules were not compiled says so: `meta.index.missing_modules` in every
  `--json`, a warning of every query, exit 3 with `--strict`, `code map: 31 of 78 modules compiled`
  from `build`; their classes compiled since make the map stale. Such a map used to answer as if
  whole. `schema_version` 3.7.0.
- `changes` tells what the change adds: `changed[].status` `added` or `modified`, `screens[].status`
  `new`, `changed` (depth 0) or `affected`, and `(added)`/`new` in the text, so a
  consumer knows what has no before without the base's sources.
- Screens name their previews: `previews` in `screens`, `impact` and `changes`, a preview's
  `content` (the composables it draws), and `--no-preview` for the screens no preview shows. A
  preview goes with the screen whose own composables it draws, not a theme or a shared component.
  The map format changes (index 10): run `codemap build`.
- `changes` names the resource qualifiers of a change: `changed[].location` is the changed file
  (`values-night/colors.xml:12`, not `values/`), `changed[].qualifiers` its qualifiers and
  `screens[].qualifiers` those a screen is reached by alone, `only night` in the text: a
  night-only change touches only the night configuration of its screens.
- `changes` names the screens a change removes: `removed[]`, the activities, fragments, dialogs and
  previews the base's text declares and the head no longer has, and `Removed:` in the text.
- `changes --format targets`: a tab-separated line per screen (status, depth, target, module,
  qualifiers), new first, for a script that needs no JSON parser.
- `changes --diff` checks the diff against the sources of the map: a diff of another revision, whose
  lines would name other symbols, gives a warning, and exit 3 with `--strict`.

## [0.4.2] - 2026-10-27

### Fixed

- `codemap wrapper --version X` of another release wrote its own build hook under X's header; it
  now runs release X through codemapw to write X's files, and refuses releases before 0.4.0.

## [0.4.1] - 2026-10-27

### Fixed

- The build hook builds the map when the compile tasks were up to date too: a map that was missing
  or deleted stayed missing until something was recompiled. A fresh map costs the check, ~0.15 s.
- The build hook writes the model again after the build, from the configuration cache: on a cache
  hit the model of an earlier configuration (another branch) stayed, and `build` stopped with "run
  `codemap init`".

## [0.4.0] - 2026-10-27

### Added

- `install.sh`: installs a release on Linux or macOS with one line, for CI and machines without Go;
  checks the download against the release's checksums.
- `codemap wrapper`: writes `codemapw` and `codemapw.cmd`, which run a pinned release checked by
  sha256, and `gradle/codemap.gradle`, which a project applies in its settings so that each build
  writes the model and rebuilds the map of each variant it compiled. After a pull, a build is all
  a developer needs before `./codemapw` answers.

### Changed

- `codemap build` takes over the model the build hook wrote (`build/codemap/gradle-model.json`)
  when it is newer than the build files, so `codemap init` is not needed with the hook.
- Two `codemap build` at once no longer share a temp file: each writes the map through its own.

### Security

- Built with Go 1.27.3: `codemap wrapper` downloads over TLS, and 1.27.2 trusted compromised
  intermediate certificates (GO-2026-6809).

## [0.3.0] - 2026-10-27

The first public release.

### Added

- `codemap init`: one Gradle run (configuration only) writes the project model, `codemap.model.json`;
  `build` and the queries never start Gradle.
- `codemap build`: the code map from the compiled classes, resources, manifests and navigation XML
  into a mapped binary snapshot; skipped when nothing changed.
- Queries, each with a stable `--json` (schema 3.6.0): `used-by`, `uses`, `impact`, `changes`,
  `nav-path`, `graph` (Mermaid), `screens`, `find`, `build --info`.
- `--variant` on `build` and the queries: a map per build variant, `<variant>.snap` in
  `snapshot_dir`, and `meta.index.variant` in `--json`.
- `--module` globs on `impact`, `changes`, `used-by`, `uses`, `screens`, `find` and `graph`.
- Presets for Activities/Fragments, Navigation Compose (typed and string routes), Navigation 3 and
  navigation events; anything project-specific goes into `codemap.yml`.
- `codemap version`.

[Unreleased]: https://github.com/v-kravchenko/codemap/compare/v0.19.0...HEAD
[0.19.0]: https://github.com/v-kravchenko/codemap/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/v-kravchenko/codemap/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/v-kravchenko/codemap/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/v-kravchenko/codemap/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/v-kravchenko/codemap/compare/v0.15.2...v0.16.0
[0.15.2]: https://github.com/v-kravchenko/codemap/compare/v0.15.1...v0.15.2
[0.15.1]: https://github.com/v-kravchenko/codemap/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/v-kravchenko/codemap/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/v-kravchenko/codemap/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/v-kravchenko/codemap/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/v-kravchenko/codemap/compare/v0.12.1...v0.13.0
[0.12.1]: https://github.com/v-kravchenko/codemap/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/v-kravchenko/codemap/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/v-kravchenko/codemap/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/v-kravchenko/codemap/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/v-kravchenko/codemap/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/v-kravchenko/codemap/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/v-kravchenko/codemap/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/v-kravchenko/codemap/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/v-kravchenko/codemap/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/v-kravchenko/codemap/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/v-kravchenko/codemap/compare/v0.4.2...v0.5.0
[0.4.2]: https://github.com/v-kravchenko/codemap/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/v-kravchenko/codemap/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/v-kravchenko/codemap/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/v-kravchenko/codemap/releases/tag/v0.3.0
