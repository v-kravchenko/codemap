# Limitations

What `codemap` does not see or gets wrong today, as of the current code. Each item names the
workaround if there is one. Items with an open fix are also in `ROADMAP.md`.

## Inputs not analysed

- The map is built from compiled `.class` files, resources and manifests (screens, launcher,
  deep link and intent filters, components). Gradle files (`build.gradle*`, `libs.versions.toml`,
  `gradle.properties`) and ProGuard/R8 rules are not interpreted: `codemap init` asks Gradle for the
  modules, their types and variants, class directories, sources, resources, manifests and declared
  project dependencies. Without a `codemap.yml` the build files are searched as plain text for a
  library's name to turn on its preset (`dagger-android`, `nav3`; 0043), so a name in a comment
  turns it on too; with a `codemap.yml` its `extends:` decides.
- One map holds one app and one of its build variants (`codemap.yml`'s `app:` and `variant:`, default the
  app with the most project dependencies and its debug variant; `--app`, `--variant` for one run;
  decisions/0050). Another app of the build (a sample, a catalog) is in its own map only: a question
  across two apps is two maps. Without `codemap.model.json` the apps are unknown and the map takes
  every module; a class of one name in two of them keeps one, and `build` warns of it. A
  release-only code path, a flavor-specific override, or code gated by `BuildConfig` fields the
  variant does not take is invisible in its map. `codemap build --variant release` next to the
  debug map and `codemap diff --base build/codemap/app-release.snap` shows what only one of them has.
- A module without the app's variant gives the one the Android Gradle plugin would match only by name:
  its build type (`freeDebug` takes `debug`), a JVM module's `main`. A build type matched through
  `matchingFallbacks` under another name (`qa` falling back to `debug`) or a library with a flavor
  dimension the app lacks (`missingDimensionStrategy`) is not matched: `build` leaves them out of the map
  and, with the dependencies in the model (`codemap init` since 0.17.0), names those the app depends
  on directly or through matched modules on stderr.
- A release map is built from the classes before R8: code R8 strips as unused is still in it; an
  obfuscated stack trace is read against it through the build's `mapping.txt` (`crash --mapping`).
- Reflection (`Class.forName`, method handles) and deep links resolved from a URI at run time
  are not followed — a destination reached only that way has no edge into it. Example: a
  screen registered solely through a `NavDeepLink` URI pattern shows no opener. A Navigation 3
  route a deep link matcher decodes (`UriDeepLinkMatcher(uri, serializer<X>())`) is the exception:
  a `navigation.start` call taking its serializer starts it.
- A component is a class of the map: a library's service or provider in a module's manifest
  (`FileProvider`) is not one, and a worker extends a base in `components.worker_bases` through
  the project's own classes only (a library base not listed there hides its workers). Of a
  component's intent filters only the push actions are read (0028), and `diff`, `nav-path` and
  `screens` do not list components (0027), apart from the push service `nav-path` names as an
  entry (0028).

## Impact precision

- Generated DI code is known by the marker its generator puts on it (`di.generated`: Dagger's
  `@DaggerGenerated`, Hilt's `@OriginatingElement`, Metro's `@MetroImplMarker`, a factory's
  supertype), with the classes nested in it; `impact` passes through it, `used-by` marks it and
  `find` hides it. Code a generator leaves unmarked is the project's own to codemap: the classes
  dagger-android generates for `@ContributesAndroidInjector` (`ScreensModule_PaymentsFragment` and its
  nested `Subcomponent`, `Factory`) carry only `@Module`, so `find` lists them (with no source
  location); `impact` and `nav-path` do not reach them. Dagger before 2.39 marked nothing but its
  factories' and injectors' supertypes: its components are not known.
- A non-abstract base `Activity`/`Fragment` is itself a screen (any concrete subclass of
  `android.app.Activity`/`androidx.fragment.app.Fragment` that isn't itself `abstract` or an
  interface counts), so the impact walk reaching that base class stops there instead of
  continuing into its subclasses. Example: `open class BaseFragment : Fragment()` used as a
  real, instantiated screen will absorb paths that should reach the fragments that extend it.
  Workaround: keep shared bases `abstract` (the test fixture `testdata/navapp` does this
  deliberately, see `BaseActivity`/`BaseVmFragment` in `impact/Overrides.kt` and
  `impact/GenericDi.kt`).
