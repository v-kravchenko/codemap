package query

// find: symbols by name.

import (
	"bytes"
	"fmt"
	"regexp"
	"regexp/syntax"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/v-kravchenko/codemap/internal/util"
)

// needs: what a name must hold for the pattern to match it, from its syntax: any of the
// alternatives, each lowercase literals in order. A loose filter, so the regexp runs on a few names
// only; nil when there is nothing to require.
func needs(pattern string) [][]string {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil { // matched as text, as cmdFind does
		return [][]string{{strings.ToLower(pattern)}}
	}
	alts := required(re.Simplify())
	for _, a := range alts {
		if len(a) == 0 {
			return nil
		}
	}
	return alts
}

const maxNeeds = 16

// required: the alternatives of what re matches; [[]] is no requirement.
func required(re *syntax.Regexp) [][]string {
	none := [][]string{{}}
	switch re.Op {
	case syntax.OpLiteral:
		lit := strings.ToLower(string(re.Rune))
		for i := 0; i < len(lit); i++ {
			if lit[i] >= utf8.RuneSelf { // matched case-insensitively beyond ASCII: not required as bytes
				return none
			}
		}
		return [][]string{{lit}}
	case syntax.OpCapture, syntax.OpPlus:
		return required(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min >= 1 {
			return required(re.Sub[0])
		}
	case syntax.OpConcat:
		out := none
		for _, sub := range re.Sub {
			r := required(sub)
			if len(out)*len(r) > maxNeeds {
				continue // dropping a part keeps the filter loose, never wrong
			}
			var next [][]string
			for _, a := range out {
				for _, b := range r {
					next = append(next, append(slices.Clip(a), b...))
				}
			}
			out = next
		}
		return out
	case syntax.OpAlternate:
		var out [][]string
		for _, sub := range re.Sub {
			r := required(sub)
			for _, a := range r {
				if len(a) == 0 {
					return none
				}
			}
			out = append(out, r...)
		}
		if len(out) > maxNeeds {
			return none
		}
		return out
	}
	return none
}

// holds: whether the text made of parts holds one of the alternatives (ASCII case-insensitive), a
// '.' of a literal standing also for the '/' and '$' that qualified names show as '.'. buf is
// reused between calls.
func holds(alts [][]string, buf *[]byte, parts ...string) bool {
	if alts == nil {
		return true
	}
	text := (*buf)[:0]
	for _, p := range parts {
		for i := 0; i < len(p); i++ {
			c := p[i]
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			text = append(text, c)
		}
	}
	*buf = text
next:
	for _, lits := range alts {
		pos := 0
		for _, lit := range lits {
			at := index(text[pos:], lit)
			if at < 0 {
				continue next
			}
			pos += at + len(lit)
		}
		return true
	}
	return false
}

// index: the first place of lit in text, a '.' of lit matching '.', '/' or '$'.
func index(text []byte, lit string) int {
	if !strings.Contains(lit, ".") {
		return bytes.Index(text, []byte(lit))
	}
outer:
	for i := 0; i+len(lit) <= len(text); i++ {
		for j := 0; j < len(lit); j++ {
			c, p := text[i+j], lit[j]
			if c != p && !(p == '.' && (c == '/' || c == '$')) {
				continue outer
			}
		}
		return i
	}
	return -1
}

// spans: whether a match may run from a class's name into its member's: some alternative needs
// two literals, or one with the '.' between them; else it lies in one of the two, both checked.
func spans(alts [][]string) bool {
	for _, lits := range alts {
		if len(lits) > 1 || len(lits) == 1 && strings.Contains(lits[0], ".") {
			return true
		}
	}
	return false
}

// compilerMember: a member the Kotlin or Compose compiler adds ($stable, $VALUES, x$delegate,
// f$default, f$suspendImpl: a Kotlin name holds no '$'), or a synthetic one (a bridge). An
// `internal` member's name ends in its module's (`refresh$app`): that '$' is its own.
func (g *Graph) compilerMember(n int32, k, name string) bool {
	if k != "M" && k != "F" {
		return false
	}
	if g.flags(n)&accSynthetic != 0 {
		return true
	}
	mod := g.module(n)
	name = strings.TrimSuffix(name, "$"+kotlinModuleName(mod[strings.LastIndex(mod, "/")+1:]))
	return strings.Contains(name, "$")
}

// kotlinModuleName: the name kotlinc gives the module of a Gradle project's directory, as it ends the
// names of its `internal` members: the characters of no Java name as '_'.
func kotlinModuleName(dir string) string {
	return strings.Map(func(r rune) rune {
		if r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '_'
	}, dir)
}

// mayMatch: whether the pattern's words are in n's own name, so `find Activity` lists the classes,
// not their members (--owner does); a member also by its qualified name when the pattern needs
// the member's name too (`ButtonsKt.PrimaryButton`), not only its class's.
func (g *Graph) mayMatch(n int32, k string, need [][]string, buf *[]byte) bool {
	if holds(need, buf, g.sname(n)) || holds(need, buf, g.name(n)) {
		return true
	}
	if k != "M" && k != "F" || !spans(need) {
		return false
	}
	owner := g.name(g.owner(n))
	return holds(need, buf, owner, ".", g.sname(n)) && !holds(need, buf, owner)
}

func (g *Graph) cmdFind(o opts) int {
	pattern := o.pos[0]
	rx, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		rx = regexp.MustCompile("(?i)" + regexp.QuoteMeta(pattern))
	}
	need, buf := needs(pattern), []byte(nil)
	var owner *regexp.Regexp
	if o.owner != "" {
		var err error
		if owner, err = regexp.Compile("(?i)" + o.owner); err != nil {
			owner = regexp.MustCompile("(?i)" + regexp.QuoteMeta(o.owner))
		}
	}
	// the facts of members: overloads differing in them are rows of their own
	type row struct {
		kind, q, module, loc, vis, overrides string
		synthetic                            bool
	}
	mf, outside := g.moduleFilter(o.modules), 0
	seen := map[row]bool{}
	var out []row
	synthetic := map[string]bool{}
	for i := range g.m.Nodes() {
		n := int32(i)
		k := g.kind(n)
		if k == "ROUTE" || !g.mayMatch(n, k, need, &buf) {
			continue
		}
		name := g.name(n)
		if k == "M" && (strings.HasPrefix(name, "access$") || strings.HasPrefix(name, "<") || strings.Contains(name, "$lambda")) {
			continue
		}
		q := g.qualified(n)
		if !(rx.MatchString(q) || rx.MatchString(g.sname(n))) {
			continue
		}
		if len(o.types) > 0 && !slices.Contains(o.types, kindName(k)) {
			continue
		}
		cls := n
		if k != "C" {
			cls = g.owner(n)
		}
		if owner != nil && (k == "C" || cls < 0 || !owner.MatchString(util.Dotted(g.name(cls)))) {
			continue
		}
		if !o.all && (cls >= 0 && (isDIGlue(g.name(cls)) || syntheticClass.MatchString(g.name(cls)) ||
			strings.HasPrefix(lastSegment(g.name(cls)), "ComposableSingletons$")) || g.compilerMember(n, k, name)) {
			synthetic[q] = true
			continue
		}
		r := row{kind: k, q: q, module: g.module(n), loc: g.location(n)}
		if k == "C" || k == "M" || k == "F" {
			r.vis, r.synthetic = g.visibility(n), g.flags(n)&accSynthetic != 0
			r.overrides = strings.Join(g.overridesOf(n), "\n")
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		if mf.keeps(r.module) {
			out = append(out, r)
		} else {
			outside++
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if la, lb := utf8.RuneCountInString(a.q), utf8.RuneCountInString(b.q); la != lb {
			return la < lb
		}
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		if a.q != b.q {
			return a.q < b.q
		}
		if a.module != b.module {
			return a.module < b.module
		}
		if a.loc != b.loc {
			return a.loc < b.loc
		}
		if a.vis != b.vis {
			return a.vis < b.vis
		}
		if a.overrides != b.overrides {
			return a.overrides < b.overrides
		}
		return !a.synthetic && b.synthetic
	})
	shownRows := out
	if o.limit >= 0 && o.limit < len(out) {
		shownRows = out[:o.limit]
	}
	if o.json {
		syms := make([]any, len(shownRows))
		for i, r := range shownRows {
			sym := obj{{"symbol", r.q}, {"kind", kindName(r.kind)}, {"module", r.module}, {"location", r.loc}}
			if r.vis != "" {
				sym = append(sym, kv{"visibility", r.vis})
				if r.kind == "M" {
					ov := []string{}
					if r.overrides != "" {
						ov = strings.Split(r.overrides, "\n")
					}
					sym = append(sym, kv{"overrides", strs(ov)})
				}
				sym = append(sym, kv{"synthetic", r.synthetic})
			}
			syms[i] = sym
		}
		result := obj{{"pattern", pattern}, {"total", len(out)}, {"synthetic", len(synthetic)}, {"symbols", syms}}
		if mf != nil {
			result = append(result, kv{"hidden_by_module", obj{{"symbols", outside}}})
		}
		g.printJSON("find", result)
		return exitOK
	}
	// a symbol on a line, its path under it, as used-by puts them
	width := 0
	for _, r := range shownRows {
		width = max(width, utf8.RuneCountInString(r.q))
	}
	for _, r := range shownRows {
		fmt.Println(util.PaintPad(util.StyleDim, r.kind, 5) + " " + util.PaintPad(util.StyleName, r.q, width) + "  " + util.Paint(util.StyleModule, r.module))
		if r.loc != "" {
			fmt.Println("      " + util.Paint(util.StyleDim, r.loc))
		}
	}
	if len(shownRows) < len(out) {
		fmt.Println(util.Paint(util.StyleDim, fmt.Sprintf("... %d more (--limit)", len(out)-len(shownRows))))
	}
	if len(synthetic) > 0 {
		fmt.Println(util.Paint(util.StyleDim, fmt.Sprintf("(%d synthetic hidden: DI glue, lambdas, compiler-made classes and members; --all shows them)", len(synthetic))))
	}
	if outside > 0 {
		fmt.Printf("(%s)\n", outsideLine(fmt.Sprintf("%d symbols", outside)))
	}
	return exitOK
}
