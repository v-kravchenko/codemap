package query

// impact: the answer of the walk of impact.go, up to the screens, as text or --json; changes uses it too.

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/util"
)

func shownKinds(o opts) map[string]bool {
	if len(o.kinds) == 0 {
		return screenKinds
	}
	out := map[string]bool{}
	for _, k := range o.kinds {
		if k == "all" {
			for _, t := range config.ScreenTitles {
				out[t[0]] = true
			}
		}
		out[k] = true
	}
	return out
}

func (g *Graph) cmdImpact(o opts) int {
	var seeds []Seed
	for _, s := range o.pos {
		seeds = append(seeds, g.resolveOne(s, o.all)...)
	}
	if o.to != "" {
		return g.impactTo(seeds, o, "impact", nil, nil)
	}
	return g.reportImpact(seeds, o, "impact")
}

type componentItem struct {
	depth                    int
	kind, label, target, mod string
	n                        int32
}

type screenItem struct {
	depth              int
	label, target, mod string
	hosts              []int32
	n                  int32
}

// openedFromNames: the screens opening a dialog, by name (listed for dialogs only).
func (g *Graph) openedFromNames(n int32) []string {
	names := []string{}
	if g.screens[n][0].Kind != "dialog" {
		return names
	}
	for _, s := range g.openedFrom(n) {
		names = append(names, g.screenName(s))
	}
	sort.Strings(names)
	return names
}

func (g *Graph) reportImpact(seeds []Seed, o opts, command string) int {
	return g.reportImpactWith(seeds, o, command, nil, nil)
}

// reportImpactWith: nc, the changes left out; warnings, what may make the result wrong.
// impactAnswer: what reportImpactWith prints, as text or --json.
type impactAnswer struct {
	seeds        []Seed
	seedIDs      map[int32]bool
	w            *Walk
	mf           *moduleFilter
	byKind       map[string][]screenItem
	hidden       map[string]int
	via          map[int32]int  // screen -> viaDirect...viaBase
	direct       bool           // --direct
	hiddenVia    map[string]int // with --direct: the screens left out, by via
	outScreens   int
	components   []componentItem
	outComps     int            // components outside --module
	outSymbols   map[int32]bool // affected outside --module
	navs         map[int32]*navOf
	notCov       []notCovered
	warnings     []string
	modules      map[string]int // affected symbols per module
	packages     map[string]int
	nearest      map[int32]Key      // the key of each affected node nearest to the change
	qualifiers   map[int32][]string // changes: screens reached by qualified resources alone
	nearestOrder []int32
	elapsed      time.Duration
	elapsedNav   time.Duration
}

func (g *Graph) reportImpactWith(seeds []Seed, o opts, command string, nc []notCovered, warnings []string) int {
	a := &impactAnswer{seeds: seeds, warnings: warnings, seedIDs: map[int32]bool{},
		mf: g.moduleFilter(o.modules)} // the answer, not the walk: a screen elsewhere is reached through any module
	t := time.Now()
	a.w = newWalk()
	if len(seeds) > 0 {
		a.w = g.impact(seeds, o.depth)
	}
	a.via = g.screenVia(seeds, o.depth, a.w)
	a.elapsed = time.Since(t)
	g.impactScreens(a, o)
	g.impactComponents(a)
	if command == "changes" {
		a.qualifiers = g.screenQualifiers(seeds, o.depth)
	}
	a.navs = map[int32]*navOf{}
	if o.nav {
		for _, items := range a.byKind {
			for _, it := range items {
				if screenKinds[g.screens[it.n][0].Kind] {
					a.navs[it.n] = g.navOfScreen(it.n)
				}
			}
		}
	}
	a.elapsedNav = time.Since(t) - a.elapsed
	a.notCov = uniqueNotCovered(nc)
	for _, s := range seeds {
		a.seedIDs[s.N] = true
	}
	g.impactSymbols(a)
	if o.json {
		g.impactJSON(a, command)
	} else {
		g.impactText(a, o)
	}
	return exitOK
}

