# Roadmap

Open requirements and ideas, prioritized. Once this repo is on GitHub, these items move to
GitHub Issues and this file becomes a pointer to the issue tracker instead of the backlog
itself.

## Next

## Later

- **A narrower impact for a widely-implemented, non-generic base contract** (many classes
  implement the same interface/base class, and the true caller only reaches one concrete
  implementation per call site through a DI binding that isn't expressed as a Java generic).
  The generic-DI narrowing already handles the `Base<VM>`-style case; this is the same idea
  for a plain (non-generic) shared contract with many implementations bound through DI, which
  today still fans out to every implementation.
- **A narrower impact for a call that only reaches one instance through a framework
  singleton** (e.g. `Application.getInstance()` read from a base class's lifecycle callback) —
  today it fans out to every screen reachable from that lifecycle callback, which is correct
  but maximally unhelpful.
- **Metro's generated code as DI glue.** `diGlue` knows Dagger's and Hilt's names, not Metro's
  (`$MetroFactory`, `MetroGraph`): a Metro-made class is not seen as made only by DI, so a start
  route a Metro `@Provides` returns opens nothing in `nav-path` (decisions/0048), and `impact`
  walks through the generated graph to the `Application`.
- **String routes kept in a variable, rebuilt beyond a simple template, or passed as `Any`.**
  Only a literal constant or a straightforward string template right before a
  register/open call resolves today; broadening this needs real data-flow tracking, not just
  a wider regex.
- **Classpath of library dependencies.** Needed before a call into a library's internals can be
  answered; `codemap init`'s Gradle model has the declared project dependencies of each variant
  (0024, read by `modules`, 0039), not yet the resolved classpath.
- **`modules` narrowed by the code**: a dependent whose code uses nothing the change touched (by the
  map's edges) left out of what to test. Unsafe for a change of ABI or resources, so an option on
  top of the declared graph, never in its place.
- **Layer rules over the module graph** (a feature module never depends on another, a domain
  module on no data one), checked in CI from `modules --graph --json`'s edges: the rules would be
  the project's, in `codemap.yml`, so a check needs a schema for them first (0040).
- **Split `internal/query` into sub-packages** (one per command: impact, nav-path, graph,
  changes): it's ~11,000 lines all on one `*Graph` type, a file per command since the split of
  cli.go and nav.go; packages would mean exporting the `Graph` helpers the commands share (238 methods on `*Graph` in all) —
  tech debt, not a feature.
- **Less memory in `build`.** A 34,000-class project builds in 2.9s at 1.3 GB peak RSS for an
  86 MB map (2.7 GB before: shared names, 88-byte `classfile.Ref`, the parsed classes released
  after the build, Go's default `GOGC` instead of 400). The live peak, ~540 MB while the edges are
  made, is now the builder's own maps (~170 MB, sized for the nodes and edges they get) and the
  references of method code (~120 MB, three strings each); next would be references holding indexes
  into a table of names instead of strings, a change through all of `internal/build`.
- **Move config off package-level globals** (`internal/config`'s `applyConfig`-set package
  vars) to a value threaded through `Graph`/`Builder` — needed before two configs (two
  variants, or two projects) could ever be loaded in one process; not needed for anything on
  Next/Later today, so it's a Later-priority cleanup.

## Ideas

- **MCP wrapper over the stable CLI.** Expose `used-by`/`impact`/`nav-path`/`graph`/`changes`
  as MCP tools for an AI agent, as a thin adapter over the existing `--json` contract — no
  changes to the CLI itself, which is exactly the point of keeping the JSON contract stable.
- **A dependency-free NDJSON export of the map.** The binary snapshot is only readable by the
  CLI's own code today; an NDJSON export of nodes/edges would let someone run ad-hoc queries
  with something like DuckDB without needing a SQLite export (removed earlier) or a new CLI
  flag for every new question.
- **CI index cache keyed by commit SHA.** A merge request in CI currently rebuilds the map from
  scratch; caching the built map by the commit it was built from would make incremental CI runs
  (base already built, only head changes) much cheaper.

## Out of scope

- **What an integration does with the answers**: a merge request comment, labels, zones of
  packages with owning teams and a CI gate on them. These read the stable `--json` and know the
  team and its CI; codemap answers about the code and stays free of both.
