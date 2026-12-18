// Command codemap: the code map of an Android project, built from its compiled classes and resources.
package main

import (
	"cmp"
	"crypto/sha1"
	"encoding/hex"
	"flag"
	"fmt"
	"github.com/v-kravchenko/codemap/internal/build"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/project"
	"github.com/v-kravchenko/codemap/internal/query"
	"github.com/v-kravchenko/codemap/internal/snapshot"
	"github.com/v-kravchenko/codemap/internal/util"
)

func gitOut(root string, args ...string) (string, bool) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

func inputsSha1(b *build.Builder) string {
	all := map[string]build.Stamp{}
	for k, v := range b.Inputs {
		all[k] = v
	}
	for k, v := range b.Sources {
		all[k] = v
	}
	paths := make([]string, 0, len(all))
	for p := range all {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha1.New()
	for _, p := range paths {
		fmt.Fprintf(h, "%s %s\n", p, all[p].Sha1)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// version: set by the release build (-ldflags "-X main.version=0.3.0"); empty in other builds.
var version string

// toolVersion: the release build's version, else the module's (go install ...@v0.3.0), else dev.
func toolVersion() string {
	if version != "" {
		return strings.TrimPrefix(version, "v")
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "dev"
}

func main() {
	query.ToolVersion = toolVersion()
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, query.Usage())
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch {
	case cmd == "--help" || cmd == "-h" || cmd == "help" && len(args) == 0:
		fmt.Println(query.Usage())
		return
	case cmd == "help":
		cmd, args = args[0], []string{"--help"}
	case cmd == "--version" || cmd == "version" && len(args) == 0:
		fmt.Println("codemap " + query.ToolVersion)
		return
	}
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		help, ok := query.Help(cmd)
		if !ok {
			fmt.Fprintf(os.Stderr, "error: unknown command %s\n%s\n", cmd, query.Usage())
			os.Exit(2)
		}
		fmt.Println(help)
		return
	}
	switch cmd {
	case "build":
		if slices.Contains(args, "--info") {
			os.Exit(query.Query("build", args))
		}
		buildCmd(args)
	case "init":
		os.Exit(project.InitCmd(args))
	case "wrapper":
		os.Exit(project.WrapperCmd(args, query.ToolVersion))
	case "config":
		os.Exit(config.ConfigCmd(args))
	case "modules":
		os.Exit(query.Modules(args))
	case "used-by", "uses", "impact", "find", "changes", "diff", "crash", "nav-path", "graph", "screens":
		os.Exit(query.Query(cmd, args))
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %s\n%s\n", cmd, query.Usage())
		os.Exit(2)
	}
}

func buildCmd(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	root := fs.String("root", util.FindRoot(), "project root")
	out := fs.String("out", "", "snapshot (default: <app>-<variant>.snap in snapshot_dir of codemap.yml)")
	app := fs.String("app", "", "app module, by directory or Gradle path (default: codemap.yml's, else the main app)")
	variant := fs.String("variant", "", "build variant (default: codemap.yml's, else the app's debug one)")
	jobs := fs.Int("jobs", 0, "parallel workers (default: CPUs - 1)")
	force := fs.Bool("force", false, "rebuild even when the inputs did not change")
	fs.Parse(args)
	abs, _ := filepath.Abs(*root)
	defer util.Profile()()
	// No SetGCPercent(400), unlike the queries: on 34,000 classes it took the peak from 1.8 to 2.7 GB for
	// 0.2 s. GOGC=400 in the environment buys the time back where memory is plenty.
	t0 := time.Now()
	if err := project.ImportModel(abs); err != nil {
		util.Fail("%v", err)
	}
	c, err := config.LoadConfig(abs)
	if err != nil {
		util.Fail("%v", err)
	}
	if err := config.CheckApp(*app); err != nil {
		util.Fail("%v", err)
	}
	if *variant != "" {
		if err := config.CheckVariant(*variant); err != nil {
			util.Fail("%v", err)
		}
	}
	if *out == "" {
		if *out, err = config.SnapshotPath(abs, *app, *variant); err != nil {
			util.Fail("%v", err)
		}
	}
	if *app != "" || *variant != "" {
		a, v, err := config.Pick(abs, *app, *variant, c.App, c.Variant)
		if err != nil {
			util.Fail("%v", err)
		}
		c.App, c.Variant = a, cmp.Or(v, c.Variant)
	}
	config.ApplyConfig(c)
	var modules, missing []project.Module
	var unmatched, debugOnly []string
	if pm, err := project.LoadModel(abs); err == nil {
		if modules, missing, unmatched, err = project.ModelModules(abs, pm, c.App, c.Variant); err != nil {
			util.Fail("%v", err)
		}
		debugOnly = project.DebugOnly(pm, c.App, c.Variant)
	} else if !os.IsNotExist(err) {
		util.Fail("%v", err)
	} else if c.App != "" {
		util.Fail("app %s: the apps are known from %s: run `codemap init`", c.App, config.ModelFile)
	} else {
		modules = build.DiscoverModules(abs)
	}
	if len(modules) == 0 {
		util.Fail("No compiled %s classes under %s: compile the %s variant first.", c.Variant, abs, c.Variant)
	}
	if !*force && query.UpToDate(*out, abs, modules, missing) {
		r, _ := filepath.Rel(abs, *out)
		fmt.Fprintf(os.Stderr, "code map is up to date: %s (--force rebuilds it)\n", r)
		return
	}
	if len(unmatched) > 0 { // a build type matched through matchingFallbacks, a flavor dimension the app lacks
		fmt.Fprintf(os.Stderr, "warning: %d modules the app depends on have no variant matching %s, left out of the map: %s\n",
			len(unmatched), c.Variant, strings.Join(unmatched, " "))
	}
	b := build.NewBuilder(abs, modules, *jobs, func(s string) { fmt.Fprintln(os.Stderr, s) })
	b.Build()
	head, _ := gitOut(abs, "rev-parse", "HEAD")
	dirty := "1"
	if s, ok := gitOut(abs, "status", "--porcelain", "--untracked-files=no"); ok && s == "" {
		dirty = "0"
	}
	t := time.Now()
	m := b.Map(map[string]string{"index_version": snapshot.IndexVersion, "tool_sha1": snapshot.ToolSha1(), "git_head": head,
		"dirty": dirty, "inputs_sha1": inputsSha1(b), "built_at": fmt.Sprint(time.Now().Unix()), "root": abs,
		"class_dirs": project.ClassDirsJSON(abs, modules), "config": c.JSON(),
		"module_paths": project.ModulePathsJSON(modules), "missing_modules": project.MissingJSON(abs, missing),
		"debug_modules": project.DebugModulesJSON(debugOnly), "start_routes": b.StartRoutesJSON()})
	build.Timed("columns", t)
	classes, nodes, edges, screens, walkJobs := b.Stats["class_files"], len(b.Nodes), len(b.Edges), len(b.Screens), b.Jobs
	b = nil // the map has it all: the walks need the builder's ~300 MB no more
	t = time.Now()
	_, capped := query.PrecomputeOpenedBy(m, abs, walkJobs)
	build.Timed("opened by", t)
	if capped > 0 {
		fmt.Fprintf(os.Stderr, "nav: %d pairs left out: none of their first %d shortest ways passed the host checks\n", capped, config.PathLimit)
	}
	t = time.Now()
	os.MkdirAll(filepath.Dir(*out), 0o755)
	if err := m.WriteSnapshot(*out); err != nil {
		util.Fail("write %s: %v", *out, err)
	}
	build.Timed("write snapshot", t)
	r, _ := filepath.Rel(abs, *out)
	mods := fmt.Sprintf("%d modules", len(modules))
	if len(missing) > 0 {
		all := map[string]bool{}
		for _, m := range slices.Concat(modules, missing) {
			all[m.Dir] = true
		}
		mods = fmt.Sprintf("%d of %d modules compiled", len(all)-len(missing), len(all))
	}
	fmt.Fprintf(os.Stderr, "code map: %s, %s classes, %d nodes, %d edges, %d screens, %.1fs -> %s\n",
		mods, classes, nodes, edges, screens, time.Since(t0).Seconds(), r)
}
