package config

import (
	"bytes"
	"cmp"
	"crypto/sha1"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/v-kravchenko/codemap/internal/util"
	"go.yaml.in/yaml/v3"
)

// configFile: the project's settings, at the root next to settings.gradle. Without it the tool runs
// on defaultExtends.
const ConfigFile = "codemap.yml"

var defaultExtends = []string{"android", "nav2-compose"}

// ModelFile: the project model `codemap init` writes at the root (internal/project).
const ModelFile = "codemap.model.json"

// foundPresets: the presets a project without codemap.yml gets on top of defaultExtends when its build
// files name their library (0043). Not on by default: nav3's list add would open the typed routes of
// Navigation Compose too.
var foundPresets = []struct{ preset, library string }{
	{"dagger-android", "dagger-android"},
	{"nav3", "androidx.navigation3"},
}

// defaultsFor: the presets of a project without codemap.yml.
func defaultsFor(root string) []string {
	found := map[string]bool{}
	for _, p := range util.BuildFiles(root) {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, f := range foundPresets {
			if bytes.Contains(data, []byte(f.library)) {
				found[f.preset] = true
			}
		}
	}
	extends := slices.Clone(defaultExtends)
	for _, f := range foundPresets {
		if found[f.preset] {
			extends = append(extends, f.preset)
		}
	}
	return extends
}

// modelApp: an application module of the model (codemap.model.json), as Pick reads it.
type modelApp struct {
	Path, Dir string
	Variants  map[string]struct {
		RuntimeDeps []string `json:"runtime_deps"`
	}
}

// is: whether name names the app: its Gradle path, with or without the leading colon, or its directory.
func (a modelApp) is(name string) bool {
	return name == a.Path || ":"+name == a.Path || a.Dir != "" && name == a.Dir
}

// modelApps: the application modules of the model, sorted by directory; false without a model.
func modelApps(root string) ([]modelApp, bool) {
	data, err := os.ReadFile(filepath.Join(root, ModelFile))
	if err != nil {
		return nil, false
	}
	var m struct {
		Modules []struct {
			modelApp
			Type string
		}
	}
	if json.Unmarshal(data, &m) != nil {
		return nil, false
	}
	var apps []modelApp
	for _, mod := range m.Modules {
		if mod.Type == "application" {
			apps = append(apps, mod.modelApp)
		}
	}
	slices.SortStableFunc(apps, func(a, b modelApp) int { return strings.Compare(cmp.Or(a.Dir, a.Path), cmp.Or(b.Dir, b.Path)) })
	return apps, true
}

// Pick: the app a map is of, by Gradle path, and its variant (0043, 0050). The app: the one named (by
// its Gradle path, with or without the colon, or its directory), else codemap.yml's, else of the model's apps the one with the most project dependencies
// (the product, not a catalog or a sample next to it; a tie goes to the first by directory). The
// variant: the one named, else codemap.yml's when the app is the configured one (codemap.yml's, else
// the one with the most dependencies, named or not), else the app's debug one,
// else its first debug one by name (a flavored app has no debug). Without a model or with no app in it
// the app is the one named, unchecked, and the variant as named, else codemap.yml's, else "".
func Pick(root, app, variant, cfgApp, cfgVariant string) (string, string, error) {
	apps, ok := modelApps(root)
	if !ok || len(apps) == 0 {
		return cmp.Or(app, cfgApp), cmp.Or(variant, cfgVariant), nil
	}
	// the configured app: codemap.yml's, else the one with the most project dependencies; its
	// variant is codemap.yml's whether it is named or not, so --app of it names the same map
	find := func(want string) (*modelApp, error) {
		var names []string
		for i := range apps {
			names = append(names, apps[i].Path)
			if apps[i].is(want) {
				return &apps[i], nil
			}
		}
		return nil, fmt.Errorf("no app %q in %s (apps: %s)", want, ModelFile, strings.Join(names, ", "))
	}
	var cfg *modelApp
	if cfgApp != "" {
		var err error
		if cfg, err = find(cfgApp); err != nil {
			return "", "", err
		}
	} else {
		most := -1
		for i := range apps {
			deps := 0
			for _, v := range apps[i].Variants {
				deps = max(deps, len(v.RuntimeDeps))
			}
			if deps > most {
				most, cfg = deps, &apps[i]
			}
		}
	}
	a := cfg
	if app != "" {
		var err error
		if a, err = find(app); err != nil {
			return "", "", err
		}
	}
	if variant == "" && a == cfg {
		variant = cfgVariant
	}
	if variant == "" {
		names := util.SortedKeys(a.Variants)
		if slices.Contains(names, "debug") {
			variant = "debug"
		} else if i := slices.IndexFunc(names, func(v string) bool { return strings.HasSuffix(v, "Debug") }); i >= 0 {
			variant = names[i]
		}
	}
	return a.Path, variant, nil
}

