package query

// modules: the modules a change reaches through the declared project dependencies of the Gradle
// model (codemap.model.json), not through the code map: it answers before anything is compiled, for
// every module of the variant, compiled or not (docs/decisions/0039).

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/project"
	"github.com/v-kravchenko/codemap/internal/util"
)

// modNode: a module of the variant; deps are Gradle paths of other modules of the model.
type modNode struct {
	dir, path, typ             string
	compile, runtime, testDeps []string
}

// modChange: the files of a change in one module; tests: all of them are of its tests.
type modChange struct {
	files []string
	tests bool
}

// modReach: how a module is affected: kind is changed, build, compile, runtime or test; via the
// modules from a changed one up to it, not itself; tests: only its tests are.
type modReach struct {
	kind  string
	depth int
	via   []string
	tests bool
}

func Modules(args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			code = failed("modules", args, r)
		}
	}()
	o := parseOpts("modules", args)
	if o.diff != "" && o.files != "" {
		panic(util.UserError("--diff and --files cannot be combined"))
	}
	// changes reads old values at --base and checks a diff against --head; modules needs only the paths
	if (o.base != "" || o.head != "") && (o.diff != "" || o.files != "") {
		panic(util.UserError("arguments --base and --head: not with --diff or --files"))
	}
	if o.graph && (o.base != "" || o.head != "" || o.diff != "" || o.files != "") {
		panic(util.UserError("argument --graph: not with --base, --head, --diff or --files"))
	}
	if !o.graph {
		for _, f := range []struct {
			flag string
			set  bool
		}{{"in", o.in}, {"depth", o.depth >= 0}, {"tests", o.tests}, {"all-edges", o.allEdges}, {"direction", o.direction != ""}} {
			if f.set {
				panic(util.UserError("argument --" + f.flag + ": only with --graph"))
			}
		}
	}
	if o.graph && len(o.pos) == 0 && (o.in || o.depth >= 0) { // the whole graph has nothing to walk from
		panic(util.UserError("arguments --in and --depth: only with MODULE"))
	}
	if len(o.pos) > 0 && !o.graph && (o.base != "" || o.head != "" || o.diff != "" || o.files != "") {
		panic(util.UserError("argument MODULE: not with --base, --head, --diff or --files"))
	}
	checkRef("--base", o.base)
	checkRef("--head", o.head)
	root := util.FindRoot()
	c, err := config.LoadConfig(root)
	if err != nil {
		panic(util.UserError(err.Error()))
	}
	config.ApplyConfig(c)
	variant := cmp.Or(o.variant, c.Variant, "debug")
	if err := config.CheckVariant(variant); err != nil {
		panic(util.UserError(err.Error()))
	}
	m, err := project.LoadModel(root)
	if os.IsNotExist(err) {
		panic(queryErr("model", "No codemap.model.json: run `codemap init` (or a Gradle build with the hook of `codemap wrapper`)."))
	} else if err != nil {
		panic(queryErr("model", err.Error()))
	}
	if !slices.Contains(m.Variants, variant) {
		panic(queryErr("model", fmt.Sprintf("No variant %q in codemap.model.json (variants: %s).", variant, strings.Join(m.Variants, ", "))))
	}
	var warnings []string
	stale := project.ModelStale(root, m)
	if stale {
		msg := "the build files changed since codemap.model.json was written: the dependencies may not be the build's; run `codemap init`"
		if o.strict {
			fmt.Fprintln(os.Stderr, "error: "+msg)
			return exitStale
		}
		warnings = append(warnings, msg)
	}
	nodes, noTests, without := modNodes(m, variant)
	if len(without) > 0 {
		warnings = append(warnings, fmt.Sprintf("modules with no variant of %s, left out (their files are in no module): %s",
			variant, strings.Join(without, ", ")))
	}
	if noTests && (!o.graph || o.tests) {
		warnings = append(warnings, "codemap.model.json has no dependencies of the tests (written by an older script): "+
			"a module whose tests alone use a changed one is left out; run `codemap init`, or `codemap wrapper` for the hook")
	}
	if o.graph {
		return modulesGraph(o, m, variant, stale, nodes, warnings)
	}

	g := &Graph{root: root} // the helpers of changes for git and the inputs, no map
	changed := map[string]*modChange{}
	var buildFiles []string
	var nc []notCovered
	if len(o.pos) > 0 {
		g.refs = obj{{"input", "modules"}, {"base", nil}, {"head", nil}}
		for _, a := range o.pos {
			n := modNamed(nodes, a)
			if n == nil {
				panic(queryError{kind: "not_found", reason: "no_module", msg: fmt.Sprintf("No module %s of the %s variant in codemap.model.json", a, variant)})
			}
			changed[n.dir] = &modChange{files: []string{}}
		}
	} else {
		for _, p := range g.changedPaths(o) {
			n, wide := modOwning(nodes, p), false
			if n == nil {
				if wide = project.BuildWide(root, p); !wide {
					n = modNamed(nodes, "") // the root project's module, if it is one, holds the rest
				}
			}
			switch {
			case wide:
				buildFiles = append(buildFiles, p)
			case n == nil:
				nc = append(nc, notCovered{p, "no_module"})
			default:
				ch := changed[n.dir]
				if ch == nil {
					ch = &modChange{tests: true}
					changed[n.dir] = ch
				}
				ch.files = append(ch.files, p)
				rel := p
				if n.dir != "" {
					rel = strings.TrimPrefix(p, n.dir+"/")
				}
				ch.tests = ch.tests && testSource(rel)
			}
		}
	}
	reach := modReachOf(nodes, changed, len(buildFiles) > 0)

	byDir := map[string]*modNode{}
	for _, n := range nodes {
		byDir[n.dir] = n
	}
	order := util.SortedKeys(reach)
	slices.SortStableFunc(order, func(a, b string) int { return reach[a].depth - reach[b].depth })
	if o.json {
		chJSON := []any{}
		for _, d := range util.SortedKeys(changed) {
			n, ch := byDir[d], changed[d]
			chJSON = append(chJSON, obj{{"module", d}, {"path", n.path}, {"type", n.typ}, {"files", strs(ch.files)}, {"tests_only", ch.tests}})
		}
		affected := []any{}
		for _, d := range order {
			n, r := byDir[d], reach[d]
			affected = append(affected, obj{{"module", d}, {"path", n.path}, {"type", n.typ}, {"kind", r.kind},
				{"depth", r.depth}, {"via", strs(r.via)}, {"tests_only", r.tests}})
		}
		ncJSON := []any{}
		for _, x := range nc {
			ncJSON = append(ncJSON, obj{{"path", x.path}, {"reason", x.reason}})
		}
		printModulesJSON(m, variant, stale, g.refs, obj{{"changed", chJSON}, {"affected", affected},
			{"build_files", strs(buildFiles)}, {"not_covered", ncJSON}, {"warnings", strs(warnings)}})
		return exitOK
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning: "+w)
	}
	b := bufio.NewWriter(os.Stdout)
	defer b.Flush()
	fmt.Fprintf(b, "Changed modules: %d\n", len(changed))
	for _, d := range util.SortedKeys(changed) {
		ch := changed[d]
		note := ""
		if len(ch.files) > 0 {
			note = fmt.Sprintf("%d files", len(ch.files))
			if len(ch.files) == 1 {
				note = "1 file"
			}
		}
		if ch.tests && len(ch.files) > 0 {
			note += ", tests only"
		}
		fmt.Fprintln(b, strings.TrimRight(fmt.Sprintf("  %-40s %s", modLabel(byDir[d]), note), " "))
	}
	if len(buildFiles) > 0 {
		fmt.Fprintf(b, "Build files changed, every module is affected: %s\n", strings.Join(buildFiles, ", "))
	}
	fmt.Fprintf(b, "Affected modules: %d\n", len(reach))
	for _, d := range order {
		r := reach[d]
		line := r.kind
		for i := len(r.via) - 1; i >= 0; i-- {
			line += " <- " + modLabel(byDir[r.via[i]])
		}
		if r.tests && r.kind != "changed" {
			line += " (tests only)"
		}
		fmt.Fprintf(b, "  %-40s %s\n", modLabel(byDir[d]), line)
	}
	if len(nc) > 0 {
		var paths []string
		for _, x := range nc {
			paths = append(paths, x.path)
		}
		fmt.Fprintf(b, "Not in a module: %s\n", strings.Join(paths, ", "))
	}
	return exitOK
}

