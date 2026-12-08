# 0039. The modules a change reaches: by the Gradle model, not the code map

- Status: accepted
- Date: 2026-12-08

## Context

A merge request's CI that tests, lints or builds every module wastes most of its time; the modules a
change can break are the changed ones and those depending on them. The model of `codemap init` and
the build hook has the declared project dependencies of each variant's compile and runtime
classpaths (0024), and no query read them. A helper module used only by tests (`testImplementation`)
was in no classpath of the model, so a change to it reached no module.

## Decision

A command of its own, `modules`, reads `codemap.model.json`, not the map: the change by git, a diff or
a list of files as in `changes`, each file to the module whose directory holds it, then the modules
depending on those. Code goes up by compile and runtime dependencies, step after step; the model
gets the dependencies of each module's unit and instrumented tests (`test_deps`), which reach only
the tests of the module declaring them; a change to tests alone reaches only its module; a
build-wide file (settings, a build script outside the modules, a version catalog, an included
build) reaches all. A model older than the build files is a warning, an error with `--strict`.

## Consequences

- It answers before anything is compiled and for every module of the variant, compiled or not:
  a CI job can choose what to build from it.
- `meta` has `model` in place of `index`; `error.kind` gets `model` (schema 5.2.0).
- The hook's copy of the script must be rewritten (`codemap wrapper`) for `test_deps`; until then a
  warning, and test-only users are left out.
- Declared dependencies only: a module whose code does not use the changed one is still affected
  (Gradle rebuilds it too), and a dependency a plugin adds outside the classpath configurations is
  not seen.

## Alternatives considered

- **In `changes`**: it needs the map, so the classes compiled, and its `modules` field already counts
  the affected symbols per module; a merge request that changes no code (a build file, a resource
  outside the map) would be answered by a command about screens.
- **The graph in the map's columns**: the answer would wait for a compile and miss every module not
  compiled (a test helper, a module of another variant only), and be as old as the map while the
  model is rewritten on each configuration.
- **The modules whose code uses the changed symbols** (the map's edges): narrower, but a change of a
  module's ABI or resources reaches a dependent that calls nothing changed, and Gradle rebuilds it
  anyway; a later option on top of this, not instead.