// impactScreens: the screens reached, by kind, nearest first; those of a kind not shown and those
// outside --module counted.
func (g *Graph) impactScreens(a *impactAnswer, o opts) {
	w, shown, noPreview := a.w, shownKinds(o), o.noPreview
	a.byKind, a.hidden, a.hiddenVia, a.direct = map[string][]screenItem{}, map[string]int{}, map[string]int{}, o.direct
	for _, n := range w.ScreenOrder {
		r := g.screens[n][0]
		if !a.mf.keeps(g.module(n)) {
			a.outScreens++
		} else if o.direct && a.via[n] != viaDirect {
			a.hiddenVia[viaNames[a.via[n]]]++
		} else if noPreview && (!screenKinds[r.Kind] || len(g.previews[n]) > 0) {
			continue
		} else if shown[r.Kind] {
			a.byKind[r.Kind] = append(a.byKind[r.Kind], screenItem{w.Aff[w.Screens[n]].Depth, r.Label, r.Target, g.module(n), g.hosts(n), n})
		} else {
			a.hidden[r.Kind]++
		}
	}
	for _, items := range a.byKind {
		sort.SliceStable(items, func(i, j int) bool {
			a, b := items[i], items[j]
			if a.depth != b.depth {
				return a.depth < b.depth
			}
			if a.label != b.label {
				return a.label < b.label
			}
			if a.target != b.target {
				return a.target < b.target
			}
			return a.mod < b.mod
		})
	}
}

// impactComponents: the components reached, nearest first; those outside --module counted.
func (g *Graph) impactComponents(a *impactAnswer) {
	w := a.w
	for _, n := range w.ComponentOrder {
		if !a.mf.keeps(g.module(n)) {
			a.outComps++
			continue
		}
		a.components = append(a.components, componentItem{w.Aff[w.Components[n]].Depth, g.components[n], g.label(n), g.qualified(n), g.module(n), n})
	}
	sort.SliceStable(a.components, func(i, j int) bool {
		x, y := a.components[i], a.components[j]
		return cmp.Or(cmp.Compare(x.depth, y.depth), cmp.Compare(x.kind, y.kind), cmp.Compare(x.label, y.label),
			cmp.Compare(x.target, y.target), cmp.Compare(x.mod, y.mod)) < 0
	})
}

func uniqueNotCovered(nc []notCovered) []notCovered {
	seen := map[notCovered]bool{}
	var out []notCovered
	for _, x := range nc {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		return out[i].reason < out[j].reason
	})
	return out
}

// impactSymbols: the affected symbols within --module, counted by module and package, each by its
// key nearest to the change.
func (g *Graph) impactSymbols(a *impactAnswer) {
	a.outSymbols, a.modules, a.packages, a.nearest = map[int32]bool{}, map[string]int{}, map[string]int{}, map[int32]Key{}
	for _, k := range a.w.Keys {
		if !a.mf.keeps(g.module(k.N)) {
			if !a.seedIDs[k.N] {
				a.outSymbols[k.N] = true
			}
			continue
		}
		a.modules[g.module(k.N)]++
		if p, ok := g.pkg(k.N); ok {
			a.packages[p]++
		}
		old, ok := a.nearest[k.N]
		if !ok {
			a.nearestOrder = append(a.nearestOrder, k.N)
		}
		if !ok || g.before(a.w, k, old) {
			a.nearest[k.N] = k
		}
	}
}

