# 0049. Generated DI code is known by its generator's marker, not by its name

- Status: accepted
- Date: 2026-12-18

## Context

The walks pass through code a DI library generates (they go on from a class only DI makes to the
code DI hands it to), `used-by` marks it and `find` hides it. codemap knew that code by Dagger's and
Hilt's class names, written in the code: `*_Factory`, `*_MembersInjector`, `Dagger*`,
`*_HiltModules`, `*_Provide*Factory` and others. Two gaps came of it:

- Metro nests its factories in the class they make (`Navigator$MetroFactory`) and names its graph
  `Graph$Impl`: by name none is glue, the walk from a class Metro makes stopped (0048), and `impact`
  walked through the generated graph to the `Application`.
- Dagger names a factory after its method: `@Provides fun cardsDao()` makes
  `DatabaseModule_CardsDaoFactory`, no `_Provide`. On an app with 157 of them `impact` of a DAO
  stopped at its factory, as code making the object: a DAO the screens use reached no screen.

Tools that skip generated code (coverage, static analysis) go by a marker the generator puts on it,
an annotation, not by a naming convention a generator may change. Each generator here leaves one
in the class file: Dagger's `@DaggerGenerated` (since 2.39) and the supertypes of its factories and
members injectors, Hilt's `@OriginatingElement`, `@AggregatedDeps`, `@AggregatedRoot` and `@ComponentTreeDeps` and its
components' `GeneratedComponent` supertype, Metro's
`@MetroImplMarker`, `@MetroContribution` and its `Factory` supertype.

## Decision

- `di.generated` lists the annotations and supertypes that mark a class a DI generator made; the
  `android` preset has Dagger's, Hilt's and Metro's. A class nested in a marked one is generated too.
- A node is DI glue when its own class (a member's owner, not the top-level class) is generated or
  a module (`@Module`, `@InstallIn`, as before): `Navigator$MetroFactory` is glue, `Navigator` is not.
- The names leave the code: no list of class names is kept next to the markers.

## Consequences

- On a 78-module production app, Now in Android, the Navigation 3 recipes, a sample and the
  dagger-android app tried, every class glue by name is glue by marker. Hilt's components
  (`X_HiltComponents$SingletonC`) and `X_ComponentTreeDeps`, which those maps do not hold (Hilt
  compiles them apart, in `hiltJavaCompile`), carry only `GeneratedComponent` and
  `@ComponentTreeDeps`, which the preset lists too. More are: Metro's (24 on the
  recipes), Hilt's `HiltWrapper_*` and `_AssistedFactory_Impl`, and on the dagger-android app 157
  factories of providers not named `provide…`.
- `screens`, `graph` and `nav-path` answer as before on all of them. `impact` of a class DI provides
  through such a factory now reaches its screens (a DAO: 0 -> 11), and on the recipes no longer walks
  through Metro's graph to the `Application` (52 symbols -> 27); the rest leave out the generated
  symbols only.
- Code a generator leaves unmarked is the project's own to codemap: dagger-android's classes for
  `@ContributesAndroidInjector` carry only `@Module` (as before, `find` lists them), and Dagger
  before 2.39 marks only its factories' and injectors' supertypes, not its components.
- Another DI library's generated code needs only its markers in `codemap.yml`, no release.

## Alternatives considered

- **Metro's names next to Dagger's in the code** (`$MetroFactory`, `$MetroContributionTo*`,
  `metro/hints/`). Fewer settings, but `Graph$Impl` cannot be told from a project's own `X$Impl`,
  each library would need a release, and the factories Dagger names after a method stay unknown.
- **Markers for Metro, names kept for Dagger and Hilt.** No change for old Dagger, but two rules
  for one fact, and the factories of providers not named `provide…` stay unknown.
