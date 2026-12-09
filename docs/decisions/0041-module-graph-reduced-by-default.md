# 0041. The module graph is drawn reduced; every declared dependency is asked for

- Status: accepted
- Date: 2026-12-09

## Context

0040 drew every declared dependency by default and left the transitive reduction to `--reduce`. On
the first real project tried, `modules --graph` drew 400 of 614 arrows and the picture was a mesh no
one could read: a convention plugin adds the same seven common modules to every feature module, so
most arrows repeat what a longer way already shows. The first thing the reader asked was whether the
picture was true, not what it said. The reduced graph (220 arrows) showed the layers, and a layering
question the full one hid.

## Decision

The flowchart leaves out the dependencies another way leads to too (`implied`) and says how many in a
`%%` line naming `--all-edges`, which draws them. The JSON is unchanged: every declared edge, with
`implied`. The picture is for reading the structure; the JSON, for a script or a check, has the
build's every declaration.

## Consequences

- A whole project's graph reads without an option; a module's own declarations are in the JSON, or
  in the flowchart with `--all-edges`.
- An arrow missing from the picture is not a dependency missing from the build: the `%%` line says
  so, and a reader checking one module's declarations reads its JSON edges.
- `--reduce` (0040) is gone before any release had it.

## Alternatives considered

- **Every edge by default (0040)**: faithful to the declarations, but the default answer on a large
  project is a cut, unreadable picture.
- **Reduce only when the edges pass `graph.max_edges`**: the same command would draw a different kind
  of picture as a project grows past a number, and a reader could not tell which one they have.
