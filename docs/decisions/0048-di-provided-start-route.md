# 0048. What DI fills with a provided route reaches the method providing it

- Status: accepted
- Date: 2026-12-18

## Context

A Navigation 3 app often has DI hand its navigator the start key: `@Provides fun
provideStartDestination(): NavKey = ConversationList`, a `Navigator @Inject constructor(start:
NavKey)` that puts it on its back stack, an Activity with `@Inject lateinit var navigator`. No code
names the key where it is shown: the module's method reads it (build sees that method open the
route), only the generated component calls the method, and the walk stopped at generated glue. On
the Navigation 3 recipes the Hilt app's start route had no way (`nav-path`: unknown), and `impact`
of the method reached no screen. 0047 left this out.

DI picks a binding by its key: the type, and a qualifier when there is one. What it fills is
exactly what carries `@Inject` (a field, a constructor) and the parameters of a provider.

## Decision

- `di.provides` lists the annotations of a method DI calls for what it returns; `di.inject` those
  of what DI fills (a field, a constructor, a class whose constructor DI calls, as Metro's). The
  `android` preset has Dagger's `Provides` and Metro's, `javax.inject`'s, `jakarta.inject`'s and
  Metro's `Inject`.
- Build gives what DI fills with the return type of a provider that opens a route a `call` edge to
  it: an `@Inject` field, a parameter of an `@Inject` constructor, of a provider or of a
  multibinding method. Only a provider of a module one of its apps takes too (by
  `codemap.model.json`), and only when one provider of that type is there: two of one app differ by
  a qualifier codemap does not read.
- Only a provider opening a route: a route object read and handed to no call (build's `opens`
  edge), whatever type it returns (`NavKey`, `Any`, the route's own class).
- The search for who opens a route keeps a hand-written module's method (a `@Module`), not only
  code outside DI; a class only DI makes (every call to its constructor is generated glue) runs
  its constructor where DI hands it over, in the class whose field or constructor takes it.

## Consequences

- On the recipes the Hilt app's start route has its way, `HiltDeepLinkActivity -> HiltModularActivity
  -> ConversationList` through `AppModule.provideStartDestination`, and `impact` of the method its
  Activity. A 78-module production app, Now in Android and the other projects tried answer as
  before: none has such a provider, and the hand-over step changed none of their ways.
- The Metro app's start route is still not opened by its Activity: Metro's generated code
  (`$MetroFactory`) is not known as DI glue, so its `Navigator` is not seen as made only by DI
  (fixed by 0049). `impact` of its method reaches the Activity already.
- A string route (`@Named("start") fun start(): String`) and a type two providers of one app
  return are not matched: qualifiers are not read.
- No new edge kind: `used-by` of the method lists the constructor or field as a `call`, as in 0047.

## Alternatives considered

- **Any field or constructor parameter of the type**, as 0047 matches a `Set<T>`. On the recipes 7
  of the 9 holders of a `NavKey` are no DI's (`NavigationState`, `NavBarItem`, the Koin app's
  navigator): every one would open the start route.
- **Any `@Provides`, not only one returning a route.** `impact` would reach through every value DI
  provides (an HTTP client, a repository), a wide change of answers on every app, for a gap only
  routes showed.
- **The type and the qualifier, as DI's own key.** Exact, and string routes would match, but the
  parser reads neither parameter annotations nor annotation values, and no project tried needs it.
