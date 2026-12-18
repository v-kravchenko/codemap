package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, text string) string {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ConfigFile), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestConfigMerge(t *testing.T) {
	c, err := LoadConfig(writeConfig(t, `
version: 1
extends: [android]
variant: googleDebug
changes: {base: [origin/develop]}
screens:
  fragment_bases: [com.example.BaseFragment]
nav_path: {costs: {push: 50}}
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Variant != "googleDebug" || c.NavPath.Costs.Push != 50 || c.NavPath.Costs.Own != 1 {
		t.Errorf("scalars: variant %s, costs %+v", c.Variant, c.NavPath.Costs)
	}
	if !slices.Equal(c.Changes.Base, []string{"origin/develop"}) {
		t.Errorf("changes.base must replace the preset's: %v", c.Changes.Base)
	}
	if !slices.Equal(c.Screens.FragmentBases, []string{"androidx.fragment.app.Fragment", "com.example.BaseFragment"}) {
		t.Errorf("fragment_bases must add up: %v", c.Screens.FragmentBases)
	}
}

func TestConfigErrors(t *testing.T) {
	for text, want := range map[string]string{
		"version: 1\nscreen: {}\n":                      "field screen not found",
		"version: 2\n":                                  "version must be 1",
		"version: 1\nextends: [koin]\n":                 `unknown preset "koin"`,
		"version: 1\nnavigation: {open: [navigate]}\n":  "is not Class.member",
		"version: 1\nscreens: {layout_pattern: '(x'}\n": "screens.layout_pattern",
	} {
		_, err := LoadConfig(writeConfig(t, text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
}

func TestConfigDefaults(t *testing.T) {
	c, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Extends, defaultExtends) || c.Variant != "debug" {
		t.Errorf("defaults: %+v", c)
	}
}

// A project without codemap.yml gets the presets of the libraries its build files name, and a file that
// names no variant the model's app's debug one (0043).
func TestConfigFound(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"settings.gradle.kts":       "include(\":app\", \":catalog\")",
		"gradle/libs.versions.toml": `nav3 = { group = "androidx.navigation3", name = "navigation3-runtime" }`,
		"app/build.gradle.kts":      `dependencies { implementation("com.google.dagger:dagger-android:2.60") }`,
		"app/src/main/Nav.kt":       "androidx.navigation3 in a source is not a build file",
		"build/x/build.gradle":      "",
		ModelFile: `{"modules": [
			{"path": ":app", "type": "application", "variants": {"prodDebug": {"runtime_deps": [":a", ":b"]}, "demoDebug": {"runtime_deps": [":a", ":b"]}, "demoRelease": {}}},
			{"path": ":catalog", "type": "application", "variants": {"debug": {"runtime_deps": [":a"]}}},
			{"path": ":lib", "type": "library", "variants": {"debug": {"runtime_deps": [":a", ":b", ":c"]}}}]}`,
	}
	for rel, text := range files {
		os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755)
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"android", "nav2-compose", "dagger-android", "nav3"}; !slices.Equal(c.Extends, want) || c.Variant != "demoDebug" {
		t.Errorf("found: presets %v, variant %s", c.Extends, c.Variant)
	}
	if p, _ := SnapshotPath(root, "", ""); filepath.Base(p) != "app-demoDebug.snap" || c.App != ":app" {
		t.Errorf("snapshot %s, app %s", p, c.App)
	}
	// another app: its own debug variant, by Gradle path with or without the colon; an app the model has not is an error
	for _, a := range []string{"catalog", ":catalog"} {
		if p, _ := SnapshotPath(root, a, ""); filepath.Base(p) != "catalog-debug.snap" {
			t.Errorf("%s: snapshot %s", a, p)
		}
	}
	if _, err := SnapshotPath(root, "lib", ""); err == nil || !strings.Contains(err.Error(), "apps: :app, :catalog") {
		t.Errorf("no app: %v", err)
	}
	// a variant the file names wins; its presets are its own
	os.WriteFile(filepath.Join(root, ConfigFile), []byte("version: 1\nextends: [android]\nvariant: prodDebug\n"), 0o644)
	if c, _ = LoadConfig(root); !slices.Equal(c.Extends, []string{"android"}) || c.Variant != "prodDebug" {
		t.Errorf("file: presets %v, variant %s", c.Extends, c.Variant)
	}
	// naming the app the file's variant is of keeps it: build and the queries name one map
	for _, a := range []string{"", "app", ":app"} {
		if p, _ := SnapshotPath(root, a, ""); filepath.Base(p) != "app-prodDebug.snap" {
			t.Errorf("%q: snapshot %s", a, p)
		}
		if _, v, _ := Pick(root, a, "", c.App, c.Variant); v != "prodDebug" {
			t.Errorf("%q: variant %s", a, v)
		}
	}
	os.WriteFile(filepath.Join(root, ConfigFile), []byte("version: 1\nextends: [android]\n"), 0o644)
	if c, _ = LoadConfig(root); c.Variant != "demoDebug" {
		t.Errorf("file with no variant: %s", c.Variant)
	}
	// the file's app takes its variant; another app named takes its own
	os.WriteFile(filepath.Join(root, ConfigFile), []byte("version: 1\napp: catalog\nvariant: release\n"), 0o644)
	if c, _ = LoadConfig(root); c.App != ":catalog" || c.Variant != "release" {
		t.Errorf("file's app: %s %s", c.App, c.Variant)
	}
	if a, v, _ := Pick(root, "app", "", c.App, c.Variant); a != ":app" || v != "demoDebug" {
		t.Errorf("another app: %s %s", a, v)
	}
	// the file name is the whole Gradle path, as the APK's starts with the project's name
	if n := SnapshotName(":samples:demo", "debug"); n != "samples-demo-debug.snap" {
		t.Errorf("nested app: %s", n)
	}
}

func TestMemberPattern(t *testing.T) {
	re := alternatives([]string{memberPattern("com.example.nav.*.screen*"), memberPattern("com.example.Nav$To.<init>")})
	for s, want := range map[string]bool{
		"com/example/nav/NavKt.screen":             true,
		"com/example/nav/NavKt.screenArgs$default": true,
		"com/example/nav/sub/NavKt.screen":         false,
		"com/example/Nav$To.<init>":                true,
		"com/example/NavXTo.<init>":                false,
	} {
		if re.MatchString(s) != want {
			t.Errorf("%s: want %v", s, want)
		}
	}
}

// TestSchemaCoversConfig: every key of Config is in codemap.schema.json and the other way round.
func TestSchemaCoversConfig(t *testing.T) {
	var schema map[string]any
	if err := json.Unmarshal(configSchema, &schema); err != nil {
		t.Fatal(err)
	}
	var fromSchema, fromType []string
	var walkSchema func(prefix string, s map[string]any)
	walkSchema = func(prefix string, s map[string]any) {
		props, _ := s["properties"].(map[string]any)
		for k, v := range props {
			fromSchema = append(fromSchema, prefix+k)
			walkSchema(prefix+k+".", v.(map[string]any))
		}
	}
	walkSchema("", schema)
	var walkType func(prefix string, t reflect.Type)
	walkType = func(prefix string, t reflect.Type) {
		for i := range t.NumField() {
			f := t.Field(i)
			k, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
			fromType = append(fromType, prefix+k)
			if f.Type.Kind() == reflect.Struct {
				walkType(prefix+k+".", f.Type)
			}
		}
	}
	walkType("", reflect.TypeOf(Config{}))
	slices.Sort(fromSchema)
	slices.Sort(fromType)
	if !slices.Equal(fromSchema, fromType) {
		t.Errorf("schema keys %v\nConfig keys %v", fromSchema, fromType)
	}
	presets := schema["properties"].(map[string]any)["extends"].(map[string]any)["items"].(map[string]any)["enum"]
	var names []string
	for _, p := range presets.([]any) {
		names = append(names, p.(string))
	}
	if !slices.Equal(names, presetNames()) {
		t.Errorf("schema presets %v, embedded %v", names, presetNames())
	}
}

func TestPresetsLoad(t *testing.T) {
	for _, name := range presetNames() {
		c, err := preset(name, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.compile(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