// modNodes: the modules of the variant, each by the variant of its own the app's variant takes (modVariant);
// noTests when the model was written by a script before the tests' dependencies; without: the
// modules a module of the variant depends on that have none of it, by Gradle path.
func modNodes(m *project.ProjectModel, variant string) ([]*modNode, bool, []string) {
	var out []*modNode
	noTests := false
	in, wanted := map[string]bool{}, map[string]bool{}
	for _, mm := range m.Modules {
		v, ok := modVariant(mm, variant)
		if !ok {
			continue
		}
		in[mm.Path] = true
		for _, d := range slices.Concat(v.CompileDeps, v.RuntimeDeps, v.TestDeps) {
			wanted[d] = true
		}
		if v.CompileDeps == nil || v.RuntimeDeps == nil {
			panic(queryErr("model", "codemap.model.json has no dependencies of the modules (written by an older script): run `codemap init`, or `codemap wrapper` for the hook."))
		}
		noTests = noTests || v.TestDeps == nil
		out = append(out, &modNode{dir: mm.Dir, path: mm.Path, typ: mm.Type, compile: v.CompileDeps, runtime: v.RuntimeDeps, testDeps: v.TestDeps})
	}
	slices.SortFunc(out, func(a, b *modNode) int { return strings.Compare(a.dir, b.dir) })
	var without []string
	for _, mm := range m.Modules {
		if wanted[mm.Path] && !in[mm.Path] {
			without = append(without, mm.Path)
		}
	}
	slices.Sort(without)
	return out, noTests, without
}

