package project

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	for rel, text := range files {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFilesSha1(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"settings.gradle": "include ':a'", "a/build.gradle": "android {}", "a/src/main/A.kt": "class A",
		"build-logic/settings.gradle": "", "build-logic/src/main/kotlin/Conv.kt": "class Conv",
	})
	h := buildFilesSha1(root)
	writeFiles(t, root, map[string]string{"a/src/main/A.kt": "class A2", "a/build/x.gradle": "x"})
	if buildFilesSha1(root) != h {
		t.Error("sources and build outputs must not change the hash")
	}
	for rel, text := range map[string]string{"a/build.gradle": "android { flavors }",
		"build-logic/src/main/kotlin/Conv.kt": "class Conv2", "gradle/libs.versions.toml": "[versions]"} {
		writeFiles(t, root, map[string]string{rel: text})
		if buildFilesSha1(root) == h {
			t.Errorf("%s must change the hash", rel)
		}
		h = buildFilesSha1(root)
	}
}

func TestModelModules(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"settings.gradle": "", "b/build.gradle": "", "a/x/build.gradle": "",
		"a/x/build/classes/C.class": "", "b/build/classes/C.class": "", "a-b/build.gradle": "",
		"a-b/src/main/kotlin/A.kt": "", "c/build.gradle": "", "c/build/classes/.keep": "", "c/src/main/kotlin/C.kt": "",
		"d/build.gradle": "", "d/src/main/res/values/v.xml": ""})
	v := func(dir string) map[string]ModelVariant {
		return map[string]ModelVariant{"debug": {Classes: []string{dir + "/build/classes"},
			CompileTasks: []string{":" + dir + ":compileDebugKotlin"}, Sources: []string{dir + "/src/main/kotlin"},
			Res: []string{dir + "/src/main/res"}}}
	}
	m := &ProjectModel{Version: 1, Variants: []string{"debug"}, Modules: []ModelModule{
		{Path: ":b", Dir: "b", Variants: v("b")}, {Path: ":a-b", Dir: "a-b", Variants: v("a-b")},
		{Path: ":a:x", Dir: "a/x", Variants: v("a/x")}, {Path: ":c", Dir: "c", Variants: v("c")},
		{Path: ":d", Dir: "d", Variants: v("d")}}}
	m.Generated.InputsSha1 = buildFilesSha1(root)
	mods, missing, _, err := ModelModules(root, m, "", "debug")
	if err != nil {
		t.Fatal(err)
	}
	dirs := func(mods []Module) []string {
		var out []string
		for _, x := range mods {
			out = append(out, x.Dir)
		}
		return out
	}
	if !slices.Equal(dirs(mods), []string{"a/x", "b", "c"}) { // a-b, d not compiled; the tree walk order
		t.Errorf("modules %v", dirs(mods))
	}
	// a-b and c have sources and no class file; d has none to compile
	if !slices.Equal(dirs(missing), []string{"a-b", "c"}) {
		t.Errorf("missing %v", dirs(missing))
	}
	if got := MissingJSON(root, missing); got != `[{"module":"a-b","class_dirs":["a-b/build/classes"]},{"module":"c","class_dirs":["c/build/classes"]}]` {
		t.Errorf("MissingJSON %s", got)
	}
	if _, _, _, err := ModelModules(root, m, "", "release"); err == nil || !strings.Contains(err.Error(), `no variant "release"`) {
		t.Errorf("unknown variant: %v", err)
	}
	writeFiles(t, root, map[string]string{"b/build.gradle": "changed"})
	if _, _, _, err := ModelModules(root, m, "", "debug"); err == nil || !strings.Contains(err.Error(), "run `codemap init`") {
		t.Errorf("changed build files: %v", err)
	}
}

