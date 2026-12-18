# codemap: setup and settings

Setting codemap up in a project, its settings, upgrading the pinned release. Daily queries:
`SKILL.md`. Every setting with examples: `docs/config.md` at https://github.com/v-kravchenko/codemap.

## First run

1. Compile the variant the map is of (debug by default): `./gradlew :app:compileDebugKotlin`, or an
   assemble. The map reads class files, so a module not compiled is missing from it.
2. `codemap init` once (it runs Gradle to write `codemap.model.json`, the modules and their
   dependencies), then `codemap build`.
3. `codemap build --info` shows what the map holds: screens by kind, `missing_modules`, the git HEAD.

Without a `codemap.yml` codemap takes presets by what the build files name (Navigation Compose,
Navigation 3, dagger-android); `codemap config check` says which.

## Keeping it fresh: the wrapper and the build hook

`codemap wrapper` writes files to commit with the project: `codemapw` and `codemapw.cmd` (they
download the pinned release once and check its sha256), `codemap-wrapper.properties` and
`gradle/codemap.gradle`, the build hook. Applied at the end of `settings.gradle`
(`apply from: 'gradle/codemap.gradle'`; in `.kts`, `apply(from = "gradle/codemap.gradle")`), every
build that compiles a variant rebuilds its map, and `init` is no longer needed. A failure is a
warning; `CODEMAP_SKIP=1` skips the hook for one build.

Changing `settings.gradle` changes the project's build: ask the user first.

| File | Role | Edit |
|---|---|---|
| `codemap.yml` | the project's settings: screen bases, navigation calls, preview annotations, `changes.base` | yes, then `codemap config check` |
| `codemapw`, `codemapw.cmd`, `codemap-wrapper.properties`, `gradle/codemap.gradle` | the pinned release and the hook | only by `codemap wrapper` |
| `build/codemap/*.snap`, `codemap.model.json` | generated; keep them out of git | never by hand |

## When codemap.yml needs a change

The map finds screens and navigation only through the base classes and calls the presets and
`codemap.yml` name. A navigation helper or base class they do not name makes screens disappear,
or `nav-path` answer that no way leads there.

| Signal | Key |
|---|---|
| An Activity, Fragment or dialog base class of the project is not listed by `screens` | `screens.activity_bases`, `screens.fragment_bases`, `screens.dialog_bases` |
| A Compose route base class or sealed parent is not listed by `screens --kind route` | `navigation.route_bases`, `navigation.route_interfaces` |
| A nested-graph helper of the project | `navigation.child_bases` |
| A project function that registers destinations (a `screen {}` or `dialog {}` wrapper) | `navigation.register` |
| A project way to open a route (an event class, a navigator method) | `navigation.open` |
| A call wrongly counted as opening (reading a route's arguments, a result) | `navigation.not_opening` |
| A `@Preview` wrapper annotation | `screens.preview_annotations` |
| The naming of screen layouts | `screens.layout_pattern` |
| A push service, a deep-link entry or code that opens screens without a tap (a task queue) | `nav_path.push_markers` |
| The map is of the wrong app (a sample or catalog app next to the product), or another app is wanted | `app` (or `--app` for one run) |
| Routes a DI library other than Dagger, Hilt or Metro registers have no host, or `impact` stops at its generated code | `di.multibinding`, `di.provides`, `di.inject`, `di.generated` |

`register`, `open` and `graph` take `Class.member` globs with dotted class names
(`com.example.ui.navigation.*.screen`, `Outer$Inner`). Lists add up from the presets
(`extends: [android, nav2-compose]`) to the file; a scalar set later wins; `build.class_dirs`,
`build.source_sets` and `changes.base` replace.

1. Reproduce the gap with a query (`screens X --kind all`, `nav-path X --verbose`).
2. Edit `codemap.yml`; `codemap config check` (patterns compile, keys are known);
   `codemap config print` shows the settings after the presets.
3. `codemap build`: the settings changed, so it rebuilds, with no Gradle run.
4. Rerun the query, and compare the screen counts of `codemap build --info` before and after: a
   pattern too wide adds screens or opens nobody meant.

## Upgrading the pinned release

`./codemapw wrapper --version X.Y.Z` rewrites the wrapper files, the hook included.

1. Read the release's entry in `CHANGELOG.md`; note a new `schema_version` of `--json` if scripts
   or CI parse it, and a moved map file (0.19.0: `build/codemap/<app>-<variant>.snap`, was
   `<variant>.snap`) if they read it.
2. Get the user's approval: it changes a build script and the tool CI runs.
3. Run it, then `./codemapw version`, a compile of one module (the hook logs no warning) and
   `./codemapw build --info`.

## Dead-screen audit

`codemap screens --unreachable` lists the screens no manifest entry reaches, with where the way
back ends. For each candidate:

1. `used-by SCREEN --no-di` and `find SCREEN`: no opener in code.
2. grep `*.xml` (an `activity-alias`, nav graphs, `android:name`) and deep-link strings.
3. Check debug source sets and debug-menu modules: a debug screen is expected to be unreachable.
4. Report the list with the evidence for each screen; deleting one is the user's decision.