func (g *Graph) impactJSON(a *impactAnswer, command string) {
	w := a.w
	listed := map[int32]bool{}
	var changed []obj
	for _, s := range a.seeds {
		if !listed[s.N] {
			listed[s.N] = true
			sym := g.symbol(s.N)
			if command == "changes" {
				var qs any
				if q, ok := g.qualifiersOf(s.N); ok {
					qs = strs(q)
				}
				sym[3] = kv{"location", g.changedLocation(s.N)}
				sym = append(sym, kv{"status", g.changedStatus(s.N)}, kv{"qualifiers", qs})
			}
			changed = append(changed, sym)
		}
	}
	sortObjs(changed, "symbol", "location", "kind")
	changed = uniqObjs(changed) // twins (`f` and `f$default`, a bridge) read the same
	var affected []obj
	for _, n := range a.nearestOrder {
		if a.seedIDs[n] {
			continue
		}
		k := a.nearest[n]
		affected = append(affected, append(g.symbol(n), kv{"depth", w.Aff[k].Depth}, kv{"path", g.qualifiedPath(g.path(w, k))}))
	}
	sort.SliceStable(affected, func(i, j int) bool {
		a, b := affected[i], affected[j]
		if da, db := a.getInt("depth"), b.getInt("depth"); da != db {
			return da < db
		}
		if a.get("symbol") != b.get("symbol") {
			return a.get("symbol") < b.get("symbol")
		}
		return a.get("location") < b.get("location")
	})
	ncJSON := notCoveredJSON(a.notCov)
	screens, components := g.screensJSON(a, command), g.componentsJSON(a)
	result := obj{
		{"changed", objs(changed)},
		{"affected", objs(affected)},
		{"screens", list(screens)},
		{"components", list(components)},
	}
	if command == "changes" {
		var removed any
		if g.base != nil {
			rows := []any{}
			for _, r := range g.removed {
				rows = append(rows, obj{{"kind", r.kind}, {"name", r.name}, {"target", r.target}, {"module", r.module}, {"location", r.location}})
			}
			removed = rows
		}
		result = append(result, kv{"removed", removed})
	}
	result = append(result, obj{
		{"hidden", countsObj(a.hidden)},
		{"modules", countsObj(a.modules)},
		{"packages", countsObj(a.packages)},
		{"not_covered", list(ncJSON)},
		{"warnings", strs(a.warnings)},
	}...)
	if a.direct {
		result = append(result, kv{"hidden_by_via", countsObj(a.hiddenVia)})
	}
	if a.mf != nil {
		result = append(result, kv{"hidden_by_module", obj{{"screens", a.outScreens}, {"components", a.outComps}, {"affected", len(a.outSymbols)}}})
	}
	g.printJSON(command, result)
}

// screensJSON: the screens of the answer, as impact and changes list them.
func (g *Graph) screensJSON(a *impactAnswer, command string) []any {
	var screens []any
	w := a.w
	for _, kind := range util.SortedKeys(a.byKind) {
		for _, it := range a.byKind[kind] {
			hostNames := []string{}
			for _, h := range it.hosts {
				hostNames = append(hostNames, g.label(h))
			}
			var host any
			if len(hostNames) > 0 {
				host = hostNames[0]
			}
			s := obj{{"kind", kind}, {"name", it.label}, {"target", it.target}, {"module", it.mod},
				{"location", g.location(it.n)}, {"host", host}, {"hosts", strs(hostNames)}, {"depth", it.depth}, {"via", viaNames[a.via[it.n]]},
				{"opened_from", strs(g.openedFromNames(it.n))}, {"previews", strs(g.previewNames(it.n))},
				{"path", g.qualifiedPath(g.path(w, w.Screens[it.n]))}}
			if nav, ok := a.navs[it.n]; ok {
				s = append(s, kv{"nav", nav.json()})
			}
			if command == "changes" {
				var qs any
				if q, ok := a.qualifiers[it.n]; ok {
					qs = strs(q)
				}
				s = append(s, kv{"added", g.screenAdded(it.n)}, kv{"moved_from", g.movedFrom(it.n)}, kv{"qualifiers", qs})
			}
			screens = append(screens, s)
		}
	}
	return screens
}

// componentsJSON: the components of the answer.
func (g *Graph) componentsJSON(a *impactAnswer) []any {
	var components []any
	w := a.w
	for _, it := range a.components {
		components = append(components, obj{{"kind", it.kind}, {"name", it.label}, {"target", it.target}, {"module", it.mod},
			{"location", g.location(it.n)}, {"depth", it.depth}, {"path", g.qualifiedPath(g.path(w, w.Components[it.n]))}})
	}
	return components
}

