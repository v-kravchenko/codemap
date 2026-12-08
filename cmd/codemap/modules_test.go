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
	  {"path": ":app", "dir": "app", "type": "application", "variants": {"debug": {"compile_deps": [":feature"], "runtime_deps": [":feature"], "test_deps": [":feature"]}}},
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

	// a JVM module by its one variant; app by way of feature
	if got, want := affected(ask("", ":core")), "core:changed: feature:compile:core app:compile:core>feature"; got != want {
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
