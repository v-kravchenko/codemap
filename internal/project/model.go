package project

import (
	"cmp"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/util"
)

// modelFile: what Gradle says of the build (modules, and for each variant its class, source and
// resource directories), written by `codemap init`. With it the build reads no Gradle file and
// guesses no directory; without it the modules are found by walking the tree (build.class_dirs).
const modelFile = config.ModelFile

// gradleModelFile: the model as the hook of a project's build writes it on each configuration
// (codemap.gradle); LoadModel takes it over when it is newer than the build files.
const gradleModelFile = "build/codemap/gradle-model.json"

// GradleScript: both the init script of `codemap init` and the hook `codemap wrapper` writes.
//
//go:embed codemap.gradle
var GradleScript []byte

type ProjectModel struct {
	Version   int `json:"version"`
	Generated struct {
		Gradle     string `json:"gradle"`
		InputsSha1 string `json:"inputs_sha1"`
	} `json:"generated"`
	Variants []string      `json:"variants"`
	Modules  []ModelModule `json:"modules"`
}

type ModelModule struct {
	Path     string                  `json:"path"`
	Dir      string                  `json:"dir"`
	Type     string                  `json:"type"`
	Variants map[string]ModelVariant `json:"variants"`
}

type ModelVariant struct {
	SourceSets   []string `json:"source_sets"`
	Classes      []string `json:"classes"`
	CompileTasks []string `json:"compile_tasks"`
	Sources      []string `json:"sources"`
	Res          []string `json:"res"`
	Manifests    []string `json:"manifests"`
	// the Gradle paths of the modules it depends on; nil in a model of a script before them (a
	// hook's older copy): every module then counts
	CompileDeps []string `json:"compile_deps"`
	RuntimeDeps []string `json:"runtime_deps"`
	// of its unit and instrumented tests; nil in a model of a script before them
	TestDeps []string `json:"test_deps"`
}

func LoadModel(root string) (*ProjectModel, error) {
	if err := importGradleModel(root); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, modelFile))
	if err != nil {
		return nil, err
	}
	var m ProjectModel
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %v", modelFile, err)
	}
	if m.Version != 1 {
		return nil, fmt.Errorf("%s: version %d, this tool reads 1: run `codemap init`", modelFile, m.Version)
	}
	m.Variants = appVariants(m) // a model of an older script lists a JVM module's main, a library's own
	return &m, nil
}

// appVariants: the variants a map can be of, the apps'; with no app (a repository of libraries) the
// Android modules', with none of those the model's. A JVM module's main or a variant only a library or
// a test module has names no app's classes.
func appVariants(m ProjectModel) []string {
	for _, types := range [][]string{{"application", "dynamic-feature"}, {"library", "test"}} {
		seen := map[string]bool{}
		for _, mm := range m.Modules {
			if slices.Contains(types, mm.Type) {
				for name := range mm.Variants {
					seen[name] = true
				}
			}
		}
		if len(seen) > 0 {
			return util.SortedKeys(seen)
		}
	}
	return m.Variants
}

// ImportModel: importGradleModel, before what reads codemap.model.json without loading it (the default
// variant, the map's path), so a first run after the hook wrote its model takes that model's variant.
func ImportModel(root string) error { return importGradleModel(root) }

// importGradleModel: the model the build's hook wrote becomes codemap.model.json when it is newer
// than that and than every build file; one older than a build file is of a configuration before
// the change, and the stale check of ModelModules says so.
func importGradleModel(root string) error {
	raw, err := os.Stat(filepath.Join(root, gradleModelFile))
	if err != nil {
		return nil
	}
	if m, err := os.Stat(filepath.Join(root, modelFile)); err == nil && !raw.ModTime().After(m.ModTime()) {
		return nil
	}
	for _, p := range util.BuildFiles(root) {
		if f, err := os.Stat(p); err == nil && f.ModTime().After(raw.ModTime()) {
			return nil
		}
	}
	data, err := os.ReadFile(filepath.Join(root, gradleModelFile))
	if err != nil {
		return err
	}
	_, err = writeModel(root, data)
	return err
}

