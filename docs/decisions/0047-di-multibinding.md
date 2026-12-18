# 0047. A field DI fills from a multibinding reaches the methods that add to it

- Status: accepted
- Date: 2026-12-18

## Context

A modular app often lets each feature register its screens in a DI module: a Hilt `@IntoSet` of
Navigation 3 entry installers (the "modular, Hilt" recipe of Navigation 3), an `@IntoMap` of tab
graphs. The Activity reads the `Set` or `Map` DI injects and runs each element. No call goes from
the Activity to the module: only the generated component calls the module's method, and build
stops at generated glue. The routes the module registers had no host, `nav-path` no way through
the Activity, and `impact` stopped at the module. On the Navigation 3 recipes three routes had no
host; on a 78-module production app five tabs had none.

The bytecode has what links them. The module's method carries the annotation (class retention, kept
in the class file) and, in its `Signature`, the type it returns; the field or the constructor
parameter has `Set<T>` or `Map<K, T>` in its own, the wildcards Kotlin adds aside.

## Decision

- `di.multibinding` lists the annotations of a method that adds what it returns to a `Set` or a
  `Map`; the `android` preset has Dagger's (Hilt's too) and Metro's `IntoSet`, `IntoMap` and
  `ElementsIntoSet`. A method returning a `Set` adds its elements too.
- Build gives what DI fills with a `Set<T>` or a `Map<K, T>` (`di.inject`: an `@Inject` field, a
  parameter of an `@Inject` constructor, a field of a class DI makes) a `call` edge to each method
  adding a `T`: the field holds what they return. Not any field of that type (a lambda's capture of
  a `Map<String, Any>`), and not a `T` of `Object`, which Hilt's ViewModel map binds. Only methods of a module one
  of the field's apps takes too (by `codemap.model.json`): two apps of one build have a DI graph
  each. Without a model, every one.
- The search for a route's host goes from such a field to the code reading it, and through a
  hand-written DI module (a `@Module`), not through generated glue: the screen reading the field
  hosts the routes the methods register.

## Consequences

- On the recipes the three routes have their Activity as host, and the three of the Metro app
  next to it theirs, not the Hilt one's (without the app check, both); on the production app the
  five tabs have theirs. Now in Android and the other projects tried answer as before.
- `used-by` of the module's method lists the field as a `call`: no new edge kind, so the `--json`
  shape and every walk stay as they were.
- A constructor parameter's edge comes from the constructor, which only the generated factory
  calls: it serves `impact` and `used-by`, a host is found only through a field a screen reads.
- A start route DI provides with a plain `@Provides` (a `startDestination: NavKey` a navigator
  takes) is still not seen as opening the route (fixed by 0048).
- A value wrapped in `Provider<T>` or `Lazy<T>` (`Map<K, Provider<V>>`) is not matched.

## Alternatives considered

- **A new edge kind, `multibind`.** Exact in `used-by` and `graph --json`, but a new value of the
  `--json` shape and a change to every walk that follows calls, for the same answers.
- **The annotations in the code**, as `diAnnotations` holds `dagger.Module`. Fewer settings, but
  another DI library would need a release; the rule is that a project's differences live in its
  settings.
- **Any module's methods, apps aside.** Simpler, and right for one app, but the recipes' two apps,
  Hilt and Metro, register the same type: each Activity hosted the other's routes.
- **Matching by the element's class only** (`Function1`). Every lambda-typed multibinding would
  reach every field of a lambda `Set`; the whole generic signature tells them apart.
