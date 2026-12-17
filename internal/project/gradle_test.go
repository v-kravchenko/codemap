package project

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestGradleScript runs the model script on a copy of the fixture app with a JVM module added: once as
// init runs it, once as the hook with isolated projects and the configuration cache on (decisions/0042),
// and once more from the cache. It runs Gradle, so only when CODEMAP_GRADLE_TEST names the Gradle
// command (`gw`, `./gradlew`) and an Android SDK is there; the first run downloads the fixture's plugins.
func TestGradleScript(t *testing.T) {
	gradle := strings.Fields(os.Getenv("CODEMAP_GRADLE_TEST"))
	if len(gradle) == 0 {
		t.Skip("runs Gradle: set CODEMAP_GRADLE_TEST to the Gradle command")
	}
	src, _ := filepath.Abs("../../testdata/navapp")
	if os.Getenv("ANDROID_HOME") == "" && !fileExists(filepath.Join(src, "local.properties")) {
		t.Skip("needs an Android SDK: ANDROID_HOME or testdata/navapp/local.properties")
	}
	root := t.TempDir()
	copyFixture(t, src, root)
	writeFiles(t, root, map[string]string{"lib/build.gradle.kts": "plugins { `java-library` }\n" +
		// the build script's own afterEvaluate runs before the module is described
		"afterEvaluate { sourceSets[\"main\"].java.srcDir(\"gen\") }\n",
		"lib/src/main/java/lib/Lib.java": "package lib; public class Lib {}\n"})
	appendFile(t, root, "settings.gradle.kts", "\ninclude(\":lib\")\n")
	appendFile(t, root, "app/build.gradle.kts", "\ndependencies { implementation(project(\":lib\")) }\n")
	run := func(args ...string) string {
		cmd := exec.Command(gradle[0], append(gradle[1:], args...)...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", strings.Join(gradle, " "), strings.Join(args, " "), err, out)
		}
		return string(out)
	}

	script, initOut := filepath.Join(t.TempDir(), "codemap.gradle"), filepath.Join(root, "init-model.json")
	if err := os.WriteFile(script, GradleScript, 0o644); err != nil {
		t.Fatal(err)
	}
	run(initArgs(script, initOut)...)
	initModel := readFile(t, initOut)

	writeFiles(t, root, map[string]string{"gradle/codemap.gradle": string(GradleScript)})
	appendFile(t, root, "settings.gradle.kts", "apply(from = \"gradle/codemap.gradle\")\n")
	// under the name of Gradle 9.7 and the older one
	appendFile(t, root, "gradle.properties", "\norg.gradle.isolated-projects=true\norg.gradle.unsafe.isolated-projects=true\n")
	hookOut := filepath.Join(root, "build/codemap/gradle-model.json")
	run("help", "-q")
	if hook := readFile(t, hookOut); hook != initModel {
		t.Errorf("the hook's model under isolated projects differs from init's:\n%s\ninit:\n%s", hook, initModel)
	}
	os.Remove(hookOut)
	// a cache hit configures nothing: the hook still builds, and writes no model until a compile
	if out := run("help"); !strings.Contains(out, "Isolated Projects") || !strings.Contains(out, "Reusing configuration cache") {
		t.Errorf("no configuration cache hit under isolated projects:\n%s", out)
	}

	var m struct {
		Variants []string
		Modules  []struct {
			Path, Dir, Type string
			Variants        map[string]struct {
				Classes      []string
				CompileTasks []string `json:"compile_tasks"`
				RuntimeDeps  []string `json:"runtime_deps"`
				Sources      []string
			}
		}
	}
	if err := json.Unmarshal([]byte(initModel), &m); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Variants, []string{"debug", "release"}) || len(m.Modules) != 2 {
		t.Fatalf("variants %v, %d modules:\n%s", m.Variants, len(m.Modules), initModel)
	}
	app, lib := m.Modules[0], m.Modules[1]
	debug, main := app.Variants["debug"], lib.Variants["main"]
	for _, c := range []struct {
		what string
		ok   bool
	}{
		{"app", app.Path == ":app" && app.Type == "application"},
		{"app's compile tasks", slices.Equal(debug.CompileTasks, []string{":app:compileDebugKotlin", ":app:compileDebugJavaWithJavac"})},
		{"app's classes", len(debug.Classes) == 2},
		{"app's sources", slices.Contains(debug.Sources, "app/src/main/kotlin") && slices.Contains(debug.Sources, "app/src/debug/kotlin")},
		{"app's dependency on lib", slices.Equal(debug.RuntimeDeps, []string{":lib"})},
		{"lib", lib.Path == ":lib" && lib.Type == "jvm"},
		{"lib's compile tasks", slices.Contains(main.CompileTasks, ":lib:compileJava")},
		{"lib's sources", slices.Contains(main.Sources, "lib/src/main/java") && slices.Contains(main.Sources, "lib/gen")},
	} {
		if !c.ok {
			t.Errorf("%s: wrong in\n%s", c.what, initModel)
		}
	}
}

// copyFixture: the fixture's sources and Gradle files, not what its builds left
func copyFixture(t *testing.T, src, dst string) {
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			if rel == "crash" || slices.Contains([]string{"build", ".gradle", ".kotlin"}, d.Name()) {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if rel == "classes.zip" || rel == "codemap.yml" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, _ := d.Info()
		return os.WriteFile(filepath.Join(dst, rel), data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func appendFile(t *testing.T, root, rel, text string) {
	f, err := os.OpenFile(filepath.Join(root, rel), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, p string) string {
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
