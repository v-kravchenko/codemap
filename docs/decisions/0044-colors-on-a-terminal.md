# 0044. Colors on a terminal, by the environment, with no option

- Status: accepted
- Date: 2026-12-17

## Context

The text answers were plain: on a terminal the screens, their modules and the code ways between them
were one gray. A long `impact` was hard to scan, and a recording of it, the README's first picture,
read as a wall of text. Most terminal tools people use next to codemap (ripgrep, fd, bat, gh) color
their answers on a terminal and keep files and pipes plain.

## Decision

- The text answers color what they name: headings bold, screens and the symbols an answer is about
  bold cyan, the changed symbols and a crash's exception bold yellow, modules green, and what explains
  (paths, hosts, locations, the arrows of a code way, the timing line) dim. The 16 base colors only, so the
  terminal's theme keeps them readable on a dark or a light background.
- On only when stdout is a terminal, `NO_COLOR` is unset and `TERM` is not `dumb`; `CLICOLOR_FORCE`
  or `FORCE_COLOR` turn them on elsewhere (`less -R`, a recorder); `NO_COLOR` wins over both. On
  Windows the console is asked for ANSI sequences first, and stays plain when it cannot read them.
- The colors are only on top: with them taken out the text is byte for byte the plain one, which the
  golden tests check for every text answer they keep. `--json` never has them.
- `graph` and `modules --graph` stay plain: their text is Mermaid, read by a renderer, not a person.

## Consequences

- A script reading the text through a pipe sees no change; one running under a pseudo-terminal does,
  and sets `NO_COLOR`.
- A new line of a text answer has to pad before it colors (`util.PaintPad`), or the columns move.

## Alternatives considered

- **A `--color auto|always|never` option**, as ripgrep has. Every command parses it, every help lists
  it, for what the environment already says; the conventions above cover the same cases.
- **A setting in `codemap.yml`.** Colors are the person's terminal, not the project's.
- **A library** (fatih/color, lipgloss). A dependency, for a dozen SGR codes and a terminal check.