// TestModelModulesAppGraph: with the dependencies in the model, a module no app depends on (a test
// helper) is not missing, and the hint compiles the app instead of each module its compilation compiles.
func TestModelModulesAppGraph(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"settings.gradle": "", "app/build/classes/A.class": ""}
	for _, d := range []string{"app", "lib", "rt", "testing"} {
		files[d+"/build.gradle"], files[d+"/src/main/kotlin/K.kt"] = "", ""
	}
	writeFiles(t, root, files)
	mod := func(dir, typ string, compile, runtime []string) ModelModule {
		return ModelModule{Path: ":" + dir, Dir: dir, Type: typ, Variants: map[string]ModelVariant{"debug": {
			Classes: []string{dir + "/build/classes"}, Sources: []string{dir + "/src/main/kotlin"},
			CompileTasks: []string{":" + dir + ":compileDebugKotlin", ":" + dir + ":compileDebugJavaWithJavac"},
			CompileDeps:  compile, RuntimeDeps: runtime}}}
	}
	m := &ProjectModel{Version: 1, Variants: []string{"debug"}, Modules: []ModelModule{
		mod("app", "application", []string{":lib"}, []string{":lib", ":rt"}), mod("lib", "library", []string{}, []string{}),
		mod("rt", "library", []string{}, []string{}), mod("testing", "library", []string{":lib"}, []string{":lib"})}}
	m.Generated.InputsSha1 = buildFilesSha1(root)
	r, w, _ := os.Pipe()
	stderr := os.Stderr
	os.Stderr = w
	_, missing, _, err := ModelModules(root, m, "", "debug")
	os.Stderr = stderr
	w.Close()
	log, _ := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, x := range missing {
		dirs = append(dirs, x.Dir)
	}
	if !slices.Equal(dirs, []string{"lib", "rt"}) {
		t.Errorf("missing %v", dirs)
	}
	// lib compiles with the app; rt, at runtime only, by its own tasks
	want := "warning: 2 modules not compiled, left out of the map: run ./gradlew :app:compileDebugKotlin " +
		":app:compileDebugJavaWithJavac :rt:compileDebugKotlin :rt:compileDebugJavaWithJavac\n"
	if string(log) != want {
		t.Errorf("hint %q", log)
	}
	// a model without dependencies (a hook's older script): every module counts
	for i := range m.Modules {
		v := m.Modules[i].Variants["debug"]
		v.CompileDeps, v.RuntimeDeps = nil, nil
		m.Modules[i].Variants["debug"] = v
	}
	if _, missing, _, _ := ModelModules(root, m, "", "debug"); len(missing) != 3 {
		t.Errorf("without dependencies: %d missing, want 3", len(missing))
	}
}

func TestResDirsOf(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"m/src/main/res-z", "m/src/main/res", "m/src/debug/res"} {
		os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	got := resDirsOf(root, []string{"m/src/main/res-z", "m/src/main/res", "m/src/main/gone", "m/src/debug/res"})
	if want := []string{"m/src/main/res", "m/src/main/res-z", "m/src/debug/res"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestImportGradleModel(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"settings.gradle": "include ':a'", "a/build.gradle": ""})
	raw := `{"version": 1, "generated": {"gradle": "9.1"}, "variants": ["debug"], "modules": [{"path": ":a", "dir": "a"}]}`
	writeFiles(t, root, map[string]string{gradleModelFile: raw})
	old := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(root, "a/build.gradle"), old, old)
	m, err := LoadModel(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Modules) != 1 || m.Generated.InputsSha1 != buildFilesSha1(root) {
		t.Errorf("imported model %+v", m)
	}
	// a build file changed after the build wrote the model: not imported, the stale check tells
	os.Remove(filepath.Join(root, modelFile))
	writeFiles(t, root, map[string]string{"a/build.gradle": "android {}"})
	later := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(root, "a/build.gradle"), later, later)
	if _, err := LoadModel(root); !os.IsNotExist(err) {
		t.Errorf("model of an older configuration imported: %v", err)
	}
}

// TestBuildWide: a file outside the modules that decides the build of all of them.
func TestBuildWide(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "build-logic", "src"), 0o755)
	os.WriteFile(filepath.Join(root, "build-logic", "settings.gradle.kts"), nil, 0o644)
	for rel, want := range map[string]bool{"settings.gradle.kts": true, "build.gradle": true,
		"gradle/libs.versions.toml": true, "gradle.properties": true, "gradle/wrapper/gradle-wrapper.properties": true,
		"buildSrc/src/main/kotlin/Conventions.kt": true, "build-logic/src/Plugin.kt": true,
		"README.md": false, "docs/build.md": false, ".github/workflows/ci.yml": false} {
		if got := BuildWide(root, rel); got != want {
			t.Errorf("%s: %v, want %v", rel, got, want)
		}
	}
}

