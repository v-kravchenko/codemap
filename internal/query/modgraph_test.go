package query

import (
	"fmt"
	"strings"
	"testing"
)

// app -> feature (compile) -> core (runtime); feature's tests use testkit, testkit uses core.
func modTestNodes() []*modNode {
	return []*modNode{
		{dir: "app", path: ":app", typ: "application", compile: []string{":feature"}, runtime: []string{":feature"}, testDeps: []string{}},
		{dir: "core", path: ":core", typ: "library", compile: []string{}, runtime: []string{}, testDeps: []string{}},
		{dir: "feature", path: ":feature", typ: "library", compile: []string{}, runtime: []string{":core"}, testDeps: []string{":testkit"}},
		{dir: "other", path: ":other", typ: "library", compile: []string{}, runtime: []string{}, testDeps: []string{}},
		{dir: "testkit", path: ":testkit", typ: "library", compile: []string{":core"}, runtime: []string{":core"}, testDeps: []string{}},
	}
}

func reachString(reach map[string]modReach) string {
	var parts []string
	for _, d := range []string{"app", "core", "feature", "other", "testkit"} {
		if r, ok := reach[d]; ok {
			parts = append(parts, fmt.Sprintf("%s:%s/%d/%s/%v", d, r.kind, r.depth, strings.Join(r.via, ">"), r.tests))
		}
	}
	return strings.Join(parts, " ")
}

func TestModReach(t *testing.T) {
	for _, c := range []struct {
		name    string
		changed map[string]*modChange
		all     bool
		want    string
	}{
		{"code goes up by compile and runtime dependencies", map[string]*modChange{"core": {}}, false,
			"app:compile/2/core>feature/false core:changed/0//false feature:runtime/1/core/false testkit:compile/1/core/false"},
		{"a test helper reaches the tests of its users alone", map[string]*modChange{"testkit": {}}, false,
			"feature:test/1/testkit/true testkit:changed/0//false"},
		{"a change to tests goes nowhere", map[string]*modChange{"core": {tests: true}}, false,
			"core:changed/0//true"},
		{"a module changed in its tests goes on by the code reaching it", map[string]*modChange{"core": {}, "feature": {tests: true}}, false,
			"app:compile/2/core>feature/false core:changed/0//false feature:runtime/1/core/false testkit:compile/1/core/false"},
		{"a build file reaches every module", map[string]*modChange{"other": {tests: true}}, true,
			"app:build/0//false core:build/0//false feature:build/0//false other:build/0//false testkit:build/0//false"},
	} {
		if got := reachString(modReachOf(modTestNodes(), c.changed, c.all)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

func TestTestSource(t *testing.T) {
	for rel, want := range map[string]bool{"src/test/kotlin/A.kt": true, "src/androidTestDebug/A.kt": true,
		"src/testDebug/A.kt": true, "src/testFixtures/kotlin/A.kt": false, "src/main/kotlin/test/A.kt": false,
		"build.gradle.kts": false} {
		if got := testSource(rel); got != want {
			t.Errorf("%s: %v, want %v", rel, got, want)
		}
	}
}

func TestModOwning(t *testing.T) {
	nodes := []*modNode{{dir: ""}, {dir: "feature"}, {dir: "feature/impl"}, {dir: "feature-x"}}
	for path, want := range map[string]string{"feature/impl/src/A.kt": "feature/impl", "feature/build.gradle": "feature",
		"feature-x/A.kt": "feature-x", "docs/a.md": "-"} {
		got := "-"
		if n := modOwning(nodes, path); n != nil {
			got = n.dir
		}
		if got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}
