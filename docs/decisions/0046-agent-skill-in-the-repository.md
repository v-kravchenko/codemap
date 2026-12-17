# 0046. An Agent Skill in the repository, which a project adds itself

- Status: accepted
- Date: 2026-12-17

## Context

An agent working on an Android project answers "what does this change touch" or "who calls this"
with grep and guesses unless it knows codemap is there and which command answers what. Projects
using codemap wrote that down themselves, in a skill of their own: a hundred lines and more each,
kept up by hand as releases add commands and options. Agents read the Agent Skills format
(`SKILL.md`, agentskills.io): Claude Code, Codex, OpenCode, Cursor and others; catalogs list the
skills and the MCP servers of tools.

## Decision

- `skills/codemap/SKILL.md` in this repository: which command answers which question, how to name
  a symbol, when an answer is stale and what to do, how to read the ways and `via`, the limits.
  Setup, settings and upgrading the pinned release are in `references/setup.md`, read on demand.
  Nothing of a particular project: it names `codemap.yml` keys, not a project's bases or calls.
- A project adds it itself (`npx skills add v-kravchenko/codemap`, or a copy), as tools that ship a
  skill do, and adds what its own setup needs. codemap writes nothing into a project's agent
  directories: `init` and `wrapper` leave `.claude/` and `.agents/` alone.
- A change to a command, an option or an answer the skill describes updates the skill with it.

## Consequences

- A project's own skill can start from this one and stay a short list of what differs.
- The skill can be listed in skill catalogs, where agents' users look for tools.
- The skill is one more document to keep in step with the CLI; it is checked by hand.

## Alternatives considered

- **An MCP server (`codemap mcp`) first.** It loads the definitions of all its tools into the
  agent's context at the start, where a skill loads its name and description and the rest when a
  question needs it; an agent already runs a local CLI through its shell, and comparisons on the
  same tasks found the CLI with a skill as reliable and cheaper. An MCP server is left for the
  catalogs that list only MCP.
- **`init` or `wrapper` writing the skill into the project.** It would change a project's agent
  setup unasked, and every agent reads another directory; a project that wants it runs one command.
- **No skill: the `--help` of each command.** An agent does not know to run codemap at all, nor
  that a way through a base class reaches every screen of it.
