package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestModules: `modules` reads the Gradle model, not a map: the modules of the changed files and
// those depending on them, a build file reaching all, and the errors of a missing or stale model.
func TestModules(t *testing.T) {
	root := t.TempDir()
	model := `{"version": 1, "variants": ["debug"], "modules": [
	  {"path": ":app", "dir": "app", "type": "application", "variants": {"debug": {"compile_deps": [":feature"], "runtime_deps": [":core", ":feature"], "test_deps": [":feature"]}}},
	  {"path": ":core", "dir": "core", "type": "jvm", "variants": {"main": {"compile_deps": [], "runtime_deps": [], "test_deps": []}}},
	  {"path": ":feature", "dir": "feature", "type": "library", "variants": {"debug": {"compile_deps": [":core"], "runtime_deps": [":core"], "test_deps": [":core", ":testkit"]}}},
	  {"path": ":testkit", "dir": "testkit", "type": "library", "variants": {"debug": {"compile_deps": [], "runtime_deps": [], "test_deps": []}}}]}`
	write := func(rel, text string) {
		os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755)
		os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644)
	}
	run := func(stdin string, args ...string) (string, int) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Dir, cmd.Env = root, append(os.Environ(), "CODEMAP_AS_MAIN=1")
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		code := 0
		if e, ok := err.(*exec.ExitError); ok {
			code = e.ExitCode()
		}
		return string(out), code
	}
	write("settings.gradle.kts", `include(":app")`)
	if out, code := run("", "modules", "core", "--json"); code != 2 || !strings.Contains(out, `"kind": "model"`) {
		t.Errorf("no model: exit %d\n%s", code, out)
	}
	write("build/codemap/gradle-model.json", model)

	type answer struct {
		Changed []struct {
			Module    string
			Files     []string
			TestsOnly bool `json:"tests_only"`
		}
		Affected []struct {
			Module, Kind string
			Depth        int
			Via          []string
			TestsOnly    bool `json:"tests_only"`
		}
		BuildFiles []string                        `json:"build_files"`
		NotCovered []struct{ Path, Reason string } `json:"not_covered"`
		Warnings   []string
	}
	ask := func(stdin string, args ...string) answer {
		t.Helper()
		out, code := run(stdin, append(append([]string{"modules"}, args...), "--json")...)
		var a answer
		if err := json.Unmarshal([]byte(out), &a); err != nil || code != 0 {
			t.Fatalf("modules %s: exit %d, %v\n%s", strings.Join(args, " "), code, err, out)
		}
		return a
	}
	affected := func(a answer) string {
		var parts []string
		for _, x := range a.Affected {
			parts = append(parts, x.Module+":"+x.Kind+":"+strings.Join(x.Via, ">"))
		}
		return strings.Join(parts, " ")
	}

	// a JVM module by its one variant; app by its runtime dependency, the fewest steps
	if got, want := affected(ask("", ":core")), "core:changed: app:runtime:core feature:compile:core"; got != want {
		t.Errorf(":core: %s, want %s", got, want)
	}
	a := ask("core/src/test/kotlin/T.kt\ntestkit/src/main/kotlin/K.kt\nREADME.md\n", "--files", "-")
	if got, want := affected(a), "core:changed: testkit:changed: feature:test:testkit"; got != want {
		t.Errorf("tests and a test helper: %s, want %s", got, want)
	}
	if len(a.Changed) != 2 || !a.Changed[0].TestsOnly || a.Changed[1].TestsOnly ||
		len(a.NotCovered) != 1 || a.NotCovered[0].Reason != "no_module" || len(a.Warnings) != 0 {
		t.Errorf("tests and a test helper: %+v", a)
	}
	a = ask("gradle/libs.versions.toml\n", "--files", "-")
	if len(a.Affected) != 4 || a.Affected[0].Kind != "build" || len(a.BuildFiles) != 1 {
		t.Errorf("a version catalog: %+v", a)
	}

	// the graph: every declared edge, app -> core implied by app -> feature -> core
	type graph struct {
		Roots []string
		Walk  string
		Nodes []struct{ Module string }
		Edges []struct {
			From, To, Kind string
			Implied        bool
		}
	}
	draw := func(args ...string) string {
		t.Helper()
		out, code := run("", append(append([]string{"modules", "--graph"}, args...), "--json")...)
		var gr graph
		if err := json.Unmarshal([]byte(out), &gr); err != nil || code != 0 {
			t.Fatalf("modules --graph %s: exit %d, %v\n%s", strings.Join(args, " "), code, err, out)
		}
		parts := []string{gr.Walk + ":" + strings.Join(gr.Roots, ",")}
		for _, n := range gr.Nodes {
			parts = append(parts, n.Module)
		}
		for _, e := range gr.Edges {
			x := e.From + ">" + e.To + ":" + e.Kind
			if e.Implied {
				x += ":implied"
			}
			parts = append(parts, x)
		}
		return strings.Join(parts, " ")
	}
	for _, c := range []struct{ args, want string }{
		{"", "all: app core feature testkit app>core:runtime:implied app>feature:compile feature>core:compile"},
		{"--tests", "all: app core feature testkit app>core:runtime:implied app>feature:compile feature>core:compile feature>testkit:test"},
		{"--tests feature", "out:feature core feature testkit feature>core:compile feature>testkit:test"},
		{"core --in --depth 1", "in:core app core feature app>core:runtime:implied app>feature:compile feature>core:compile"},
		{"feature --in", "in:feature app feature app>feature:compile"},
		// a test dependency ends the way: app depends on feature, not on what feature's tests use
		{"testkit --in --tests", "in:testkit feature testkit feature>testkit:test"},
	} {
		if got := draw(strings.Fields(c.args)...); got != c.want {
			t.Errorf("--graph %s:\n got %s\nwant %s", c.args, got, c.want)
		}
	}
	nodes := "flowchart TB\n  n1[[\"app\"]]\n  n2[\"core\"]\n  n3[\"feature\"]\n  n4[\"testkit\"]\n"
	if out, _ := run("", "modules", "--graph"); out != nodes+
		"  n1 --> n3\n  n3 --> n2\n  %% 1 dependency left out: another way leads there too (--all-edges draws it)\n" {
		t.Errorf("--graph:\n%s", out)
	}
	if out, _ := run("", "modules", "--graph", "--all-edges"); out != nodes+"  n1 -.-> n2\n  n1 --> n3\n  n3 --> n2\n" {
		t.Errorf("--graph --all-edges:\n%s", out)
	}
	for _, args := range []string{"modules --in", "modules --all-edges", "modules --graph --in", "modules --graph --depth 1", "modules --graph --files -", "modules --graph nope"} {
		if _, code := run("", strings.Fields(args)...); code != 2 {
			t.Errorf("%s: exit %d, want 2", args, code)
		}
	}

	// a build file changed since the model: a warning, with --strict exit 3 and no answer
	write("app/build.gradle.kts", "plugins {}")
	if a := ask("", "app"); len(a.Warnings) != 1 {
		t.Errorf("stale model: %+v", a)
	}
	if out, code := run("", "modules", "app", "--strict", "--json"); code != 3 || out != "" {
		t.Errorf("stale model --strict: exit %d\n%s", code, out)
	}
	if out, code := run("", "modules", "nope", "--json"); code != 2 || !strings.Contains(out, `"reason": "no_module"`) {
		t.Errorf("no module: exit %d\n%s", code, out)
	}
}

