# 0042. The model is gathered project by project, so the hook works under Isolated Projects

- Status: accepted
- Date: 2026-12-17

## Context

Gradle's Isolated Projects (`org.gradle.isolated-projects=true`, before Gradle 9.7
`org.gradle.unsafe.isolated-projects`) let a project read only its own state, so projects can
configure in parallel. A large build turns them on for speed: Now in Android does. The model script reached every project from one place, `gradle.allprojects { }`, then read
each project's tasks and configurations from `projectsEvaluated` through `rootProject.project(path)`.
Under Isolated Projects both are errors, so `codemap init` failed at once, and the hook (0018), applied
in the project's settings, failed the project's own build. `init` also runs with
`--no-configuration-cache`, which Gradle refuses while Isolated Projects are on.

## Decision

Each project describes itself; a shared build service gathers the descriptions:

- `gradle.lifecycle.beforeProject` (Gradle 8.8+, allowed under Isolated Projects) attaches the probe
  to each project; on an older Gradle, `gradle.allprojects` does, with the same code.
- The probe writes the project's module into the `codemapModel` build service: its type when its
  plugin is applied, its variants from the Variant API, then its classes, compile tasks, declared
  project dependencies and source directories from its own tasks, configurations and source sets.
- That last part runs after every plugin's `afterEvaluate`: the Android plugin makes the variants
  and their tasks in one, a code generator adds its source directories in one. The probe registers
  an `afterEvaluate` after each plugin is applied; only the last registered one acts, and it
  registers one more, which Gradle runs after all those registered so far, the build script's own
  `afterEvaluate { }` blocks included. `gradle.lifecycle.afterProject` runs before all of them, too
  early. A plugin applied after the evaluation describes at once.
- `projectsEvaluated` only reads the service: the variants, the JSON, the hook's tasks. The root
  directory is the one a project reports, not read from the root project.

`init` keeps its one run with Isolated Projects off and no configuration cache: a run that stored a
cache entry would leave one behind each time (the script's path and `-Pcodemap.out` change each run),
and a run that hit one would write no model.

## Consequences

- The hook works in a build with Isolated Projects and the configuration cache on (checked on Now
  in Android: a cold build, a cache hit, a library's compile rebuilding the app's map).
- The model is the same as before on the projects tried without Isolated Projects (84, 35, 6 and 1
  modules), on Now in Android with them, and through the pre-8.8 path forced on one. It differs on a
  project whose `projectsEvaluated` hook changes a module: the old script described after it, this
  one before (docs/limitations.md).
- The build service is a channel between projects Gradle does not check. If Gradle comes to reuse an
  unchanged project's configuration under Isolated Projects, that project would not describe itself;
  the script would then need the per-project form a settings plugin has (0018).
- A project picks the new script up with `codemap wrapper`; the old one in `gradle/` still fails under
  Isolated Projects.
- `TestGradleScript` runs the script under Gradle on a copy of the fixture with a JVM module, as init
  and as the hook under Isolated Projects and from the cache; it needs Gradle and the Android SDK, so
  only with `CODEMAP_GRADLE_TEST` set (AGENTS.md).

## Alternatives considered

- **Turn Isolated Projects off for codemap's runs only.** Works for `init`, which is codemap's own
  command line; the hook runs inside the developer's build, where codemap cannot turn them off.
- **Read the projects lazily from `projectsEvaluated`** through references kept from each project's
  `beforeProject`. Gradle may not report it, but it is the cross-project access Isolated Projects
  forbid, on state another thread may still be configuring.
- **A Gradle plugin on the Plugin Portal (0018).** Still the right final form, but a Kotlin
  codebase and publishing to keep; the probe here is what such a plugin would do per project.
- **The Gradle Tooling API**, as the IDEs fetch their model. Needs a JVM client next to a Go binary.