// modVariant: the variant of a module an app's variant uses, as Android Gradle plugin matches them:
// the same name, else the longest of its own the name ends with (a library with no flavors gives its
// debug to freeDebug), else for a JVM module its one, main.
func modVariant(mm project.ModelModule, variant string) (project.ModelVariant, bool) {
	if v, ok := mm.Variants[variant]; ok {
		return v, true
	}
	best := ""
	for name := range mm.Variants {
		if len(name) > len(best) && strings.HasSuffix(strings.ToLower(variant), strings.ToLower(name)) {
			best = name
		}
	}
	if best == "" && mm.Type == "jvm" {
		best = "main"
	}
	v, ok := mm.Variants[best]
	return v, ok
}

// modLabel: a module as text shows it, by its directory; the root project's by its path, ":".
func modLabel(n *modNode) string {
	return cmp.Or(n.dir, n.path)
}

// modNamed: the module of a directory (feature/cart) or a Gradle path (:feature:cart).
func modNamed(nodes []*modNode, name string) *modNode {
	for _, n := range nodes {
		if name == n.path || strings.Trim(name, "/") == n.dir {
			return n
		}
	}
	return nil
}

// modOwning: the module whose directory holds the file, the innermost; nil for a file outside them
// all, which the root project's module (dir ""), if it is one, holds unless it is build-wide.
func modOwning(nodes []*modNode, path string) *modNode {
	var own *modNode
	for _, n := range nodes {
		if n.dir != "" && strings.HasPrefix(path, n.dir+"/") && (own == nil || len(n.dir) > len(own.dir)) {
			own = n
		}
	}
	return own
}

// testSource: a path within a module in a source set of its tests (src/test, src/androidTestDebug);
// testFixtures are code other modules' tests use, as main code.
func testSource(rel string) bool {
	set, ok := strings.CutPrefix(rel, "src/")
	return ok && (strings.HasPrefix(set, "androidTest") || strings.HasPrefix(set, "test") && !strings.HasPrefix(set, "testFixtures"))
}