// SnapshotName: the file of the map of an app's variant, as Gradle names the app's APK
// (app-debug.apk): :app's is app-debug.snap, :samples:demo's samples-demo-debug.snap (the whole
// path: two apps named demo never share a file); <variant>.snap for a map of no known app (no model).
func SnapshotName(app, variant string) string {
	if app == "" {
		return variant + ".snap"
	}
	return strings.NewReplacer(":", "-", "/", "-").Replace(strings.TrimPrefix(app, ":")) + "-" + variant + ".snap"
}

//go:embed presets/*.yml
var presetFS embed.FS

//go:embed codemap.schema.json
var configSchema []byte

// Config: codemap.yml after its presets. Lists add up from the presets to the file (orderedLists
// replace); a scalar set later wins. Class names are dotted (com.example.Base, Outer$Inner); member patterns are
// Class.member globs, see memberPattern.
type Config struct {
	Version     int      `yaml:"version" json:"version"`
	Extends     []string `yaml:"extends,omitempty" json:"extends,omitempty"`
	App         string   `yaml:"app,omitempty" json:"app,omitempty"`
	Variant     string   `yaml:"variant,omitempty" json:"variant,omitempty"`
	SnapshotDir string   `yaml:"snapshot_dir,omitempty" json:"snapshot_dir,omitempty"`
	Build       struct {
		ClassDirs  []string `yaml:"class_dirs,omitempty" json:"class_dirs,omitempty"`
		SourceSets []string `yaml:"source_sets,omitempty" json:"source_sets,omitempty"`
	} `yaml:"build,omitempty" json:"build"`
	Changes struct {
		Base []string `yaml:"base,omitempty" json:"base,omitempty"`
	} `yaml:"changes,omitempty" json:"changes"`
	Screens struct {
		ActivityBases      []string `yaml:"activity_bases,omitempty" json:"activity_bases,omitempty"`
		FragmentBases      []string `yaml:"fragment_bases,omitempty" json:"fragment_bases,omitempty"`
		DialogBases        []string `yaml:"dialog_bases,omitempty" json:"dialog_bases,omitempty"`
		PreviewAnnotations []string `yaml:"preview_annotations,omitempty" json:"preview_annotations,omitempty"`
		PreviewNote        string   `yaml:"preview_note,omitempty" json:"preview_note,omitempty"`
		LayoutPattern      string   `yaml:"layout_pattern,omitempty" json:"layout_pattern,omitempty"`
		DebugSourceSets    []string `yaml:"debug_source_sets,omitempty" json:"debug_source_sets,omitempty"`
	} `yaml:"screens,omitempty" json:"screens"`
	Components struct {
		WorkerBases []string `yaml:"worker_bases,omitempty" json:"worker_bases,omitempty"`
	} `yaml:"components,omitempty" json:"components"`
	DI struct {
		Multibinding []string `yaml:"multibinding,omitempty" json:"multibinding,omitempty"`
		Provides     []string `yaml:"provides,omitempty" json:"provides,omitempty"`
		Inject       []string `yaml:"inject,omitempty" json:"inject,omitempty"`
		Generated    []string `yaml:"generated,omitempty" json:"generated,omitempty"`
	} `yaml:"di,omitempty" json:"di"`
	Navigation struct {
		RouteBases       []string `yaml:"route_bases,omitempty" json:"route_bases,omitempty"`
		ChildBases       []string `yaml:"child_bases,omitempty" json:"child_bases,omitempty"`
		RouteInterfaces  []string `yaml:"route_interfaces,omitempty" json:"route_interfaces,omitempty"`
		Register         []string `yaml:"register,omitempty" json:"register,omitempty"`
		Open             []string `yaml:"open,omitempty" json:"open,omitempty"`
		Graph            []string `yaml:"graph,omitempty" json:"graph,omitempty"`
		Start            []string `yaml:"start,omitempty" json:"start,omitempty"`
		NotOpening       []string `yaml:"not_opening,omitempty" json:"not_opening,omitempty"`
		StartDestination string   `yaml:"start_destination,omitempty" json:"start_destination,omitempty"`
		TypedRoutes      bool     `yaml:"typed_routes,omitempty" json:"typed_routes,omitempty"`
		StringRoutes     bool     `yaml:"string_routes,omitempty" json:"string_routes,omitempty"`
		HintSkip         []string `yaml:"hint_skip,omitempty" json:"hint_skip,omitempty"`
	} `yaml:"navigation,omitempty" json:"navigation"`
	NavPath struct {
		PushMarkers []string `yaml:"push_markers,omitempty" json:"push_markers,omitempty"`
		PushActions []string `yaml:"push_actions,omitempty" json:"push_actions,omitempty"`
		Costs       struct {
			Own    int `yaml:"own,omitempty" json:"own,omitempty"`
			Shared int `yaml:"shared,omitempty" json:"shared,omitempty"`
			Push   int `yaml:"push,omitempty" json:"push,omitempty"`
			Auto   int `yaml:"auto,omitempty" json:"auto,omitempty"`
		} `yaml:"costs,omitempty" json:"costs"`
		BranchSlack int `yaml:"branch_slack,omitempty" json:"branch_slack,omitempty"`
		PathLimit   int `yaml:"path_limit,omitempty" json:"path_limit,omitempty"`
		HubMin      int `yaml:"hub_min,omitempty" json:"hub_min,omitempty"`
	} `yaml:"nav_path,omitempty" json:"nav_path"`
	Impact struct {
		HubSubtypes    int `yaml:"hub_subtypes,omitempty" json:"hub_subtypes,omitempty"`
		BaseSubclasses int `yaml:"base_subclasses,omitempty" json:"base_subclasses,omitempty"`
	} `yaml:"impact,omitempty" json:"impact"`
	Graph struct {
		Fanout   int `yaml:"fanout,omitempty" json:"fanout,omitempty"`
		MaxEdges int `yaml:"max_edges,omitempty" json:"max_edges,omitempty"`
	} `yaml:"graph,omitempty" json:"graph"`
}