func (g *Graph) impactText(a *impactAnswer, o opts) {
	if len(a.seeds) > 0 {
		fmt.Println(util.Paint(util.StyleHead, "Changed:"))
	} else {
		fmt.Println(util.Paint(util.StyleHead, "Changed:") + " nothing the code map analyses")
	}
	g.changedText(a.seeds)
	for _, w := range a.warnings {
		fmt.Println("  " + util.Paint(util.StyleWarn, "warning:") + " " + w)
	}
	g.screensText(a, o)
	if len(g.removed) > 0 {
		fmt.Printf("\nRemoved: %d\n", len(g.removed))
		for _, r := range g.removed {
			fmt.Printf("  %-9s %-50s %-29s %s\n", r.kind, r.name, r.module, r.location)
		}
	}
	if a.outScreens+a.outComps+len(a.outSymbols) > 0 {
		parts := []string{fmt.Sprintf("%d screens", a.outScreens)}
		if a.outComps > 0 {
			parts = append(parts, fmt.Sprintf("%d components", a.outComps))
		}
		fmt.Println("\n" + outsideLine(append(parts, fmt.Sprintf("%d symbols", len(a.outSymbols)))...))
	}
	if len(a.modules) > 0 {
		mods := util.SortedKeys(a.modules)
		sort.SliceStable(mods, func(i, j int) bool { return a.modules[mods[i]] > a.modules[mods[j]] })
		var parts []string
		for _, m := range mods[:min(len(mods), modulesShown)] {
			parts = append(parts, fmt.Sprintf("%s %d", m, a.modules[m]))
		}
		if len(mods) > modulesShown { // the rest is in --json and --module's answers
			parts = append(parts, fmt.Sprintf("+%d more", len(mods)-modulesShown))
		}
		fmt.Println("\n" + util.Paint(util.StyleHead, "Modules (affected symbols):") + " " + strings.Join(parts, ", "))
	}
	if len(a.notCov) > 0 {
		notCoveredText(a.notCov)
	}
	nav := ""
	if o.nav {
		nav = fmt.Sprintf(", nav %.2fs", a.elapsedNav.Seconds())
	}
	fmt.Println(util.Paint(util.StyleDim, fmt.Sprintf("(%d symbols affected, %.2fs%s)", len(a.w.Keys), a.elapsed.Seconds(), nav)))
}

// changedText: the changed symbols under "Changed:", each file on a line of its own as used-by
// puts it, so the answer stays narrow and the full path stays a link in a terminal. In the order of
// --json; nodes the text names alike (lambdas of one function, overloads, twins) are one entry with
// their lines, else a diff over one composable lists the same name a dozen times.
func (g *Graph) changedText(seeds []Seed) {
	type entry struct {
		head  string
		files []string
		lines map[string][]int
	}
	order := slices.Clone(seeds)
	slices.SortStableFunc(order, func(a, b Seed) int {
		return cmp.Or(strings.Compare(g.qualified(a.N), g.qualified(b.N)), cmpLocation(g.changedLocation(a.N), g.changedLocation(b.N)))
	})
	nameW, modW := 0, 0
	for _, s := range order {
		nameW, modW = max(nameW, utf8.RuneCountInString(g.label(s.N))), max(modW, utf8.RuneCountInString(g.module(s.N)))
	}
	var entries []*entry
	byHead := map[string]*entry{}
	for _, s := range order {
		whole := ""
		if s.Mode == modeWhole && g.kind(s.N) == "C" {
			whole = "  (whole class)"
		}
		if g.isAdded(s.N) {
			whole += "  (added)"
		}
		if q, ok := g.qualifiersOf(s.N); ok && len(q) > 0 {
			whole += "  (" + strings.Join(q, ", ") + ")"
		}
		head := strings.TrimRight("  "+util.PaintPad(util.StyleChanged, g.label(s.N), nameW)+"  "+
			util.PaintPad(util.StyleModule, g.module(s.N), modW)+whole, " ")
		e := byHead[head]
		if e == nil {
			e = &entry{head: head, lines: map[string][]int{}}
			byHead[head] = e
			entries = append(entries, e)
		}
		loc := g.changedLocation(s.N)
		if loc == "" {
			continue
		}
		file, line := splitLocation(loc)
		if _, ok := e.lines[file]; !ok {
			e.files = append(e.files, file)
		}
		if line > 0 && !slices.Contains(e.lines[file], line) { // twins (`f` and `f$default`, a bridge) read the same
			e.lines[file] = append(e.lines[file], line)
		} else if e.lines[file] == nil {
			e.lines[file] = []int{}
		}
	}
	for _, e := range entries {
		fmt.Println(e.head)
		for _, f := range e.files {
			loc := f
			if ls := e.lines[f]; len(ls) > 0 {
				slices.Sort(ls)
				nums := make([]string, len(ls))
				for i, l := range ls {
					nums[i] = strconv.Itoa(l)
				}
				loc += ":" + strings.Join(nums, ", ")
			}
			fmt.Println("      " + util.Paint(util.StyleDim, loc))
		}
	}
}

// splitLocation: a location "path:N" as its path and line; line 0 when it has none.
func splitLocation(loc string) (string, int) {
	if i := strings.LastIndexByte(loc, ':'); i > 0 {
		if n, err := strconv.Atoi(loc[i+1:]); err == nil {
			return loc[:i], n
		}
	}
	return loc, 0
}