- `via` (docs/decisions/0032) tells shared code by the map alone: a screen that routes a push or
  opens a flow by code of its own, not through a navigator class other screens share, is `direct`;
  a navigator made of top-level functions is told by its hub functions only; a
  registry naming fewer classes than `impact.hub_subtypes`, or a base of fewer subclasses than
  `impact.base_subclasses`, is not told; a way crossing several kinds of shared code takes the
  weakest. The thresholds are not listed per node anywhere: `impact --to SCREEN` shows the way.
- A shared resource or constant (`@string`, `@color`, a `const val` many screens read) reaches
  every reader, whether or not the reader's behaviour depends on the value, so `impact` on it is
  wide. Workaround: run `impact` on the code that uses the value when you can.
- A preview goes with a screen by the composables both draw (`screens` `previews`): a preview
  drawing only what no screen of its module draws, or a screen built from composables of another
  module, has none (docs/decisions/0034: a body several screens share is not a picture of any one,
  and a composable of another module drawn by one screen alone is left out with them); a screen's own
  component previews (in its module, drawn by it alone, its class's members included) count as its
  previews. A preview in a file of its own drawing a body several screens share goes with all
  of them.
- `changes` tells what a change adds and removes only from a map of the base (`--base-db`,
  docs/decisions/0022), so the base must be compiled too; without one the status and `removed`
  are `null`. A screen moved to another class name is removed and added, except a top-level Kotlin
  function moved to another file of its package (`moved_from`); two of one package, name and
  parameters moved at once, one also changing its parameters, or one in a facade renamed by
  `@file:JvmName` stay removed and added. `codemap diff` compares by node id: a move is a screen
  removed and one added there.
- The facts of a use (`used-by` `source`, `constructor`, `supertype`, `screens`, and `find`
  `visibility`, `overrides`; docs/decisions/0033) are the bytecode's: `visibility` is the JVM's (a
  Kotlin `internal` member is `public`, a nested `private class` is not `private`); `overrides`
  names repo methods only, not a framework's (`onCreate`); a lambda of a field initializer has no
  `source`. A use reached through a lambda handed down as a parameter counts for the method creating
  the lambda, not for the composable calling it, and the text of the button that calls an action
  is not known (it needs the flow of values, which the map does not keep).
- A non-generic base contract many classes implement and DI binds reaches every implementation, and
  a call reached through a framework singleton (`Application.getInstance()` read from a base
  lifecycle callback) every screen that callback reaches: correct, but wide (ROADMAP). Past
  `impact.base_subclasses` those screens are `via: base`, which `--direct` leaves out; code that only
  names a screen's type (a cast to the base Activity) is not reached (decisions/0052).
- Dead code (a reachable-looking branch nobody actually triggers, e.g. a `when` branch keyed on
  a string your code never constructs) is not detected — the walk cannot tell statically
  unreachable branches from live ones.
- The code that registers a route outside its content (`bookmarksEntry()` around `entry<Bookmarks>
  { ... }`, a `NavGraphBuilder` extension, the builder of a `NavHost`) reaches the screen it runs in,
  the host, not the routes it registers: a builder registering twenty routes would otherwise give
  all twenty for a change of one line. A change inside a route's content lambda gives that route.

## Navigation / nav-path

- A fragment not in a navigation graph gets as its `host` the Activity whose code makes it (a
  transaction, a `ViewPager2` adapter's page, a dialog a hosted fragment shows), only when every way
  up from its constructor ends in the same one: a dialog several Activities show, or one a screen
  with no known host also makes, has none; so has one made by name (a `FragmentFactory`).
- A string route kept in a variable, rebuilt with string concatenation beyond a simple
  template, or passed through as `Any`/an opaque parameter is not resolved; only a literal
  constant (or a `{placeholder}`/string-template segment) right before a `register`/`open`
  call is matched (`navigation.string_routes`).
- A destination registered through a DI multibinding (a Hilt `@IntoSet` of navigation entries, an
  `@IntoMap` of tab graphs) is hosted by the screen reading the injected field (`di.multibinding`,
  decisions/0047), or kept in a field of a class whose constructor takes it, through the interface
  calls between them (`scenes.forEach { it.register(scope) }`, decisions/0051). Not seen: a `Set` or
  `Map` a constructor only uses and does not keep (the generated factory makes the class), and a
  value wrapped in `Provider<T>` or `Lazy<T>`.
- The search for a host goes through a call to an abstract method (an interface's) the registering
  code overrides, not to a concrete one: a route registered in an override of an open method that
  something else calls through its base has no host from that call (decisions/0051). A template
  method calling its own abstract method on `this` hosts the routes in the screens extending the
  overriding class.
- A start route a plain `@Provides` returns is opened by the screen holding what DI fills with it
  (`di.provides`, `di.inject`, decisions/0048), matched by type: a type two such methods of one app
  provide (told apart by a qualifier, `@Named`), a string route and a value a `Provider<T>` wraps
  open nothing.
- A route's `content` (`screens`) lists the repo composables called where the route is registered,
  so a helper composable called there is listed next to the screen; one that only a library draws
  is not listed, and without a LineNumberTable a wrapper's composables count too.
- A route can have more than one host (the same nested graph included from two different
  Activities); `nav-path` picks the cheapest path to one host, so a screen reachable in several
  different ways through different hosts shows only one of them unless you compare branches
  with `--verbose`.
- `nav-path --via` joins the cheapest part of the way between each two screens asked for; when a
  via screen has several hosts, the part from it on keeps the host the part before ended in, which
  is the cheapest way through that state, not always the cheapest way through the screen.
- `nav-path --ways` finds the fork on the cheapest way only: openers of a screen past the fork, or on
  a costlier way, show up only through `--via`.
- `nav-path` charges a step a screen takes by itself (`nav_path.costs.auto`) only when the screen's
  constructor names its ViewModel's type (`by viewModels()`, a DI delegate) and the ViewModel's
  constructor starts the callback that opens the next screen. A ViewModel the screen makes by
  calling its constructor, one codemap does not see as a ViewModel (below), or a screen opened from a Compose
  `LaunchedEffect` is costed as a tap; telling a `LaunchedEffect` from a click needs operand stack
  tracking, and most `LaunchedEffect`s collect events a click emits. So is a ViewModel the screen
  gets in `onCreate` or `by lazy` (its constructor is not on the way) and a Compose route's
  ViewModel (the way runs through the composable, not a constructor). Any lambda the ViewModel's
  constructor makes counts as the callback, so one it only keeps for a tap (a field
  `val onTap = { ... }`, a click listener it sets) or its own click events it subscribes to are
  charged, though a user taps.
- A ViewModel is a class that it or a superclass in the repo declares `androidx.lifecycle.ViewModel`
  as its supertype; one extending `AndroidViewModel` or another library base is not, and a screen
  that only names its type (`by viewModels()`) is not seen opening what that ViewModel opens.
- What a ViewModel opens reaches the screens whose class names its type or whose composable takes
  it as a parameter (`XScreen(viewModel: XViewModel)`); a ViewModel only a helper outside both
  names (a factory, a holder the composable gets it from) leaves what it opens `outside`. An
  `outside` way does not name the code it ends in: `impact` on the opening code shows it.
- Back-navigation and results (`popBackStack`, `Activity.finish`, `setResult`, a
  `NavResultItem`-style callback) are not modeled at all; `nav-path` only answers how to reach
  a screen going forward, never what a screen returns to.
- A screen opened only from a debug-only source set, or only reachable in the IDE/build
  variant other than the one analysed, is not distinguished from a dead screen beyond the
  `debug` marker of the screen itself (a debug source set, a module only the debug variant takes).
  A module is marked only when the variant analysed is named `debug` or `*Debug` and has a release
  twin: a build type of another name (`qa`, `staging`) marks none.
- The start screen (`navigation.start`, docs/decisions/0045) is the route object or string handed to
  the call: a start route the code picks between (`if (x) A else B`) gives the last read, one kept
  in a variable or in a project's own route type (`Wallet.route`) none, and a start key a project's
  function takes as a parameter none unless that function is listed itself. A start route counts
  as the start of every host: of two hosts starting on different routes, both are preferred in a
  tie.

## Graph

- `graph --in` does not follow hosts: it draws every way that opens a screen, also one that runs
  only in a host the way it is drawn from never goes through (the forward `graph` leaves those out
  and counts them in `ways_of_other_hosts`).
- `graph --to` keeps an edge when its screen reaches the target in the steps left, by the fewest
  steps over all ways; a host check further on can still end that way before the target.
- A navigator method that opens two or more screens depending on runtime state (a `when` over
  an app state) is shown as a single node with multiple outgoing edges; `graph` does not know
  which state picks which screen, and it does not separate the branches by which UI button
  triggered the call — a method handling several buttons in one `when` fans out as if it were
  one choice.
- A shared hub (a navigator class many screens call into) collapses once it has more outgoing
  edges than `graph.fanout` (default 15) into a `+N screens` marker instead of individual
  arrows; the full list is still in `--json`.
- The Mermaid text of `graph` and `modules --graph` draws up to `graph.max_edges` (default 400)
  arrows; a `%%` line counts the ones left out, and `--json` has every edge walked.
- `graph` without a screen: `location` is the first line of the code naming the opened screen in the
  method opening it (a method opening one screen twice gives the first call), and a call inlined from
  another file has the line of the inline call; `null` when no step of the way has a line (4 of
  6,325 ways on a large project, a class literal compared in a lambda). `shared` counts the screens
  all of whose shortest ways pass a node, over the shortest ways only (a longer way around it does
  not count), and a parent the walk met later at the same depth (a member of the same class) is left
  out of the dominators. A base row lists the screens extending the base, `[]` for a base of
  ViewModels (its code opens screens from any screen using one: which ones, the map knows only by
  their ways).
- The "known modules/hosts" heuristic that labels a step "in <module>" (so an impossible
  cross-host jump isn't shown as a direct arrow) takes a screen's host from whichever single
  path first reached it during the walk, not from every possible host of that screen.
- `screens --unreachable` runs one `nav-path` walk back from each screen (about 3 s for 1,600
  screens); a screen opened only by reflection, a library or a framework callback the map does not
  see is listed as unreachable, with the end of its way (`unknown`, `outside`) saying why; one
  opened through a base class counts as reached even when no screen extending it is.

## Crash traces

- `crash` names the screens by the own frame reaching the fewest (0029). A trace whose own code
  starts in a coroutine or a callback another class posted (`Handler`, a `Flow` collector) has no
  frame of the screen that launched it: a shared helper there reaches every screen using it (806
  on a 78-module project for a logout coroutine), honest but wide.
- A frame is found by its class and the method whose lines hold its line, else by its name: code
  kotlinc inlined reports the inline function's file and line, so such a frame gets its method by
  name only, and a method name several overloads share gives the first.
- R8 mapping: inline chains, renamed classes and members and line ranges are read; R8's outlines,
  synthesized frames to drop (`com.android.tools.r8.rewriteFrame`) and residual signatures are
  not, so an outlined frame stays as R8 named it (`library`).
- Only the first trace in the text is read, whichever thread it is; the other threads of a dump
  and `Suppressed` exceptions are skipped. An ANR's main-thread trace is read as any trace.

## Build & config

- Settings (`internal/config`) are package-level globals set once by `ApplyConfig`; there is
  no way to hold two different configs (e.g. two variants, or a project and a lookup project)
  loaded in the same process, which also means the config can't easily be made per-goroutine
  if a future command wanted to analyse several variants in one run.
- `internal/query` is a single ~11,000-line package with every query (`used-by`, `impact`,
  `changes`, `nav-path`, `graph`, `screens`) implemented as a method on one `*Graph` type; each
  command has a file of its own, but there is no sub-package boundary between, say, the nav-path
  walk and the impact walk, so a change to shared helpers can affect every command at once.
- `codemap init`'s project model (`codemap.model.json`) has the modules, class directories, source
  sets, resources, manifests and the declared project dependencies of each variant (0024), but not
  the resolved classpath of library `.jar`/`.aar` dependencies: edges stop at the project's own
  classes, so a call into a library's internals is invisible and nothing can tell which library
  class backs an interface.
- `modules` follows the declared project dependencies (0039): a dependent is affected though its code
  uses nothing the change touched, a dependency a plugin adds outside the classpath configurations
  is not seen, and a model the hook's older script wrote has no dependencies of the tests (a warning:
  run `codemap wrapper`). A file outside every module that is no build file (docs, CI scripts) reaches
  none, or the root project's module when it is one; `--head` compares with a commit but reads the
  model on disk. The classpaths of test fixtures (`testFixtures`) are not read: a change in a source
  set of them reaches the dependents of its module, but a module only the fixtures depend on reaches
  no one through them.

## Tooling

- The model script describes a module after its plugins' and its build script's `afterEvaluate`, not
  after a `projectsEvaluated` hook: a source directory or a dependency such a hook adds is not in
  the model (0042).
- `build` holds the whole project in memory: 1.3 GB peak on a 34,000-class project (ROADMAP).
- The hook rebuilds the whole map of a variant after any compile of it, even of one module
  (~3 s on 80 modules); there is no incremental build of the map.
- codemapw's download has no cap on the whole transfer under wget, and on Windows PowerShell 5.1
  `-TimeoutSec` bounds only the wait for the response; the build's 3-minute wait on codemap is the
  backstop there (0018). Windows is checked by reading the script only: no PowerShell run here.
- There is no `export` of the map to a dependency-free, queryable format (the map is read only
  by the CLI's own binary snapshot reader); ad-hoc exploration needs a query flag that already
  exists or a new one, not arbitrary SQL/joins over the map.
