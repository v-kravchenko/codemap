# 0051. A route's host is found through a call to the abstract method its code overrides

- Status: accepted
- Date: 2026-12-18

## Context

The search for a route's host goes up from the code registering it through its callers until a
screen (0047, 0048). A call to an interface's method is not a caller of the class implementing it,
so the search stopped where a feature registers its routes in an implementation: a `Scene` each
feature binds `@IntoSet`, whose `register(scope)` a provider calls over the `Set` it takes
(`scenes.forEach { it.register(this) }`), and that provider behind an interface the screen holds.
On a Navigation 3 app built that way six of its seven screens, every route, had no host. `impact`
already goes through such calls ("call via supertype").

A base Activity also calls its own abstract method on `this`: `abstract fun routes()`, which its
`onCreate` hands to a `NavHost`. The override in a class that is no screen itself (an abstract
Activity of a feature that several Activities extend) had no host but the screens registering the
same graph elsewhere.

## Decision

- From a method, the search goes on to the callers of each abstract method it overrides (an
  interface's, an abstract class's).
- Not of a concrete one: its callers are mostly `super.onCreate()` in other subclasses, which never
  run this override.
- A call from the overriding class or one of its supertypes (a template method on `this`) runs the
  override in the class's own instances only: the screens extending the class host the routes. A
  class no screen extends (a flow a screen holds and calls) goes on to the template's callers.

## Consequences

- On the Navigation 3 app the six routes have its Activity as host. On a 78-module production app
  five routes of one feature gain three hosts, the Activities extending the abstract one that
  registers them. The Navigation 3 recipes, Now in Android and a dagger-android app answer as before.
- The routes of the Navigation 3 app are still unreachable: a scene opens the next one from a
  ViewModel's state a `LaunchedEffect` reads, which the map does not follow.

## Alternatives considered

- **Callers of any overridden method, concrete too.** Every `super.onCreate()` of a base's
  subclasses is a caller of the base's method: on the production app five routes went from three
  hosts to 31.
- **Template calls followed up like any other.** The base's `onCreate` reached every subclass of the
  base as host, the same 31.
- **Impact's walk with receivers and holders** (who holds an instance of the class). Exact for a
  call on another object, but the host search keeps no context per step, and the cheaper rule
  changed no answer that was right.