func presetNames() []string {
	ents, _ := presetFS.ReadDir("presets")
	var out []string
	for _, e := range ents {
		out = append(out, strings.TrimSuffix(e.Name(), ".yml"))
	}
	return out
}

// decodeConfig: one YAML document, unknown keys rejected.
func decodeConfig(name string, data []byte) (*Config, error) {
	var c Config
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		if strings.Contains(err.Error(), "field snapshot not found") {
			return nil, fmt.Errorf("%s: %s", name, errSnapshotKey)
		}
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	return &c, nil
}

func preset(name string, seen []string) (*Config, error) {
	if slices.Contains(seen, name) {
		return nil, fmt.Errorf("preset %s extends itself: %s", name, strings.Join(append(seen, name), " -> "))
	}
	data, err := presetFS.ReadFile("presets/" + name + ".yml")
	if err != nil {
		return nil, fmt.Errorf("unknown preset %q (presets: %s)", name, strings.Join(presetNames(), ", "))
	}
	c, err := decodeConfig("preset "+name, data)
	if err != nil {
		return nil, err
	}
	return resolve(c, append(seen, name))
}

// resolve: the presets c extends merged first, then c over them.
func resolve(c *Config, seen []string) (*Config, error) {
	out := &Config{}
	for _, name := range c.Extends {
		p, err := preset(name, seen)
		if err != nil {
			return nil, err
		}
		merge(out, p)
	}
	merge(out, c)
	return out, nil
}