// TestModelModulesFlavored: an app's flavored variant takes a library's build type and a JVM module's
// main, as the Android Gradle plugin matches them, so build leaves out no library without flavors;
// another app's debug is no part of it.
func TestModelModulesFlavored(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"settings.gradle": ""}
	for _, d := range []string{"app", "lib", "kt", "dim", "other"} {
		files[d+"/build.gradle"], files[d+"/build/classes/C.class"] = "", ""
	}
	writeFiles(t, root, files)
	v := func(dir string, deps []string) ModelVariant {
		return ModelVariant{Classes: []string{dir + "/build/classes"}, CompileDeps: deps, RuntimeDeps: deps}
	}
	// :dim has a flavor dimension the app lacks (missingDimensionStrategy): no variant matches
	m := &ProjectModel{Version: 1, Variants: []string{"freeDebug", "paidDebug"}, Modules: []ModelModule{
		{Path: ":app", Dir: "app", Type: "application", Variants: map[string]ModelVariant{
			"freeDebug": v("app", []string{":lib", ":kt", ":dim"}), "paidDebug": v("app", []string{":lib", ":kt"})}},
		{Path: ":lib", Dir: "lib", Type: "library", Variants: map[string]ModelVariant{
			"debug": v("lib", []string{}), "release": v("lib/release", []string{})}},
		{Path: ":dim", Dir: "dim", Type: "library", Variants: map[string]ModelVariant{"fullDebug": v("dim", []string{})}},
		{Path: ":kt", Dir: "kt", Type: "jvm", Variants: map[string]ModelVariant{"main": v("kt", []string{})}},
		{Path: ":other", Dir: "other", Type: "application", Variants: map[string]ModelVariant{"debug": v("other", []string{":lib"})}}}}
	m.Generated.InputsSha1 = buildFilesSha1(root)
	mods, missing, unmatched, err := ModelModules(root, m, "", "freeDebug")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(unmatched, []string{":dim"}) {
		t.Errorf("unmatched %v", unmatched)
	}
	var got []string
	for _, x := range mods {
		got = append(got, x.Dir+"="+strings.Join(x.ClassDirs, ","))
	}
	want := []string{"app=" + filepath.Join(root, "app/build/classes"), "kt=" + filepath.Join(root, "kt/build/classes"),
		"lib=" + filepath.Join(root, "lib/build/classes")}
	if !slices.Equal(got, want) || len(missing) != 0 {
		t.Errorf("modules %v, missing %d", got, len(missing))
	}
}

// TestModelModulesApps: a map is of one app: its modules, its dynamic features and the modules no app
// takes, not the modules only another app of the same variant takes (two apps may have classes of one
// name); its variants are the app's (0050).
func TestModelModulesApps(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"settings.gradle": ""}
	dirs := []string{"app", "feature", "shared", "one", "two", "other", "helper"}
	for _, d := range dirs {
		files[d+"/build.gradle"], files[d+"/build/classes/C.class"] = "", ""
	}
	writeFiles(t, root, files)
	v := func(dir string, deps ...string) ModelVariant {
		deps = append([]string{}, deps...)
		return ModelVariant{Classes: []string{dir + "/build/classes"}, CompileDeps: deps, RuntimeDeps: deps}
	}
	mod := func(path, typ string, vs map[string]ModelVariant) ModelModule {
		return ModelModule{Path: ":" + path, Dir: path, Type: typ, Variants: vs}
	}
	m := &ProjectModel{Version: 1, Variants: []string{"debug", "freeDebug"}, Modules: []ModelModule{
		mod("app", "application", map[string]ModelVariant{"debug": v("app", ":shared", ":one")}),
		mod("feature", "dynamic-feature", map[string]ModelVariant{"debug": v("feature", ":app")}),
		mod("other", "application", map[string]ModelVariant{"debug": v("other", ":shared", ":two"), "freeDebug": v("other", ":shared")}),
		mod("shared", "library", map[string]ModelVariant{"debug": v("shared")}),
		mod("one", "library", map[string]ModelVariant{"debug": v("one")}),
		mod("two", "library", map[string]ModelVariant{"debug": v("two")}),
		mod("helper", "library", map[string]ModelVariant{"debug": v("helper", ":shared")})}}
	m.Generated.InputsSha1 = buildFilesSha1(root)
	for app, want := range map[string]string{"app": "app feature helper one shared", ":other": "helper other shared two",
		"": "app feature helper one other shared two"} {
		mods, _, _, err := ModelModules(root, m, app, "debug")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, x := range mods {
			got = append(got, x.Dir)
		}
		if slices.Sort(got); strings.Join(got, " ") != want {
			t.Errorf("%q: %v, want %s", app, got, want)
		}
	}
	if _, _, _, err := ModelModules(root, m, "app", "freeDebug"); err == nil || !strings.Contains(err.Error(), "(variants: debug)") {
		t.Errorf("a variant of another app: %v", err)
	}
}

