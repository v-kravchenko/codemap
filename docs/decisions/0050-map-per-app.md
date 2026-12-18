# 0050. A map is of one app, as an APK is

- Status: accepted
- Date: 2026-12-18

## Context

A map held every module of the variant, so in a build with several apps of one variant (a product
and a sample next to it, the Navigation 3 recipes' `app`, `metroapp` and `syntheticbackstackapp`) it
held them all. The map keeps one class of a name, and two apps may have classes of one name: no
APK has two, the dexer refuses them, but two APKs of one build may. On the recipes 15 classes of
`app` were replaced by `metroapp`'s of the same name, with no warning: its `RecipePickerActivity`,
which starts some forty activities, and the shared composables its screens call. 150 of its 161
screens had no way to them.

## Decision

- A map is of one app and one of its variants: the app's modules, its dynamic features, and the
  modules no app takes (a test helper); not the modules only another app takes. 0047 and 0048 match
  within one app for the same reason.
- The app, by its Gradle path: `--app` on `build` and the queries (the path, with or without the
  colon, or the module's directory), else `app` in
  codemap.yml, else the model's main app, the one with the most project dependencies, as the
  variant's default already picked it (0043). Its variant: `--variant`, else codemap.yml's when the
  app is codemap.yml's, else the app's debug one.
- The map is `<app>-<variant>.snap`, as Gradle names the APK `app-debug.apk`: of the whole path
  (`:samples:demo` is `samples-demo-debug.snap`, so two apps named `demo` never share a file), not of
  the directory, which a build may set apart from the name (`:app` in `application/`); `meta.index.app` says
  which app answered, the base map of `changes` and `diff` names its app, and a base map of another
  app is a warning as one of another variant is.
- The build hook rebuilds the map of the app whose classes, or whose dynamic feature's, a task
  compiled; a library's compilation, the maps of the apps' variants that take it, as before.
- Without a model the apps are unknown: the map takes every module, is `<variant>.snap`, and `build`
  warns of classes of one name in two modules, so the loss is never silent.

## Consequences

- On the recipes the map of `app` has its own picker: unreachable screens 150 -> 21 (the rest are
  routes of no picker recipe and the migration activities it does not list); `--app metroapp` gives
  the 9 screens of `metroapp` exactly as before. A 78-module production app, Now in Android, a
  sample and a dagger-android app answer as before.
- Every map moves from `<variant>.snap` to `<app>-<variant>.snap`: a script or CI step that reads
  `build/codemap/debug.snap` by path needs the new name, and the first query after the update asks
  for a build (the hook does it on the next compilation).
- Another app's screens are in its own map only: a question across two apps is two maps.

## Alternatives considered

- **A warning only.** Cheap, but the answers stay wrong, and the class kept is the one of the module
  walked last.
- **A class by module and name.** Both copies in one map, but every edge, the walks and the queries
  key a class by its name; a rewrite of the map for builds of several apps of one variant, and an
  answer mixing two apps no user runs together.
- **The module's directory in the name.** codemap names modules by directory elsewhere, but the
  app is known by its Gradle path, and a build may put `:app` in `application/` and another module
  in `app/`.
- **The project's name alone, as the APK** (`demo-debug.snap`). Exactly the APK's, but two apps
  named `demo` under two parents would share a file.
- **`<variant>.snap` kept for the main app, `<app>-<variant>.snap` for the others.** No move for most
  projects, but two rules for one name, and a map's file says nothing of its app.