// modReachOf: the changed modules and every one depending on them, by the fewest steps; on a tie
// a way of compile dependencies alone first, then the first directory. A module's own code reaches
// its dependents through compile and runtime dependencies, step after step: the way is compile when
// all its steps are, else runtime (the module's compile classpath does not have the change). A test
// dependency reaches only the tests of the module declaring it, and a change to tests alone only the
// module itself. all: a build-wide file changed, every module is affected.
func modReachOf(nodes []*modNode, changed map[string]*modChange, all bool) map[string]modReach {
	// users: path -> the modules depending on it, by directory, with the kind of the dependency
	type user struct {
		n    *modNode
		kind string
	}
	users, testUsers := map[string][]user{}, map[string][]*modNode{}
	for _, n := range nodes {
		for _, d := range n.compile {
			users[d] = append(users[d], user{n, "compile"})
		}
		for _, d := range n.runtime {
			if !slices.Contains(n.compile, d) {
				users[d] = append(users[d], user{n, "runtime"})
			}
		}
		for _, d := range n.testDeps {
			if !slices.Contains(n.compile, d) && !slices.Contains(n.runtime, d) {
				testUsers[d] = append(testUsers[d], n)
			}
		}
	}
	reach := map[string]modReach{}
	var level []*modNode
	for _, n := range nodes { // in directory order: a tie goes to the first
		if ch := changed[n.dir]; ch != nil {
			reach[n.dir] = modReach{kind: "changed", via: []string{}, tests: ch.tests}
			if !ch.tests {
				level = append(level, n)
			}
		}
	}
	var byCode []*modNode // reached by code, level by level
	for len(level) > 0 {
		byCode = append(byCode, level...)
		next, at := map[string]modReach{}, map[string]*modNode{}
		for _, x := range level {
			rx := reach[x.dir]
			via := append(slices.Clone(rx.via), x.dir)
			for _, u := range users[x.path] {
				if r, ok := reach[u.n.dir]; ok && !r.tests { // a module changed in its tests alone goes on by code
					continue
				}
				kind := "runtime"
				if u.kind == "compile" && (rx.kind == "changed" || rx.kind == "compile") {
					kind = "compile"
				}
				if c, ok := next[u.n.dir]; !ok || c.kind == "runtime" && kind == "compile" {
					next[u.n.dir], at[u.n.dir] = modReach{kind: kind, depth: rx.depth + 1, via: via}, u.n
				}
			}
		}
		level = nil
		for _, d := range util.SortedKeys(next) {
			reach[d] = next[d]
			level = append(level, at[d])
		}
	}
	for _, x := range byCode {
		via := append(slices.Clone(reach[x.dir].via), x.dir)
		for _, u := range testUsers[x.path] {
			if _, ok := reach[u.dir]; !ok {
				reach[u.dir] = modReach{kind: "test", depth: reach[x.dir].depth + 1, via: via, tests: true}
			}
		}
	}
	if all {
		for _, n := range nodes {
			if r, ok := reach[n.dir]; !ok || r.tests {
				reach[n.dir] = modReach{kind: "build", via: []string{}}
			}
		}
	}
	return reach
}

// changedPaths: the files of the change as changes reads it (git against the base, --diff or
// --files), old paths of moved ones too, sorted; sets g.refs.
func (g *Graph) changedPaths(o opts) []string {
	set := map[string]bool{}
	add := func(d diffInput) {
		for p := range d.lines {
			set[p] = true
		}
		for p := range d.deleted {
			set[p] = true
		}
		for _, p := range d.moved {
			set[p] = true
		}
	}
	head := ""
	if o.head != "" {
		head = strings.TrimSpace(g.git("rev-parse", o.head))
	}
	headRef := cmp.Or(head, "WORKTREE")
	switch {
	case o.diff != "":
		add(g.parseDiff(readInput(o.diff)))
		g.refs = obj{{"input", "diff"}, {"base", nil}, {"head", headRef}}
	case o.files != "":
		for p := range g.parseFileList(readInput(o.files)) {
			set[p] = true
		}
		g.refs = obj{{"input", "files"}, {"base", nil}, {"head", headRef}}
	default:
		ref := ""
		if o.base != "" {
			ref = g.mergeBase(o.base, head)
		} else {
			ref = g.defaultBase(head)
		}
		base := strings.TrimSpace(g.git("rev-parse", ref))
		args := []string{"diff", "-M", "-U0", base}
		if head != "" {
			args = append(args, head)
		}
		add(g.parseDiff(g.git(append(args, "--")...)))
		if head == "" {
			for _, f := range splitLines(g.git("ls-files", "--others", "--exclude-standard")) {
				set[f] = true
			}
		}
		g.refs = obj{{"input", "git"}, {"base", base}, {"head", headRef}}
	}
	return util.SortedKeys(set)
}