// TestModulesModels: a flavored variant takes a library's build type, an older model warns or fails,
// and a diff gives the files.
func TestModulesModels(t *testing.T) {
	project := func(model string) func(stdin string, args ...string) (string, int) {
		root := t.TempDir()
		os.WriteFile(filepath.Join(root, "settings.gradle.kts"), nil, 0o644)
		os.MkdirAll(filepath.Join(root, "build/codemap"), 0o755)
		os.WriteFile(filepath.Join(root, "build/codemap/gradle-model.json"), []byte(model), 0o644)
		return func(stdin string, args ...string) (string, int) {
			cmd := exec.Command(os.Args[0], append([]string{"modules"}, args...)...)
			cmd.Dir, cmd.Env, cmd.Stdin = root, append(os.Environ(), "CODEMAP_AS_MAIN=1"), strings.NewReader(stdin)
			out, err := cmd.Output()
			code := 0
			if e, ok := err.(*exec.ExitError); ok {
				code = e.ExitCode()
			}
			return string(out), code
		}
	}
	flavored := project(`{"version": 1, "variants": ["debug", "freeDebug"], "modules": [
	  {"path": ":app", "dir": "app", "type": "application", "variants": {"freeDebug": {"compile_deps": [":lib"], "runtime_deps": [":lib"]}}},
	  {"path": ":lib", "dir": "lib", "type": "library", "variants": {"debug": {"compile_deps": [], "runtime_deps": []}}}]}`)
	diff := "diff --git a/lib/src/main/A.kt b/lib/src/main/A.kt\n--- a/lib/src/main/A.kt\n+++ b/lib/src/main/A.kt\n@@ -1 +1 @@\n-a\n+b\n"
	out, code := flavored(diff, "--variant", "freeDebug", "--diff", "-")
	if code != 0 || !strings.Contains(out, "app                                      compile <- lib") ||
		!strings.Contains(out, "lib                                      1 file") {
		t.Errorf("freeDebug takes lib's debug: exit %d\n%s", code, out)
	}
	// written by a script before the tests' dependencies: a warning
	if out, code := flavored("", "--variant", "freeDebug", "lib", "--json"); code != 0 || !strings.Contains(out, "no dependencies of the tests") {
		t.Errorf("no test_deps: exit %d\n%s", code, out)
	}
	// before the modules' dependencies: no answer
	old := project(`{"version": 1, "variants": ["debug"], "modules": [{"path": ":app", "dir": "app", "type": "application", "variants": {"debug": {}}}]}`)
	if out, code := old("", "app", "--json"); code != 2 || !strings.Contains(out, `"kind": "model"`) {
		t.Errorf("no deps: exit %d\n%s", code, out)
	}
}