// cmpLocation: locations by path, then by line as a number (":9" before ":10").
func cmpLocation(a, b string) int {
	fa, la := splitLocation(a)
	fb, lb := splitLocation(b)
	return cmp.Or(strings.Compare(fa, fb), cmp.Compare(la, lb))
}

// modulesShown: the modules the text names, most affected first; a long list was wider than the answer.
const modulesShown = 3

// screensText: the screens by kind and the components, as impact and changes print them; the
// columns as wide as their longest entry, not a fixed width.
func (g *Graph) screensText(a *impactAnswer, o opts) {
	nameW, modW := 0, 0
	for kind, items := range a.byKind {
		for _, it := range items {
			name := it.label
			if kind == "preview" {
				name = it.target
			}
			nameW, modW = max(nameW, utf8.RuneCountInString(name)), max(modW, utf8.RuneCountInString(it.mod))
		}
	}
	compW := 0
	for _, it := range a.components {
		compW = max(compW, utf8.RuneCountInString(it.label))
	}
	total := 0
	var counts []string
	for _, t := range config.ScreenTitles {
		total += len(a.byKind[t[0]])
		if len(a.byKind[t[0]]) > 0 {
			counts = append(counts, fmt.Sprintf("%s %d", t[0], len(a.byKind[t[0]])))
		}
	}
	kinds := ""
	if len(counts) > 0 {
		kinds = "  (" + strings.Join(counts, ", ") + ")"
	}
	fmt.Printf("\n%s%s\n", util.Paint(util.StyleHead, fmt.Sprintf("Screens: %d", total)), kinds)
	for _, t := range config.ScreenTitles {
		items := a.byKind[t[0]]
		if len(items) == 0 {
			continue
		}
		fmt.Println("\n" + util.Paint(util.StyleHead, t[1]))
		for _, it := range items {
			g.impactScreenText(a, o, t[0], it, nameW, modW)
		}
	}
	if len(a.hidden) > 0 {
		fmt.Println("\n" + hiddenLine(a.hidden))
	}
	if len(a.hiddenVia) > 0 {
		var parts []string
		for _, v := range viaNames[1:] {
			if c := a.hiddenVia[v]; c > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", v, c))
			}
		}
		fmt.Printf("\nNot direct (--direct): %s\n", strings.Join(parts, ", "))
	}
	if len(a.components) > 0 {
		fmt.Println("\n" + util.Paint(util.StyleHead, fmt.Sprintf("Components: %d", len(a.components))))
		for _, it := range a.components {
			fmt.Printf("  %s %s  %s\n", util.PaintPad(util.StyleDim, it.kind, 11), util.PaintPad(util.StyleName, it.label, compW),
				util.Paint(util.StyleModule, it.mod))
			if !o.noPaths {
				fmt.Println("      " + g.formatPath(g.path(a.w, a.w.Components[it.n]), oneSeed(g, a.seeds)))
			}
		}
	}
}

func (g *Graph) impactScreenText(a *impactAnswer, o opts, kind string, it screenItem, nameW, modW int) {
	extra := ""
	if len(it.hosts) > 0 {
		var hl []string
		for _, h := range it.hosts {
			hl = append(hl, g.label(h))
		}
		extra = "  host " + strings.Join(hl, ", ")
	}
	if v := a.via[it.n]; v != viaDirect {
		extra += "  via " + viaNames[v]
	}
	if g.isAdded(it.n) {
		extra += "  new"
	} else if g.base != nil {
		if from, ok := g.moved().from[it.n]; ok {
			extra += "  moved from " + g.base.location(from)
		}
	}
	if q := a.qualifiers[it.n]; len(q) > 0 {
		extra += "  only " + strings.Join(q, ", ")
	}
	name := it.label
	if kind == "preview" {
		name = it.target
	}
	fmt.Println(strings.TrimRight("  "+util.PaintPad(util.StyleName, name, nameW)+"  "+util.PaintPad(util.StyleModule, it.mod, modW)+
		util.Paint(util.StyleDim, extra), " "))
	if g.screens[it.n][0].Kind == "dialog" {
		names := g.openedFromNames(it.n)
		if len(names) == 0 {
			names = []string{"not found"}
		}
		fmt.Println("      opened from: " + strings.Join(names, ", "))
	}
	if nav, ok := a.navs[it.n]; ok {
		if nav == nil {
			fmt.Println("      nav: not found")
		} else if nav.entry == "launcher" {
			fmt.Println("      nav: " + nav.text)
		} else {
			fmt.Printf("      nav (%s): %s\n", nav.entry, nav.text)
		}
	}
	if !o.noPaths {
		fmt.Println("      " + g.formatPath(g.path(a.w, a.w.Screens[it.n]), oneSeed(g, a.seeds)))
	}
}

