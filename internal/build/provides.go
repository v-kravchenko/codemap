package build

import (
	"slices"
	"strings"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/snapshot"
)

// provider: a method DI calls for a value, and its module (1-based, as Parsed's).
type provider struct {
	id     int64
	module int
}

func annotated(as []string, set map[string]bool) bool {
	return slices.ContainsFunc(as, func(a string) bool { return set[a] })
}

// linkProvidedRoutes: a method DI calls for a value (di.provides) that opens a route returns it, as
// a route object read and handed to no call opens it (build's OPENS edge): what DI fills with that type (di.inject: a
// field, a constructor's parameter; or a provider's parameter) gets a call edge to the method, so
// the code holding it opens the route. Matched by type within an app, as DI matches a binding;
// a type two methods of one app provide needs a qualifier codemap does not read: no edge.
func (b *Builder) linkProvidedRoutes() {
	opens := map[int64]bool{}
	for e := range b.Edges {
		if e.Kind == snapshot.OPENS && b.Nodes[e.Dst].Kind == "ROUTE" {
			opens[e.Src] = true
		}
	}
	byType := map[string][]provider{}
	for _, n := range b.parsedNames {
		p := b.parsed[n]
		for _, m := range p.C.Methods {
			if id := b.memberID[[3]string{n, m.Name, m.Desc}]; annotated(m.Annotations, config.Provides) && opens[id] {
				t := returnSig(m.Signature, m.Desc)
				byType[t] = append(byType[t], provider{id, p.Module})
			}
		}
	}
	if len(byType) == 0 {
		return
	}
	link := func(src int64, sig string, module int) {
		var ids []int64
		for _, pr := range byType[noWildcards.Replace(sig)] {
			apps, theirs := b.modules[module-1].Apps, b.modules[pr.module-1].Apps
			if len(apps) == 0 || len(theirs) == 0 || slices.ContainsFunc(apps, func(a string) bool { return slices.Contains(theirs, a) }) {
				ids = append(ids, pr.id)
			}
		}
		if len(ids) != 1 {
			return
		}
		e := snapshot.Edge{Src: src, Dst: ids[0], Kind: snapshot.CALL}
		if _, ok := b.Edges[e]; !ok {
			b.Edges[e] = struct{}{}
			b.edgeLines[e] = 0
		}
	}
	for _, n := range b.parsedNames {
		p := b.parsed[n]
		byClass := annotated(p.C.Annotations, config.Inject)
		for _, f := range p.C.Fields {
			sig := f.Signature
			if sig == "" {
				sig = f.Desc
			}
			if annotated(f.Annotations, config.Inject) {
				link(b.memberID[[3]string{n, f.Name, f.Desc}], sig, p.Module)
			}
		}
		for _, m := range p.C.Methods {
			byDI := m.Name == "<init>" && (byClass || annotated(m.Annotations, config.Inject)) ||
				annotated(m.Annotations, config.Provides) || annotated(m.Annotations, config.Multibinding)
			if !byDI {
				continue
			}
			sig := m.Signature
			if sig == "" {
				sig = m.Desc
			}
			for _, ps := range paramSigs(sig) {
				if strings.HasPrefix(ps, "L") {
					link(b.memberID[[3]string{n, m.Name, m.Desc}], ps, p.Module)
				}
			}
		}
	}
}