// orderedLists: lists tried in order; a later one replaces the earlier instead of adding to it.
var orderedLists = util.Set("build.class_dirs", "build.source_sets", "changes.base")

// merge: src over dst, field by field. Lists are added without repeats (orderedLists replace);
// non-zero scalars replace.
func merge(dst, src *Config) {
	var walk func(path string, d, s map[string]any)
	walk = func(path string, d, s map[string]any) {
		for k, sv := range s {
			switch v := sv.(type) {
			case map[string]any:
				dv, _ := d[k].(map[string]any)
				if dv == nil {
					dv = map[string]any{}
				}
				walk(path+k+".", dv, v)
				d[k] = dv
			case []any:
				if orderedLists[path+k] {
					d[k] = v
					continue
				}
				dv, _ := d[k].([]any)
				for _, x := range v {
					if !slices.Contains(dv, x) {
						dv = append(dv, x)
					}
				}
				d[k] = dv
			default:
				d[k] = sv
			}
		}
	}
	dm, sm := toMap(dst), toMap(src)
	walk("", dm, sm)
	data, _ := json.Marshal(dm)
	*dst = Config{}
	json.Unmarshal(data, dst)
}

func toMap(c *Config) map[string]any {
	data, _ := json.Marshal(c)
	m := map[string]any{}
	json.Unmarshal(data, &m)
	return m
}

// loadConfig: ROOT/codemap.yml with its presets, checked; defaultsFor when there is no file. The app
// and the variant are Pick's: a file that names none gets the model's.
func LoadConfig(root string) (*Config, error) {
	path := filepath.Join(root, ConfigFile)
	data, err := os.ReadFile(path)
	var c *Config
	if os.IsNotExist(err) {
		c = &Config{Version: 1, Extends: defaultsFor(root)}
	} else if err != nil {
		return nil, err
	} else if c, err = decodeConfig(ConfigFile, data); err != nil {
		return nil, err
	}
	if c.Version != 1 {
		return nil, fmt.Errorf("%s: version must be 1, got %d", ConfigFile, c.Version)
	}
	r, err := resolve(c, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", ConfigFile, err)
	}
	r.Version, r.Extends = 1, c.Extends
	app, variant, err := Pick(root, "", "", c.App, c.Variant)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", ConfigFile, err)
	}
	r.App, r.Variant = app, cmp.Or(variant, r.Variant)
	if _, err := r.compile(); err != nil {
		return nil, fmt.Errorf("%s: %v", ConfigFile, err)
	}
	return r, nil
}

func (c *Config) JSON() string {
	data, _ := json.Marshal(c)
	return string(data)
}

func (c *Config) Sha1() string {
	s := sha1.Sum([]byte(c.JSON()))
	return hex.EncodeToString(s[:])
}

