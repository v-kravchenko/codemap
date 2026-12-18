package build

import (
	"slices"
	"testing"

	"github.com/v-kravchenko/codemap/internal/project"
)

func TestSignatureParts(t *testing.T) {
	sig := "<T:Ljava/lang/Object;>(I[JLjava/util/Set<+Lkotlin/jvm/functions/Function1<-La/B;Lkotlin/Unit;>;>;[[La/C;TT;)Ljava/util/Map<La/K;La/V;>;"
	want := []string{"I", "[J", "Ljava/util/Set<+Lkotlin/jvm/functions/Function1<-La/B;Lkotlin/Unit;>;>;", "[[La/C;", "TT;"}
	if got := paramSigs(sig); !slices.Equal(got, want) {
		t.Errorf("params %q, want %q", got, want)
	}
	if got := multiboundElement(paramSigs(sig)[2]); got != "Lkotlin/jvm/functions/Function1<La/B;Lkotlin/Unit;>;" {
		t.Errorf("set element %q", got)
	}
	if got := multiboundElement(returnSig(sig, "")); got != "La/V;" {
		t.Errorf("map value %q", got)
	}
}

// Two apps of one build have a DI graph each: a field takes what the modules of its own apps add.
func TestMultiboundBySharedApp(t *testing.T) {
	b := &Builder{modules: []project.Module{{Apps: []string{":app"}}, {Apps: []string{":app", ":other"}}, {Apps: []string{":other"}}, {}},
		multibound: map[string][]multibinder{"La/T;": {{1, 1}, {2, 2}, {3, 3}, {4, 4}}}}
	for module, want := range map[int][]int64{1: {1, 2, 4}, 3: {2, 3, 4}, 4: {1, 2, 3, 4}} {
		if got := b.multiboundBy("Ljava/util/Set<La/T;>;", module); !slices.Equal(got, want) {
			t.Errorf("module %d takes %v, want %v", module, got, want)
		}
	}
}
