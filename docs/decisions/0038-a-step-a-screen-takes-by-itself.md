# 0038. A step a screen takes by itself costs more in nav-path

- Status: accepted
- Date: 2026-12-08

## Context

`nav-path` picks the cheapest way. A step the app takes on its own is as cheap as a tap: a queue of
server tasks the launcher's ViewModel runs when it starts, a wait screen polling a status and
opening the next one. Such a step makes a short way that wins over the flow a user taps through.
`nav_path.push_markers` keeps `nav-path` off it only by the name of a method on the way, one marker
per code path, and a new path (a second queue callback) slips through until someone adds one.

Window transition graphs (GATOR) label each edge by its trigger (a GUI event, a lifecycle method,
something asynchronous) and prefer GUI events; the trigger comes from where the code chain starts.

## Options

- Markers only: a project names each such method in `push_markers`.
- A rule from the code of the step: the screen's constructor makes its ViewModel (its type named in
  the constructor, the way `by viewModels()` and DI delegates do), whose constructor starts a
  callback (a coroutine, a flow collector: a class or method the compiler makes for a lambda) that
  opens the next screen. Such a step costs `nav_path.costs.auto` more.
- Click against effect in Compose: a lambda passed to a button's `onClick` against one in
  `LaunchedEffect`.

## Decision

The rule, on top of the markers. A step whose code (opener last) runs opener `<init>` -> class C ->
C's `<init>` -> ... -> a compiler-made callback -> the screen costs `nav_path.costs.auto` (preset 10)
more; a push step is not charged twice. The callback is required: without it a field the
ViewModel's constructor sets (a destination read later on a tap) made the step look automatic.

Click against effect was left out: it needs operand stack tracking in the class file parser, the
parameter names of library calls and a preset of them, and it is wrong on the projects checked:
`LaunchedEffect` mostly collects the ViewModel's events a click emits (93 of 202 files with
`LaunchedEffect` navigate from it on one project), so charging it charges the ways users take.

What only server data decides (a button the server shows that opens a screen) stays a marker: the
code cannot tell.

## Consequences

- On a large project 26 steps are charged, all automatic (a task queue, two status polls): with no
  new marker 20 of 21 known ways come out right, and 86 ways leave the task queue for the flows users
  take. Three other projects: no change. 5, 10 and 30 gave the same answers.
- A ViewModel that subscribes in its constructor to its own click events and opens a screen from
  that subscription is charged too, though a user taps; none was found on four projects.
- The callback is told by the compiler's names: a class (`VM$1`, `VM$lambda$0`) or a method of the
  ViewModel itself (javac `lambda$new$0`, Kotlin 2 `_init_$lambda$0`, Kotlin 1.x `$lambda-0`), so
  the same source gives the same answer from either compiler; a ViewModel nested in another class
  counts as a top-level one.
- A ViewModel the screen makes by calling its constructor (no class step on the way), or one of a
  base class codemap does not see as a ViewModel, is not charged (docs/limitations.md).
