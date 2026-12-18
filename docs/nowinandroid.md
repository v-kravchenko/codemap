# Try it on Now in Android

[Now in Android](https://github.com/android/nowinandroid) is Google's open sample app: 27 modules,
Hilt, Compose, Navigation 3, two flavors. codemap maps it with no `codemap.yml`. The answers below
are from codemap 0.18.1 on NiA commit `2982e63` (2026-10-20); under each is a `grep` that checks it
against the sources.

## Map it

JDK 17+ and an Android SDK, as NiA itself needs.

```sh
git clone https://github.com/android/nowinandroid && cd nowinandroid
git checkout 2982e63cb691ad49cd009aab43dc206fee6699c2
./gradlew assembleDemoDebug   # codemap reads the classes Gradle compiled
codemap init                  # the project model: modules, the app and its variants
codemap build                 # 817 classes, 7 screens, under a second
```

`codemap config check` tells what it chose without settings: the variant `demoDebug` (the app's
first debug one) and the presets `android` and `nav3` (Navigation 3 is in the version catalog),
decisions/0043.

## The screens

```console
$ codemap screens
Activities (2)
  MainActivity            app
  HiltComponentActivity   ui-test-hilt-manifest

Compose routes (5)
  BookmarksNavKey   feature/bookmarks/api  host MainActivity
  ForYouNavKey      feature/foryou/api     host MainActivity
  InterestsNavKey   feature/interests/api  host MainActivity
  SearchNavKey      feature/search/api     host MainActivity
  TopicNavKey       feature/topic/api      host MainActivity
```

(paths and content left out here). The five `NavKey`s are the app's screens; `HiltComponentActivity`
is the empty activity of Hilt's UI tests, which the debug build merges into its manifest.

## What a change reaches

```console
$ codemap impact UserDataRepository.setNewsResourceViewed
Screens: 4  (route 4)

Compose routes
  BookmarksNavKey  feature/bookmarks/api  host MainActivity
      -> BookmarksViewModel.setNewsResourceViewed() -> BookmarksScreenKt.BookmarksScreen() -> BookmarksEntryProviderKt.bookmarksEntry()
  ForYouNavKey     feature/foryou/api     host MainActivity
      -> ForYouViewModel.setNewsResourceViewed() -> ForYouScreenKt.ForYouScreen() -> ForYouEntryProviderKt.forYouEntry()
  SearchNavKey     feature/search/api     host MainActivity
      -> SearchViewModel.setNewsResourceViewed() -> SearchScreenKt.SearchScreen() -> SearchEntryProviderKt.searchEntry()
  TopicNavKey      feature/topic/api      host MainActivity
      -> TopicViewModel.setNewsResourceViewed() -> TopicScreenKt.TopicScreen() -> TopicEntryProviderKt.topicEntry()
```

`UserDataRepository` is an interface Hilt injects into the ViewModels; codemap follows the calls on
it up to the screens. Check: the ViewModels that call it are these four, Interests' is not one.

```sh
grep -rl --include='*ViewModel.kt' setNewsResourceViewed feature/
```

## How a user gets to a screen

```console
$ codemap nav-path TopicNavKey --verbose
Ways from entry screens, cheapest first:
  [deeplink https://www.nowinandroid.apps.samples.google.com, launcher] MainActivity -> BookmarksNavKey -> TopicNavKey

Opened from (cost, screen -> what it opens: own code, shared code or push handling):
  1   BookmarksNavKey   -> TopicNavKey  [own]
  1   ForYouNavKey      -> TopicNavKey  [own]
  1   InterestsNavKey   -> TopicNavKey  [own]
  1   SearchNavKey      -> TopicNavKey  [own]
  2   MainActivity      -> BookmarksNavKey  [own]
```

(the code of each step left out here). Check: the entry providers that pass `navigateToTopic` are
these four, and Topic's own, a topic opening another.

```sh
grep -rl --include='*EntryProvider.kt' navigateToTopic feature/
```

The four tabs cost the same, and with no settings the tie goes to the first by name. The app starts
on For You, but makes its back stack from the start key in a function of its own, which the `nav3`
preset cannot know. One line in a `codemap.yml` names it (decisions/0045):

```yaml
navigation:
  start: [com.google.samples.apps.nowinandroid.core.navigation.NavigationStateKt.rememberNavigationState]
```

```console
$ codemap build && codemap nav-path TopicNavKey
Cheapest way to TopicNavKey (deeplink https://www.nowinandroid.apps.samples.google.com):
  MainActivity            NiaAppStateKt.rememberNiaAppState
  -> ForYouNavKey         TopicNavKeyKt.navigateToTopic
  -> TopicNavKey
```

## What it does not see

On NiA as on any app, [limitations.md](limitations.md) holds: libraries are not read, so a call
that goes through one ends the way; going back (`popBackStack`) is not modeled; routes registered
only through a DI multibinding have no way to them.