// writeModel: the model from Gradle with the hash of the build files it was made from.
func writeModel(root string, data []byte) (*ProjectModel, error) {
	var m ProjectModel
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("a bad model from Gradle: %v", err)
	}
	m.Variants = appVariants(m)
	m.Generated.InputsSha1 = buildFilesSha1(root)
	data, _ = json.MarshalIndent(m, "", "  ")
	// a temp file renamed over the model: two builds of the project may import it at once
	return &m, util.WriteFileAtomic(filepath.Join(root, modelFile), append(data, '\n'))
}

// buildFilesSha1: the hash of what decides the model (buildFiles).
func buildFilesSha1(root string) string {
	h := sha1.New()
	for _, p := range util.BuildFiles(root) {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(root, p)
		s := sha1.Sum(data)
		fmt.Fprintf(h, "%s %x\n", rel, s)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ModelStale: whether a build file changed since the model was written.
func ModelStale(root string, m *ProjectModel) bool {
	return m.Generated.InputsSha1 != buildFilesSha1(root)
}

// BuildWide: whether a file outside every module (rel, with /) decides the build of all of them:
// settings, a build script, a version catalog, gradle.properties, the wrapper, or any file of an
// included build (build-logic, buildSrc), as util.BuildFiles finds them.
func BuildWide(root, rel string) bool {
	if util.IsBuildFile(path.Base(rel)) || strings.HasPrefix(rel, "gradle/wrapper/") {
		return true
	}
	for d := path.Dir(rel); d != "." && d != "/"; d = path.Dir(d) {
		if path.Base(d) == "buildSrc" || hasSettings(filepath.Join(root, filepath.FromSlash(d))) {
			return true
		}
	}
	return false
}

func hasSettings(dir string) bool { return util.HasSettings(dir) }

// ModelModules: the modules of app's variant (config.Pick's app, a Gradle path; "" in a model with no app) with class
// directories, and the missing ones: with sources and no class file, not compiled (in the map, with an
// empty class directory, or left out); and the modules the app depends on that no variant matches, for
// build to name when it builds the map, not on each build of the hook that finds it up to date. A module
// only other apps take is no module of the map: two apps of one build may have classes of one name, and
// a map holds one class of a name (0050).
func ModelModules(root string, m *ProjectModel, app, variant string) ([]Module, []Module, []string, error) {
	if m.Generated.InputsSha1 != buildFilesSha1(root) {
		return nil, nil, nil, fmt.Errorf("the build files changed since `codemap init` wrote %s: run `codemap init`", modelFile)
	}
	variants := m.Variants
	if a := m.app(app); a != nil {
		variants = util.SortedKeys(a.Variants)
	}
	if !slices.Contains(variants, variant) {
		return nil, nil, nil, fmt.Errorf("no variant %q of %s in %s (variants: %s): set variant in %s", variant,
			cmp.Or(app, "the apps"), modelFile, strings.Join(variants, ", "), config.ConfigFile)
	}
	mods := slices.Clone(m.Modules)
	slices.SortFunc(mods, func(a, b ModelModule) int { // the order of the tree walk
		return slices.Compare(strings.Split(a.Dir, "/"), strings.Split(b.Dir, "/"))
	})
	inApp, compiledBy, unmatched := appGraph(mods, variant)
	roots := m.appRoots(app, variant)
	var out, missing []Module
	var tasks, left []string
	for _, mm := range mods {
		v, ok := mm.VariantFor(variant)
		if !ok || !roots.takes(inApp[mm.Path]) {
			continue
		}
		var classes []string
		compiled := false
		for _, c := range v.Classes {
			classes = append(classes, filepath.Join(root, c))
			compiled = compiled || util.IsDir(filepath.Join(root, c))
		}
		mod := Module{Name: mm.Dir, Dir: mm.Dir, ClassDirs: classes, Sources: v.Sources, Res: resDirsOf(root, v.Res),
			Manifests: v.Manifests, Apps: inApp[mm.Path]}
		// a module no app has (a test helper) misses nothing of the app's map
		app := inApp == nil || len(inApp[mm.Path]) > 0
		if app && !slices.ContainsFunc(classes, func(d string) bool { return hasFile(d, ".class") }) &&
			slices.ContainsFunc(v.Sources, func(d string) bool { return hasFile(filepath.Join(root, d), ".kt", ".java") }) {
			missing = append(missing, mod)
		}
		if !compiled {
			if app {
				left = append(left, mm.Path)
				if by := compiledBy[mm.Path]; len(by) > 0 {
					tasks = append(tasks, by...)
				} else {
					tasks = append(tasks, v.CompileTasks...)
				}
			}
			continue
		}
		out = append(out, mod)
	}
	if len(tasks) > 0 {
		var once []string // an app's tasks once, in the order first named
		for _, t := range tasks {
			if !slices.Contains(once, t) {
				once = append(once, t)
			}
		}
		run := "./gradlew " + strings.Join(once, " ")
		if len(out) == 0 {
			return nil, nil, nil, fmt.Errorf("no compiled %s classes: run %s", variant, run)
		}
		fmt.Fprintf(os.Stderr, "warning: %d modules not compiled, left out of the map: run %s\n", len(left), run)
	}
	return out, missing, unmatched, nil
}

// app: the application module name names (config.Pick's: its Gradle path, with or without the colon,
// or its directory); nil for "" or none.
func (m *ProjectModel) app(name string) *ModelModule {
	for i, mm := range m.Modules {
		if mm.Type == "application" && name != "" && (mm.Path == name || mm.Path == ":"+name || mm.Dir == name) {
			return &m.Modules[i]
		}
	}
	return nil
}

// appSet: the Gradle paths of an app and of its dynamic features (they depend on it); nil: every app.
type appSet map[string]bool

// takes: whether a module the apps of paths take (none: no app's, a test helper) is of the set's map.
func (s appSet) takes(paths []string) bool {
	return s == nil || len(paths) == 0 || slices.ContainsFunc(paths, func(p string) bool { return s[p] })
}

// appRoots: the appSet of app's variant; nil without an app (none named, or a model with none).
func (m *ProjectModel) appRoots(name, variant string) appSet {
	a := m.app(name)
	if a == nil {
		return nil
	}
	s := appSet{a.Path: true}
	for _, mm := range m.Modules {
		if v, ok := mm.Variants[variant]; ok && mm.Type == "dynamic-feature" &&
			slices.Contains(slices.Concat(v.CompileDeps, v.RuntimeDeps), a.Path) {
			s[mm.Path] = true
		}
	}
	return s
}

// appGraph: the modules of the apps (application and dynamic-feature modules and what they depend
// on), and for each the compile tasks of the first app whose compilation compiles it too (reached by
// compile dependencies alone), and the modules they depend on with no variant matching (VariantFor).
// Nothing when the model has no app or no dependencies (an older script): every module counts and
// compiles by its own tasks.
func appGraph(mods []ModelModule, variant string) (map[string][]string, map[string][]string, []string) {
	byPath, unmatched, known := map[string]ModelVariant{}, map[string]bool{}, map[string]bool{}
	var apps []ModelModule
	for _, mm := range mods {
		known[mm.Path] = true
		v, ok := mm.VariantFor(variant)
		if !ok {
			continue
		}
		if v.CompileDeps == nil || v.RuntimeDeps == nil {
			return nil, nil, nil
		}
		byPath[mm.Path] = v
		if mm.Type == "application" || mm.Type == "dynamic-feature" {
			apps = append(apps, mm)
		}
	}
	if len(apps) == 0 {
		return nil, nil, nil
	}
	walk := func(from string, deps func(ModelVariant) []string) []string {
		seen, queue := map[string]bool{from: true}, []string{from}
		for len(queue) > 0 {
			x := queue[0]
			queue = queue[1:]
			for _, d := range deps(byPath[x]) {
				if _, ok := byPath[d]; !ok && known[d] {
					unmatched[d] = true
				} else if ok && !seen[d] {
					seen[d] = true
					queue = append(queue, d)
				}
			}
		}
		return util.SortedKeys(seen)
	}
	inApp, compiledBy := map[string][]string{}, map[string][]string{}
	for _, a := range apps {
		for _, p := range walk(a.Path, func(v ModelVariant) []string { return slices.Concat(v.CompileDeps, v.RuntimeDeps) }) {
			inApp[p] = append(inApp[p], a.Path)
		}
		for _, p := range walk(a.Path, func(v ModelVariant) []string { return v.CompileDeps }) {
			if _, ok := compiledBy[p]; !ok { // one app's tasks are enough
				compiledBy[p] = byPath[a.Path].CompileTasks
			}
		}
	}
	return inApp, compiledBy, util.SortedKeys(unmatched)
}

// DebugOnly: the directories of the modules the app's debug variant takes and its release
// counterpart (the same flavors) does not, whatever another app's release takes, a `debugImplementation` (a test manifest, a debug drawer):
// their screens are in no release build. Nothing for a variant that is no debug one or has no
// release counterpart, or a model with no dependencies.
func DebugOnly(m *ProjectModel, app, variant string) []string {
	base, ok := strings.CutSuffix(variant, "Debug")
	release := base + "Release"
	if !ok {
		if variant != "debug" {
			return nil
		}
		release = "release"
	}
	if !slices.Contains(m.Variants, release) {
		return nil
	}
	debug, _, _ := appGraph(m.Modules, variant)
	rel, _, _ := appGraph(m.Modules, release)
	if debug == nil || rel == nil {
		return nil
	}
	dir := map[string]string{}
	for _, mm := range m.Modules {
		dir[mm.Path] = mm.Dir
	}
	roots := m.appRoots(app, variant)
	var out []string
	for p := range debug {
		// in release through another app only is still debug-only for this one
		if (len(rel[p]) == 0 || !roots.takes(rel[p])) && roots.takes(debug[p]) {
			out = append(out, dir[p])
		}
	}
	slices.Sort(out)
	return out
}

// VariantFor: the variant of the module an app's variant uses, as Android Gradle plugin matches them:
// the same name, else, for a module no app is, the longest of its own the name ends with (a library
// with no flavors gives its debug to freeDebug), else for a JVM module its one, main.
func (mm ModelModule) VariantFor(variant string) (ModelVariant, bool) {
	if v, ok := mm.Variants[variant]; ok || mm.Type == "application" || mm.Type == "dynamic-feature" {
		return v, ok // another app's debug is not in freeDebug: no app depends on an app
	}
	best := ""
	for name := range mm.Variants {
		if len(name) > len(best) && strings.HasSuffix(strings.ToLower(variant), strings.ToLower(name)) {
			best = name
		}
	}
	if best == "" && mm.Type == "jvm" {
		best = "main"
	}
	v, ok := mm.Variants[best]
	return v, ok
}

// hasFile: whether the tree under dir has a file with one of the suffixes; stops at the first.
func hasFile(dir string, suffixes ...string) bool {
	found := false
	filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() && slices.ContainsFunc(suffixes, func(s string) bool { return strings.HasSuffix(e.Name(), s) }) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// resDirsOf: the resource directories of the model that exist, by name within a source set (res,
// res-common, ...), the source sets in the model's order.
func resDirsOf(root string, dirs []string) []string {
	var out []string
	for _, d := range dirs {
		if util.IsDir(filepath.Join(root, d)) {
			out = append(out, d)
		}
	}
	parents := map[string]int{}
	for _, d := range out {
		if _, ok := parents[filepath.Dir(d)]; !ok {
			parents[filepath.Dir(d)] = len(parents)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int {
		if pa, pb := parents[filepath.Dir(a)], parents[filepath.Dir(b)]; pa != pb {
			return pa - pb
		}
		return strings.Compare(a, b)
	})
	return out
}

// initCmd: codemap init [--gradle CMD]: runs Gradle once (configuration only, nothing compiled) and
// writes ROOT/codemap.model.json.
func InitCmd(args []string) int {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	root := fs.String("root", util.FindRoot(), "project root")
	gradle := fs.String("gradle", os.Getenv("CODEMAP_GRADLE"), "Gradle command (default $CODEMAP_GRADLE, else ./gradlew)")
	fs.Parse(args)
	abs, _ := filepath.Abs(*root)
	if !hasSettings(abs) {
		util.Fail("No settings.gradle under %s: run from the root of a Gradle build.", abs)
	}
	cmdline := strings.Fields(*gradle)
	if len(cmdline) == 0 {
		cmdline = []string{"./gradlew"}
		if !util.IsFile(filepath.Join(abs, "gradlew")) {
			cmdline = []string{"gradle"}
		}
	}
	tmp, err := os.MkdirTemp("", "codemap-init-*")
	if err != nil {
		util.Fail("%v", err)
	}
	defer os.RemoveAll(tmp)
	// util.Fail exits, skipping the deferred cleanup
	fail := func(format string, a ...any) {
		os.RemoveAll(tmp)
		util.Fail(format, a...)
	}
	script, out := filepath.Join(tmp, "codemap.gradle"), filepath.Join(tmp, "model.json")
	if err := os.WriteFile(script, GradleScript, 0o644); err != nil {
		fail("%v", err)
	}
	t0 := time.Now()
	cmd := exec.Command(cmdline[0], append(cmdline[1:], initArgs(script, out)...)...)
	cmd.Dir, cmd.Stderr = abs, os.Stderr
	fmt.Fprintf(os.Stderr, "codemap init: %s help -I codemap.gradle (configuration only)\n", strings.Join(cmdline, " "))
	if err := cmd.Run(); err != nil {
		fail("Gradle failed: %v. Fix the build or list the class directories in %s (build.class_dirs).", err, config.ConfigFile)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		fail("Gradle wrote no model: %v", err)
	}
	m, err := writeModel(abs, data)
	if err != nil {
		fail("%v", err)
	}
	fmt.Fprintf(os.Stderr, "codemap init: %d modules, variants %s, %.0fs -> %s\n", len(m.Modules),
		strings.Join(m.Variants, ", "), time.Since(t0).Seconds(), modelFile)
	return 0
}

// initArgs: Gradle's arguments for init's one run, configuration only. No configuration cache: an
// entry would be stored on each run (the script's path changes), and a hit would write no model;
// isolated projects refuse a run without it, so they are off for it, under their Gradle 8 and 9 names.
func initArgs(script, out string) []string {
	return []string{"help", "-q", "--no-configuration-cache",
		"-Dorg.gradle.isolated-projects=false", "-Dorg.gradle.unsafe.isolated-projects=false",
		"-I", script, "-Pcodemap.out=" + out}
}

type Module struct {
	Name, Dir string
	ClassDirs []string // absolute
	// relative to root, in lookup order
	Sources   []string `json:"sources"`
	Res       []string `json:"res"`
	Manifests []string `json:"manifests"`
	Apps      []string `json:"-"` // the paths of the apps that take it, from the model; none without one
}

// modulePathsJSON: the sources, resources and manifests of each module, for the stale check.
func ModulePathsJSON(modules []Module) string {
	type paths struct {
		Sources   []string `json:"sources"`
		Res       []string `json:"res"`
		Manifests []string `json:"manifests"`
	}
	out := make([]paths, len(modules))
	for i, m := range modules {
		out[i] = paths{m.Sources, m.Res, m.Manifests}
	}
	data, _ := json.Marshal(out)
	return string(data)
}

// DebugModulesJSON: the debug-only modules (DebugOnly) as the map keeps them.
func DebugModulesJSON(dirs []string) string {
	data, _ := json.Marshal(append([]string{}, dirs...))
	return string(data)
}

// MissingJSON: the missing modules (ModelModules) and their class directories, sorted: the stale check
// of a query looks there for classes compiled since.
func MissingJSON(root string, missing []Module) string {
	type mod struct {
		Module    string   `json:"module"`
		ClassDirs []string `json:"class_dirs"`
	}
	out := []mod{}
	for _, m := range missing {
		x := mod{Module: m.Name, ClassDirs: []string{}}
		for _, d := range m.ClassDirs {
			r, _ := util.RelPath(root, d)
			x.ClassDirs = append(x.ClassDirs, filepath.ToSlash(r))
		}
		out = append(out, x)
	}
	slices.SortFunc(out, func(a, b mod) int { return strings.Compare(a.Module, b.Module) })
	data, _ := json.Marshal(out)
	return string(data)
}

func ClassDirsJSON(root string, modules []Module) string {
	set := map[string]bool{}
	for _, m := range modules {
		for _, d := range m.ClassDirs {
			if util.IsDir(d) {
				r, _ := util.RelPath(root, d)
				set[r] = true
			}
		}
	}
	out := util.SortedKeys(set)
	// json.dumps formatting: ", " between items
	parts := make([]string, len(out))
	for i, s := range out {
		bs, _ := json.Marshal(s)
		parts[i] = string(bs)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