func notCoveredJSON(notCov []notCovered) []any {
	var out []any
	for _, x := range notCov {
		out = append(out, obj{{"path", x.path}, {"reason", x.reason}})
	}
	return out
}

func notCoveredText(notCov []notCovered) {
	fmt.Println("\nNot covered:")
	for _, t := range notCoveredTitles {
		var paths []string
		for _, x := range notCov {
			if x.reason == t[0] {
				paths = append(paths, x.path)
			}
		}
		if len(paths) == 0 {
			continue
		}
		more := ""
		if len(paths) > 15 {
			paths, more = paths[:15], fmt.Sprintf(" ... %d more", len(paths)-15)
		}
		fmt.Printf("  %s: %s%s\n", t[1], strings.Join(paths, ", "), more)
	}
}

func (g *Graph) qualifiedPath(path []Step) []any {
	out := make([]any, len(path))
	for i, s := range path {
		out[i] = g.qualified(s.N)
	}
	return out
}

// sourceLabel: a node as the source names it: a lambda as the method holding it.
func (g *Graph) sourceLabel(n int32) string {
	l := g.label(n)
	if strings.HasSuffix(l, "{λ}") {
		l = strings.TrimSuffix(l, "{λ}")
		if strings.Contains(l, ".") {
			l += "()"
		}
	}
	return l
}

// formatPath: a walk path for reading.
// oneSeed: whether the change is one symbol, which Changed: names, so a way need not start with it.
func oneSeed(g *Graph, seeds []Seed) bool {
	for _, s := range seeds[min(1, len(seeds)):] {
		if g.label(s.N) != g.label(seeds[0].N) {
			return false
		}
	}
	return len(seeds) > 0
}

// formatPath: the way as text; from the second step (an arrow first) when the first is the one change.
func (g *Graph) formatPath(path []Step, fromChange bool) string {
	type st struct{ text, full string }
	var steps []st
	owner := ""
	hasOwner := false
	for _, s := range path {
		if g.kind(s.N) == "ROUTE" && len(steps) > 0 {
			break
		}
		l := g.sourceLabel(s.N)
		if len(steps) > 0 && steps[len(steps)-1].full == l {
			continue
		}
		if len(steps) > 0 && steps[len(steps)-1].full == l+".<init>()" {
			steps = steps[:len(steps)-1]
		}
		cls, member := l, ""
		if strings.HasSuffix(l, ")") && strings.Contains(l, ".") {
			b := l[:len(l)-2]
			i := strings.LastIndex(b, ".")
			if i >= 0 {
				cls, member = b[:i], b[i+1:]
			} else {
				cls = b
			}
		}
		text := l
		if member != "" && hasOwner && cls == owner {
			text = "." + member + "()"
		}
		steps = append(steps, st{text, l})
		owner, hasOwner = cls, true
	}
	parts := make([]string, len(steps))
	for i, s := range steps {
		parts[i] = s.text
	}
	arrow := util.Paint(util.StyleDim, " -> ")
	if fromChange && len(parts) > 1 {
		parts[1] = steps[1].full // .member() would name the class of the step left out
		return util.Paint(util.StyleDim, "-> ") + strings.Join(parts[1:], arrow)
	}
	return strings.Join(parts, arrow)
}

func whyOf(path []Step, n int32) string {
	for i, s := range path {
		if s.N == n && i+1 < len(path) {
			return path[i+1].Why
		}
	}
	return ""
}