// SnapshotPath: where the map of an app's variant is (Pick's when ""): SnapshotName in the config's
// snapshot_dir (relative to root), so maps of two apps or variants never share a file. The queries read
// only the snapshot_dir, app and variant keys of the file, the rest comes with the map.
func SnapshotPath(root, app, variant string) (string, error) {
	c := struct {
		Snapshot    string `yaml:"snapshot"`
		SnapshotDir string `yaml:"snapshot_dir"`
		App         string `yaml:"app"`
		Variant     string `yaml:"variant"`
	}{}
	if data, err := os.ReadFile(filepath.Join(root, ConfigFile)); err == nil {
		yaml.Unmarshal(data, &c)
	}
	if c.Snapshot != "" {
		return "", fmt.Errorf("%s: %s", ConfigFile, errSnapshotKey)
	}
	app, variant, err := Pick(root, app, variant, c.App, c.Variant)
	if err != nil {
		return "", err
	}
	variant = cmp.Or(variant, "debug")
	if err := CheckVariant(variant); err != nil {
		return "", err
	}
	if err := CheckApp(app); err != nil {
		return "", err
	}
	return filepath.Join(root, cmp.Or(c.SnapshotDir, "build/codemap"), SnapshotName(app, variant)), nil
}

var appName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.\-]*(/[A-Za-z0-9_][A-Za-z0-9_.\-]*)*$`)

// CheckApp: a is an app's Gradle path or directory, so it can go into a path; "" is no app.
func CheckApp(a string) error {
	if a != "" && !appName.MatchString(strings.ReplaceAll(strings.TrimPrefix(a, ":"), ":", "/")) {
		return fmt.Errorf("app %q: expected an app module's Gradle path or directory, such as :app", a)
	}
	return nil
}

const errSnapshotKey = "snapshot is now snapshot_dir, the directory of the maps (<app>-<variant>.snap in it)"

var variantName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// CheckVariant: v is a Gradle variant name, so it can go into a path.
func CheckVariant(v string) error {
	if !variantName.MatchString(v) {
		return fmt.Errorf("variant %q: expected a Gradle variant name such as debug or googleRelease", v)
	}
	return nil
}

// expandVariant: {variant} and {Variant} (capitalized) in s.
func expandVariant(s, variant string) string {
	s = strings.ReplaceAll(s, "{variant}", variant)
	return strings.ReplaceAll(s, "{Variant}", strings.ToUpper(variant[:1])+variant[1:])
}

// -- compiled settings, what the builder and the queries use

type compiled struct {
	activityBases, fragmentBases, dialogBases map[string]bool
	previewMarkers                            map[string]bool
	screenLayout                              *regexp.Regexp
	routeRegistration, routeByName            *regexp.Regexp
	routeGraph, routeStart                    *regexp.Regexp
	routeBases, childBases, routeInterfaces   map[string]bool
	routeReadOnly                             *regexp.Regexp
	workerBases                               map[string]bool
}

func (c *Config) compile() (*compiled, error) {
	var errs []string
	members := func(key string, pats []string) *regexp.Regexp {
		var alts []string
		for _, p := range pats {
			if !strings.Contains(p, ".") {
				errs = append(errs, fmt.Sprintf("%s: %q is not Class.member", key, p))
				continue
			}
			alts = append(alts, memberPattern(p))
		}
		return alternatives(alts)
	}
	names := func(pats []string) *regexp.Regexp {
		var alts []string
		for _, p := range pats {
			alts = append(alts, globPattern(p))
		}
		return alternatives(alts)
	}
	k := &compiled{
		activityBases:     classSet(c.Screens.ActivityBases),
		fragmentBases:     classSet(slices.Concat(c.Screens.FragmentBases, c.Screens.DialogBases)),
		dialogBases:       classSet(c.Screens.DialogBases),
		workerBases:       classSet(c.Components.WorkerBases),
		previewMarkers:    util.Set(c.Screens.PreviewAnnotations...),
		routeRegistration: members("navigation.register", c.Navigation.Register),
		routeByName:       members("navigation.open", c.Navigation.Open),
		routeGraph:        members("navigation.graph", c.Navigation.Graph),
		routeStart:        members("navigation.start", c.Navigation.Start),
		routeBases:        classSet(c.Navigation.RouteBases),
		childBases:        classSet(c.Navigation.ChildBases),
		routeInterfaces:   classSet(c.Navigation.RouteInterfaces),
		routeReadOnly:     names(append([]string{"<init>"}, c.Navigation.NotOpening...)),
	}
	k.screenLayout = regexp.MustCompile(`$^`)
	if p := c.Screens.LayoutPattern; p != "" {
		re, err := regexp.Compile(p)
		if err != nil {
			errs = append(errs, fmt.Sprintf("screens.layout_pattern: %v", err))
		} else {
			k.screenLayout = re
		}
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "; "))
	}
	return k, nil
}

func classSet(names []string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[strings.ReplaceAll(n, ".", "/")] = true
	}
	return m
}

// globPattern: a name glob as a regexp: * stands for a run of word characters.
func globPattern(p string) string {
	parts := strings.Split(p, "*")
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	return strings.Join(parts, `\w*`)
}

// memberPattern: com.example.*.open* -> com/example/\w*\.open\w*: the last dot parts class from
// member, the dots before it are the package's.
func memberPattern(p string) string {
	i := strings.LastIndex(p, ".")
	return globPattern(strings.ReplaceAll(p[:i], ".", "/")) + `\.` + globPattern(p[i+1:])
}

// alternatives: ^(a|b)($default)?$ (a Kotlin function with default arguments compiles to name$default);
// nil patterns match nothing.
func alternatives(alts []string) *regexp.Regexp {
	if len(alts) == 0 {
		return regexp.MustCompile(`$^`)
	}
	return regexp.MustCompile(`^(` + strings.Join(alts, "|") + `)(\$default)?$`)
}

// ApplyConfig: c into the settings the builder and the queries read.
func ApplyConfig(c *Config) {
	k, err := c.compile()
	if err != nil {
		panic(util.UserError(err.Error()))
	}
	Cfg = c
	ActivityBases, FragmentBases, DialogBases = k.activityBases, k.fragmentBases, k.dialogBases
	WorkerBases = k.workerBases
	Multibinding = classSet(c.DI.Multibinding)
	Provides, Inject, Generated = classSet(c.DI.Provides), classSet(c.DI.Inject), classSet(c.DI.Generated)
	PushActions = map[string]bool{}
	for _, a := range c.NavPath.PushActions {
		PushActions[a] = true
	}
	PreviewMarkers, ScreenLayout = k.previewMarkers, k.screenLayout
	RouteRegistration, RouteByName, RouteReadOnly = k.routeRegistration, k.routeByName, k.routeReadOnly
	RouteGraph, RouteStart = k.routeGraph, k.routeStart
	RouteBases, ChildBases, RouteInterfaces = k.routeBases, k.childBases, k.routeInterfaces
	StartDestination = c.Navigation.StartDestination
	TypedRoutes, StringRoutes = c.Navigation.TypedRoutes, c.Navigation.StringRoutes
	for i, t := range ScreenTitles {
		if t[0] == "preview" {
			ScreenTitles[i][1] = "Screen previews"
			if c.Screens.PreviewNote != "" {
				ScreenTitles[i][1] += " (" + c.Screens.PreviewNote + ")"
			}
		}
	}
	variant := c.Variant
	if variant == "" {
		variant = "debug"
	}
	expand := func(xs []string) []string {
		var out []string
		for _, x := range xs {
			out = append(out, expandVariant(x, variant))
		}
		return out
	}
	ClassDirs, SourceSets = expand(c.Build.ClassDirs), expand(c.Build.SourceSets)
	manifests = nil
	for _, s := range SourceSets {
		manifests = append(manifests, "src/"+s+"/AndroidManifest.xml")
	}
	pick := func(v, def int) int {
		if v != 0 {
			return v
		}
		return def
	}
	n := c.NavPath
	StepOwn, StepShared, StepPush = pick(n.Costs.Own, 1), pick(n.Costs.Shared, 3), pick(n.Costs.Push, 30)
	StepAuto = pick(n.Costs.Auto, 10)
	BranchSlack, PathLimit, HubMin = pick(n.BranchSlack, 4), pick(n.PathLimit, 64), pick(n.HubMin, 10)
	GraphFanout, GraphEdges = pick(c.Graph.Fanout, 15), pick(c.Graph.MaxEdges, 400)
	HubSubtypes, BaseSubclasses = pick(c.Impact.HubSubtypes, 20), pick(c.Impact.BaseSubclasses, 10)
}

// configCmd: codemap config check|print|schema.
func ConfigCmd(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: codemap config check|print|schema")
		return 2
	}
	root := util.FindRoot()
	switch args[0] {
	case "schema":
		os.Stdout.Write(configSchema)
		return 0
	case "check", "print":
	default:
		fmt.Fprintln(os.Stderr, "usage: codemap config check|print|schema")
		return 2
	}
	c, err := LoadConfig(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: "+err.Error())
		return 1
	}
	if args[0] == "print" {
		data, _ := yaml.Marshal(c)
		os.Stdout.Write(data)
		return 0
	}
	src := ConfigFile
	if !util.IsFile(filepath.Join(root, ConfigFile)) {
		src = "no " + ConfigFile + ", defaults"
	}
	fmt.Printf("ok: %s, presets %s, app %s, variant %s\n", src, strings.Join(c.Extends, ", "), cmp.Or(c.App, "(none)"), c.Variant)
	return 0
}

// Set by ApplyConfig from codemap.yml.
var (
	Cfg                                       *Config
	ClassDirs, SourceSets, manifests          []string
	ActivityBases, DialogBases, FragmentBases map[string]bool
	WorkerBases                               map[string]bool
	Multibinding                              map[string]bool // annotations of a DI method adding what it returns to a Set or Map
	Provides                                  map[string]bool // annotations of a DI method providing what it returns
	Inject                                    map[string]bool // annotations of what DI fills: a field, a constructor or its class
	Generated                                 map[string]bool // annotations or supertypes of the classes a DI generator makes
	PushActions                               map[string]bool // intent filter actions of a component taking a push
	PreviewMarkers                            map[string]bool
	ScreenLayout                              *regexp.Regexp
	RouteRegistration, RouteByName            *regexp.Regexp
	RouteGraph                                *regexp.Regexp
	RouteStart                                *regexp.Regexp // the calls whose route is the start screen of its host
	RouteBases, ChildBases, RouteInterfaces   map[string]bool
	RouteReadOnly                             *regexp.Regexp
	StartDestination                          string
	TypedRoutes, StringRoutes                 bool
)

// Set by ApplyConfig. nav-path step costs: a screen opens the next one through code of its own,
// through shared code (a navigator many screens call), or through push or deep link handling (only
// for a notification or a link), plus StepAuto for a step the screen takes by itself (its ViewModel
// opens the next one from a callback its constructor starts); branchSlack: the other branches of
// the launcher shown, up to this much dearer.
var (
	StepOwn, StepShared, StepPush int
	StepAuto                      int
	BranchSlack                   int
	GraphFanout, GraphEdges       int
	PathLimit                     int // the shortest ways opened_by tries for one pair
	HubMin                        int // screens below a node that make it a hub
	HubSubtypes                   int // classes below one supertype a method names that make it a hub of impact
	BaseSubclasses                int // subclasses that make a class a shared base for impact's via
)

// screenTitles: the screen kinds in the order of the output, with their headings (a preview note set by ApplyConfig).
var ScreenTitles = [][2]string{{"activity", "Activities"}, {"fragment", "Fragments"}, {"dialog", "Dialog fragments"}, {"route", "Compose routes"}, {"preview", "Screen previews"}, {"layout", "Screen layouts"}}
