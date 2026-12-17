# 0043. Without settings, the presets and the variant come from the project

- Status: accepted
- Date: 2026-12-17

## Context

The first run of someone who just heard of codemap has no `codemap.yml`. On Now in Android it gave a
wrong answer twice before any query. The variant defaulted to `debug`, which there is only the
catalog app's: the product app is flavored (`demoDebug`, `prodDebug`), so `screens` found no map.
The presets defaulted to `android` and `nav2-compose`, and the app is on Navigation 3: two screens
of seven. Both are in the project already: the model names the apps and their variants, the build
files name the libraries.

## Decision

- **Variant.** A `codemap.yml` that names none (or none at all) takes it from `codemap.model.json`:
  of the apps, the one with the most project dependencies, as the product has more than a catalog or
  a sample app next to it; of its variants `debug`, else the first by name ending in `Debug`. No
  model, or no app with a debug variant: `debug`, as before. `SnapshotPath` takes the same, so the
  queries find the map `build` wrote.
- **Presets.** Without a `codemap.yml`, `android` and `nav2-compose` as before, plus `dagger-android`
  when a build file (settings, a build script, a version catalog, anything of an included build:
  `util.BuildFiles`) contains `dagger-android`, and `nav3` when one contains `androidx.navigation3`.
  A `codemap.yml` keeps exactly the presets it names.
- `codemap config check` prints both, so the choice is never hidden.

## Consequences

- Now in Android maps `demoDebug` with all its seven screens with no setting. The five projects tried
  with a `codemap.yml` take the same presets and variant as before.
- A file that names no variant now follows the model: a flavored app that had none mapped a `debug`
  that did not exist, a single-variant one still maps `debug`.
- The defaults change when the build files do (a library added or removed): the stale check of a
  map already compares its settings with the current ones and says to rebuild.
- Without a `codemap.yml`, each load of the settings walks the build files once more, the walk the
  model's stale check makes (the tree without `src` and `build`).

## Alternatives considered

- **Every navigation preset on by default.** Nothing to detect, but `nav3`'s rule that adding a typed
  route to a list opens it would open Navigation Compose's typed routes in an app without Navigation 3.
- **Detect the libraries from the compiled classes** (a reference to `NavKey`). Exact, but the
  settings are loaded before the classes are read, and by every query; the stale check would have to
  read them too.
- **The variant from what was compiled last.** Follows the developer, but the answer would change with
  the state of `build/`, not with the project, and the first run before a compile would still guess.
- **Ask in `codemap init` and write a `codemap.yml`.** Explicit, but a file to keep that the person did
  not ask for, and the hook path has no one to ask.