// impactTo: the shortest path from the change to a screen named TARGET, else to the symbol TARGET or
// code of its top-level class; changes adds what of the diff it left out (nc) and why the answer
// may be wrong (warnings), as without --to.
func (g *Graph) impactTo(seeds []Seed, o opts, command string, nc []notCovered, warnings []string) int {
	w := g.impact(seeds, o.depth)
	var named []int32
	for _, n := range g.screenOrder {
		r := g.screens[n][0]
		if o.to == r.Label || o.to == r.Target {
			named = append(named, n)
		}
	}
	if len(named) > 1 && !o.all { // as an ambiguous symbol: say which, not take the nearest
		lines := []string{fmt.Sprintf("Ambiguous: %d screens are named %s, give the class or --all (the nearest):", len(named), o.to)}
		for _, n := range named {
			lines = append(lines, fmt.Sprintf("  %-60s %s", g.screens[n][0].Target, g.location(n)))
		}
		panic(queryErr("ambiguous", strings.Join(lines, "\n")))
	}
	var hit *Key
	if len(named) > 0 {
		for _, n := range named {
			if k, ok := w.Screens[n]; ok && (hit == nil || g.before(w, k, *hit)) {
				hit = &k
			}
		}
	} else {
		// a method or field is reached by itself; a class by its code, nested and compiler-made
		// classes (lambdas) included, not by other classes of its file
		sources, classes := map[int32]bool{}, []string{}
		for _, s := range g.resolveOne(o.to, o.all) {
			sources[s.N] = true
			if g.kind(s.N) == "C" {
				classes = append(classes, g.name(s.N))
			}
		}
		inTarget := func(n int32) bool {
			if sources[n] {
				return true
			}
			c := n
			if k := g.kind(n); k == "M" || k == "F" {
				c = g.owner(n)
			} else if k != "C" {
				return false
			}
			name := g.name(c)
			return slices.ContainsFunc(classes, func(t string) bool { return name == t || strings.HasPrefix(name, t+"$") })
		}
		for _, k := range w.Keys {
			if inTarget(k.N) {
				if hit == nil || g.before(w, k, *hit) {
					k := k
					hit = &k
				}
			}
		}
	}
	var path []Step
	if hit != nil {
		path = g.path(w, *hit)
	}
	changed := strings.Join(o.pos, ", ")
	if command == "changes" {
		changed = "the change"
	}
	nc = uniqueNotCovered(nc)
	if o.json {
		set := map[string]bool{}
		for _, s := range seeds {
			set[g.qualified(s.N)] = true
		}
		var steps []any
		for i := len(path) - 1; i >= 0; i-- {
			n := path[i].N
			var edge any
			if e := whyOf(path, n); e != "" {
				edge = e
			}
			steps = append(steps, append(g.symbol(n), kv{"edge", edge}))
		}
		result := obj{{"to", o.to}, {"changed", strs(util.SortedKeys(set))}, {"steps", list(steps)}}
		if command == "changes" {
			result = append(result, kv{"not_covered", list(notCoveredJSON(nc))}, kv{"warnings", strs(warnings)})
		}
		g.printJSON(command, result)
		return exitOK
	}
	if command == "changes" { // what the way starts from, as the full report shows it
		if len(seeds) == 0 {
			fmt.Println(util.Paint(util.StyleHead, "Changed:") + " nothing the code map analyses")
		} else {
			fmt.Println(util.Paint(util.StyleHead, "Changed:"))
		}
		g.changedText(seeds)
		for _, w := range warnings {
			fmt.Println("  " + util.Paint(util.StyleWarn, "warning:") + " " + w)
		}
		fmt.Println()
	}
	if hit == nil {
		fmt.Printf("No dependency path: %s does not depend on %s (as far as the code map sees).\n", o.to, changed)
	} else {
		fmt.Println(util.Paint(util.StyleHead, fmt.Sprintf("%s depends on %s in %d steps:", o.to, changed, len(path)-1)))
		for i := len(path) - 1; i >= 0; i-- {
			n := path[i].N
			prefix, style := "", ""
			if i != len(path)-1 {
				prefix = util.Paint(util.StyleDim, "<-["+whyOf(path, n)+"]-") + " "
			} else {
				style = util.StyleName // the target, as the answer's screens are painted
			}
			if i == 0 {
				style = util.StyleChanged
			}
			fmt.Println("  " + prefix + util.Paint(style, g.label(n))) // the file on a line of its own, as Changed: puts it
			if loc := g.location(n); loc != "" {
				fmt.Println("      " + util.Paint(util.StyleDim, loc))
			}
		}
	}
	if len(nc) > 0 {
		notCoveredText(nc)
	}
	return exitOK
}

// uniqObjs: sorted objs without repeats.
func uniqObjs(l []obj) []obj {
	return slices.CompactFunc(l, func(a, b obj) bool { return fmt.Sprint(a) == fmt.Sprint(b) })
}
