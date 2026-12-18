# 0052. A screen reached through its code changes no code that only names its type

- Status: accepted
- Date: 2026-12-18

## Context

`impact` goes from a reached method to its class when nothing calls it but the framework (a
callback such as `onUserInteraction`), and from a reached class to the code naming its type: its
instances change, so code holding one may behave differently. For a value class (a ViewModel's
state, a data class) that is right. For an Activity it is not: a base Activity's
`onUserInteraction` ending a timed-out session reached every helper that casts the current
Activity to the base (`currentActivity() as? BaseActivity`) and, through them, every Compose route
of the app, all as `via: direct`, so `--direct` could not tell them from screens running the change.
On a 78-module production app a change to anything the logout cleans up (a key store constant, a
table name, a push status) reached about 850 of its 1,600 screens, a navigator class 844.

## Decision

- A class that is an Activity, a Fragment or a dialog, or a base of them (`screens.*_bases`),
  reached through something else (its code, not the class itself changed), is not passed on to the
  code that only names its type (`TYPE` edges: casts, parameters, fields of its type).
- Its subclasses still inherit the code (`via: base` past `impact.base_subclasses`), and its calls,
  the fields its code writes and the methods called on it carry the change as before.

## Consequences

- On the production app the five widest constants of a sample of 149 go from 843-884 screens to
  314-805, the navigator class from 844 to 318; what is left of the logout's reach is
  `via: base`, which `--direct` leaves out (a session constant: 843 -> 314, 50 of them direct).
  Now in Android, the Navigation 3 apps and their recipes answer as before; on a dagger-android
  app ten answers lose ways through such casts, none a screen.
- A shared resource or constant is still as wide as the code reading it: an icon an error toast
  of every screen shows reaches every screen, and so does a value a screen logger writes.

## Alternatives considered

- Skip the type's users only when the class was reached as a framework callback: the reason a class
  is reached is its first parent's, so the same class reached first through its constructor kept
  the leak, and an entity class reached through a callback of its own lost real readers.
- Mark such ways `via: base` instead of cutting them: the screens are not reached through the base
  at all, only through code holding a reference to it; listing them would keep the noise.