// printModulesJSON: the envelope of the other commands, with the model in place of the map's index.
func printModulesJSON(m *project.ProjectModel, variant string, stale bool, refs any, result obj) {
	duration := float64(time.Since(started).Milliseconds()/10) / 100
	data := obj{
		{"schema_version", schemaVersion},
		{"command", "modules"},
		{"meta", obj{
			{"tool_version", ToolVersion},
			{"model", obj{{"variant", variant}, {"gradle", m.Generated.Gradle}, {"inputs_sha1", m.Generated.InputsSha1}, {"stale", stale}}},
			{"refs", refs},
			{"run", obj{{"started_at", started.UTC().Format("2006-01-02T15:04:05Z")}, {"duration_s", duration}}},
		}},
	}
	b := bufio.NewWriter(os.Stdout)
	writeJSON(b, append(data, result...), 0)
	b.WriteString("\n")
	b.Flush()
}

// modEdge: a declared dependency of from on to; kind compile, runtime (runtime only) or test (of
// its tests only); implied: another way through the graph leads there too.
type modEdge struct {
	from, to *modNode
	kind     string
	implied  bool
}

// modulesGraph: the declared dependencies between the modules as a flowchart: every module, or the
// MODULEs and what they depend on (--in: what depends on them), up to --depth. The flowchart leaves out
// the edges another way implies, the transitive reduction a large project's graph needs to be read at
// all, and says how many (--all-edges draws them); the JSON has every declared edge (docs/decisions/0041).
func modulesGraph(o opts, m *project.ProjectModel, variant string, stale bool, nodes []*modNode, warnings []string) int {
	byPath := map[string]*modNode{}
	for _, n := range nodes {
		byPath[n.path] = n
	}
	var edges []*modEdge
	out, in := map[*modNode][]*modEdge{}, map[*modNode][]*modEdge{}
	for _, n := range nodes {
		seen := map[string]bool{}
		add := func(deps []string, kind string) {
			for _, d := range deps {
				if to := byPath[d]; to != nil && !seen[d] {
					seen[d] = true
					e := &modEdge{from: n, to: to, kind: kind}
					edges = append(edges, e)
					out[n], in[to] = append(out[n], e), append(in[to], e)
				}
			}
		}
		add(n.compile, "compile")
		add(n.runtime, "runtime")
		if o.tests {
			add(n.testDeps, "test")
		}
	}
	var roots []*modNode
	for _, a := range o.pos {
		n := modNamed(nodes, a)
		if n == nil {
			panic(queryError{kind: "not_found", reason: "no_module", msg: fmt.Sprintf("No module %s of the %s variant in codemap.model.json", a, variant)})
		}
		if !slices.Contains(roots, n) {
			roots = append(roots, n)
		}
	}
	walk, keep := "all", map[*modNode]bool{}
	if len(roots) == 0 {
		for _, n := range nodes {
			keep[n] = true
		}
	} else {
		// a test dependency is on its module's test classpath alone: out, taken from a root only; in,
		// the last step, the module whose tests depend leading nowhere further up
		walk = "out"
		depth := map[*modNode]int{}
		next := func(n *modNode) []*modNode {
			var ns []*modNode
			for _, e := range out[n] {
				if e.kind != "test" || depth[n] == 0 {
					ns = append(ns, e.to)
				}
			}
			return ns
		}
		if o.in {
			walk = "in"
			next = func(n *modNode) []*modNode {
				var ns []*modNode
				for _, e := range in[n] {
					if e.kind != "test" {
						ns = append(ns, e.from)
					}
				}
				return ns
			}
		}
		level := roots
		for _, r := range roots {
			keep[r] = true
		}
		within := func(d int) bool { return o.depth < 0 || d <= o.depth }
		for step := 1; len(level) > 0 && within(step); step++ {
			var nxt []*modNode
			for _, n := range level {
				for _, x := range next(n) {
					if !keep[x] {
						keep[x], depth[x] = true, step
						nxt = append(nxt, x)
					}
				}
			}
			level = nxt
		}
		if o.in {
			var tested []*modNode // added after the loop: keep holds the modules reached by code
			for _, n := range nodes {
				if keep[n] && within(depth[n]+1) {
					for _, e := range in[n] {
						if e.kind == "test" && !keep[e.from] {
							tested = append(tested, e.from)
						}
					}
				}
			}
			for _, n := range tested {
				keep[n] = true
			}
		}
	}
	var drawn []*modEdge
	for _, e := range edges {
		if keep[e.from] && keep[e.to] {
			drawn = append(drawn, e)
		}
	}
	slices.SortFunc(drawn, func(a, b *modEdge) int {
		return cmp.Or(strings.Compare(a.from.dir, b.from.dir), strings.Compare(a.to.dir, b.to.dir))
	})
	// implied: a way of two or more drawn dependencies from `from` to `to` of what the edge is: of
	// compile ones alone for a compile edge, of code for a runtime one, and for a test one of code
	// past its first step, the tests' dependencies of a module being on no one else's classpath
	for _, e := range drawn {
		step := func(f *modEdge) bool { return f.kind == "compile" || f.kind == "runtime" && e.kind != "compile" }
		seen := map[*modNode]bool{}
		var queue []*modNode
		for _, f := range out[e.from] {
			if f != e && keep[f.to] && (step(f) || f.kind == "test" && e.kind == "test") {
				queue = append(queue, f.to)
			}
		}
		for len(queue) > 0 && !e.implied {
			x := queue[0]
			queue = queue[1:]
			if x == e.to {
				e.implied = true
			} else if !seen[x] {
				seen[x] = true
				for _, f := range out[x] {
					if step(f) && keep[f.to] {
						queue = append(queue, f.to)
					}
				}
			}
		}
	}
	var shown []*modNode
	for _, n := range nodes {
		if keep[n] {
			shown = append(shown, n)
		}
	}
	rootDirs := []string{}
	for _, r := range roots {
		rootDirs = append(rootDirs, r.dir)
	}
	if o.json {
		ns, es := []any{}, []any{}
		for _, n := range shown {
			ns = append(ns, obj{{"module", n.dir}, {"path", n.path}, {"type", n.typ}})
		}
		for _, e := range drawn {
			es = append(es, obj{{"from", e.from.dir}, {"to", e.to.dir}, {"kind", e.kind}, {"implied", e.implied}})
		}
		printModulesJSON(m, variant, stale, nil, obj{{"roots", strs(rootDirs)}, {"walk", walk}, {"nodes", ns},
			{"edges", es}, {"warnings", strs(warnings)}})
		return exitOK
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning: "+w)
	}
	b := bufio.NewWriter(os.Stdout)
	defer b.Flush()
	fmt.Fprintln(b, "flowchart "+cmp.Or(o.direction, "TB")) // a module graph reads from the app down
	ids := map[*modNode]string{}
	for i, n := range shown {
		ids[n] = "n" + strconv.Itoa(i+1)
		shape := `["%s"]`
		switch {
		case slices.Contains(roots, n):
			shape = `(["%s"])`
		case n.typ == "application" || n.typ == "dynamic-feature":
			shape = `[["%s"]]`
		}
		fmt.Fprintf(b, "  %s"+shape+"\n", ids[n], strings.ReplaceAll(modLabel(n), `"`, "#quot;"))
	}
	implied, cut := 0, 0
	lines := []string{}
	for _, e := range drawn {
		if !o.allEdges && e.implied {
			implied++
			continue
		}
		arrow := map[string]string{"compile": "-->", "runtime": "-.->", "test": "-. test .->"}[e.kind]
		lines = append(lines, fmt.Sprintf("  %s %s %s", ids[e.from], arrow, ids[e.to]))
	}
	if len(lines) > config.GraphEdges { // what Mermaid draws; the JSON keeps every edge
		cut = len(lines) - config.GraphEdges
		lines = lines[:config.GraphEdges]
	}
	for _, l := range lines {
		fmt.Fprintln(b, l)
	}
	if implied > 0 {
		what, them := "dependencies", "them"
		if implied == 1 {
			what, them = "dependency", "it"
		}
		fmt.Fprintf(b, "  %%%% %d %s left out: another way leads there too (--all-edges draws %s)\n", implied, what, them)
	}
	if cut > 0 {
		fmt.Fprintf(b, "  %%%% %d more edges left out (Mermaid draws up to %d)\n", cut, config.GraphEdges)
	}
	return exitOK
}