// TestAppVariants: the variants a map can be of are the apps', not a JVM module's main or a library's
// own; with no app, the libraries'.
func TestAppVariants(t *testing.T) {
	mod := func(typ string, names ...string) ModelModule {
		vs := map[string]ModelVariant{}
		for _, n := range names {
			vs[n] = ModelVariant{}
		}
		return ModelModule{Type: typ, Variants: vs}
	}
	all := []string{"benchmarkRelease", "debug", "main", "release"}
	for _, c := range []struct {
		mods []ModelModule
		want string
	}{
		{[]ModelModule{mod("application", "debug", "release"), mod("library", "debug", "benchmarkRelease"), mod("jvm", "main")}, "debug release"},
		{[]ModelModule{mod("library", "debug", "release"), mod("jvm", "main")}, "debug release"},
		{[]ModelModule{mod("jvm", "main")}, strings.Join(all, " ")},
	} {
		if got := strings.Join(appVariants(ProjectModel{Variants: all, Modules: c.mods}), " "); got != c.want {
			t.Errorf("%v: %s, want %s", c.mods, got, c.want)
		}
	}
}

// TestLoadModelVariants: a model an older script wrote lists a JVM module's main among its variants;
// read, it has the apps' only, so `--variant main` is an error.
func TestLoadModelVariants(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{modelFile: `{"version": 1, "variants": ["debug", "main", "release"], "modules": [
		{"path": ":app", "dir": "app", "type": "application", "variants": {"debug": {}, "release": {}}},
		{"path": ":kt", "dir": "kt", "type": "jvm", "variants": {"main": {}}}]}`})
	m, err := LoadModel(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Variants, []string{"debug", "release"}) {
		t.Errorf("variants %v", m.Variants)
	}
}

// TestDebugOnly: a module only the debug variant of the app takes (`debugImplementation`) is
// debug-only, through what it brings too; with no release counterpart nothing is.
func TestDebugOnly(t *testing.T) {
	v := func(deps ...string) ModelVariant {
		deps = append([]string{}, deps...) // nil is a model with no dependencies
		return ModelVariant{CompileDeps: deps, RuntimeDeps: deps}
	}
	m := &ProjectModel{Variants: []string{"freeDebug", "freeRelease", "paidDebug"}, Modules: []ModelModule{
		{Path: ":app", Dir: "app", Type: "application", Variants: map[string]ModelVariant{
			"freeDebug": v(":lib", ":testmanifest"), "freeRelease": v(":lib"), "paidDebug": v(":lib", ":testmanifest")}},
		{Path: ":lib", Dir: "lib", Type: "library", Variants: map[string]ModelVariant{"debug": v(), "release": v()}},
		{Path: ":testmanifest", Dir: "ui/testmanifest", Type: "library", Variants: map[string]ModelVariant{
			"debug": v(":drawer"), "release": v(":drawer")}},
		{Path: ":drawer", Dir: "drawer", Type: "library", Variants: map[string]ModelVariant{"debug": v(), "release": v()}}}}
	if got := DebugOnly(m, "", "freeDebug"); !slices.Equal(got, []string{"drawer", "ui/testmanifest"}) {
		t.Errorf("freeDebug: %v", got)
	}
	for _, variant := range []string{"paidDebug", "freeRelease"} {
		if got := DebugOnly(m, "", variant); got != nil {
			t.Errorf("%s: %v, want none", variant, got)
		}
	}
	// a sample taking the drawer in its release: still debug-only for the app, not for every app
	m.Modules = append(m.Modules, ModelModule{Path: ":sample", Dir: "sample", Type: "application",
		Variants: map[string]ModelVariant{"freeDebug": v(":drawer"), "freeRelease": v(":drawer")}})
	if got := DebugOnly(m, ":app", "freeDebug"); !slices.Equal(got, []string{"drawer", "ui/testmanifest"}) {
		t.Errorf(":app: %v", got)
	}
	if got := DebugOnly(m, "", "freeDebug"); !slices.Equal(got, []string{"ui/testmanifest"}) {
		t.Errorf("any app: %v", got)
	}
}
