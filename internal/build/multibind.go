package build

import (
	"slices"
	"strings"

	"github.com/v-kravchenko/codemap/internal/config"
)

var noWildcards = strings.NewReplacer("+L", "L", "-L", "L", "+[", "[", "-[", "[")

// typeArgs: the top-level type arguments of a generic type signature `LA<X;Y;>;`.
func typeArgs(sig string) []string {
	open := strings.IndexByte(sig, '<')
	if open < 0 {
		return nil
	}
	var out []string
	start, depth := open+1, 0
	for i := open + 1; i < len(sig); i++ {
		switch sig[i] {
		case '<':
			depth++
		case '>':
			if depth == 0 {
				return out
			}
			depth--
		case ';':
			if depth == 0 {
				out = append(out, sig[start:i+1])
				start = i + 1
			}
		case '*':
			if depth == 0 {
				out = append(out, "*")
				start = i + 1
			}
		}
	}
	return out
}

// multiboundElement: the element type of a Set, or the value type of a Map, a field or parameter holds.
func multiboundElement(sig string) string {
	sig = noWildcards.Replace(sig)
	switch {
	case strings.HasPrefix(sig, "Ljava/util/Set<"):
		if a := typeArgs(sig); len(a) == 1 {
			return a[0]
		}
	case strings.HasPrefix(sig, "Ljava/util/Map<"):
		if a := typeArgs(sig); len(a) == 2 {
			return a[1]
		}
	}
	return ""
}

// returnSig: the return type of a method's signature, else of its descriptor.
func returnSig(sig, desc string) string {
	if sig == "" {
		sig = desc
	}
	if i := strings.LastIndexByte(sig, ')'); i >= 0 {
		sig = sig[i+1:]
	}
	if j := strings.Index(sig, "^"); j >= 0 { // throws
		sig = sig[:j]
	}
	return noWildcards.Replace(sig)
}

// paramSigs: the parameter types of a method signature `(A;B;)R`.
func paramSigs(sig string) []string {
	if strings.HasPrefix(sig, "<") { // type parameters
		depth := 0
		for i := 0; i < len(sig); i++ {
			if sig[i] == '<' {
				depth++
			} else if sig[i] == '>' {
				if depth--; depth == 0 {
					sig = sig[i+1:]
					break
				}
			}
		}
	}
	if !strings.HasPrefix(sig, "(") {
		return nil
	}
	var out []string
	for i := 1; i < len(sig) && sig[i] != ')'; i++ {
		start := i
		for sig[i] == '[' {
			i++
		}
		if sig[i] == 'L' || sig[i] == 'T' { // a class, or a type variable: up to its `;` outside `<>`
			for depth := 0; depth > 0 || sig[i] != ';'; i++ {
				switch sig[i] {
				case '<':
					depth++
				case '>':
					depth--
				}
			}
		}
		out = append(out, sig[start:i+1])
	}
	return out
}

// multibinder: a method adding to a Set or Map DI injects, and its module (1-based, as Parsed's).
type multibinder struct {
	id     int64
	module int
}

// multibinders: element type -> the methods adding one to a Set or Map DI injects (di.multibinding):
// what each returns, and the element of a Set it returns (ElementsIntoSet).
func (b *Builder) multibinders() map[string][]multibinder {
	out := map[string][]multibinder{}
	for _, n := range b.parsedNames {
		p := b.parsed[n]
		for _, m := range p.C.Methods {
			if !slices.ContainsFunc(m.Annotations, func(a string) bool { return config.Multibinding[a] }) {
				continue
			}
			mb := multibinder{b.memberID[[3]string{n, m.Name, m.Desc}], p.Module}
			t := returnSig(m.Signature, m.Desc)
			out[t] = append(out[t], mb)
			if e := multiboundElement(t); e != "" && strings.HasPrefix(t, "Ljava/util/Set<") {
				out[e] = append(out[e], mb)
			}
		}
	}
	return out
}

// multiboundBy: the methods adding to the Set or Map of type sig that a field or parameter of
// `module` holds: those of a module one of its apps takes too, as two apps of one build have a DI
// graph each (any, without a model to tell).
func (b *Builder) multiboundBy(sig string, module int) []int64 {
	var out []int64
	e := multiboundElement(sig)
	if e == "Ljava/lang/Object;" { // Hilt's ViewModel map binds Object: it says nothing of what is added
		return nil
	}
	for _, mb := range b.multibound[e] {
		apps, theirs := b.modules[module-1].Apps, b.modules[mb.module-1].Apps
		if len(apps) == 0 || len(theirs) == 0 || slices.ContainsFunc(apps, func(a string) bool { return slices.Contains(theirs, a) }) {
			out = append(out, mb.id)
		}
	}
	return out
}
