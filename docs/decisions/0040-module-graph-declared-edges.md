# 0040. The module graph draws every declared dependency; the reduction is asked for

- Status: superseded by 0041
- Date: 2026-12-08

## Context

`modules --graph` draws the dependencies between the modules of the Gradle model (0039). A project's
graph is dense: one of 82 modules declares 614 dependencies between them, past the 400 arrows
`graph.max_edges` lets Mermaid draw, and most are implied by another way (`app` depends on `domain`
and on features that do). Left as they are, the flowchart is cut and unreadable; reduced, it is 220
arrows and shows the layers.

## Decision

The graph has every declared dependency, as `graph` without a screen has every way: a reader asking
whether a module declares another gets the build's answer. `--reduce` leaves out of the flowchart
those another way of two or more dependencies implies (the transitive reduction); the JSON keeps
every edge and marks those with `implied`. A cut flowchart says so and names `--reduce`.

## Consequences

- A large project's whole graph needs `--reduce`, or a module named, to be drawn whole.
- `implied` follows code: a way through a test dependency counts only as its first step, the tests'
  dependencies of a module being on no one else's classpath.
- An implied dependency a module declares anyway (`implementation` of what an `api` dependency
  brings) is visible in the JSON, the place a check of the layers reads.

## Alternatives considered

- **The reduction by default**: readable at once, but a declared dependency vanishes from the
  picture of the build; a reader removing one that looks unused from the graph is misled.
- **Only the dependencies of the modules named, one level**: small, but not the map of the project
  that was asked for; `--depth 1` gives it.
- **Layer rules in the config (a feature never depends on another)**: a check, not a picture; a
  later option over the same edges.
