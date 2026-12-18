package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/v-kravchenko/codemap/internal/fixture"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the current output")

// TestMain runs the test binary as the codemap command when CODEMAP_AS_MAIN is set, so the golden
// tests drive the real CLI without building it.
func TestMain(m *testing.M) {
	if os.Getenv("CODEMAP_AS_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// goldenCalls: the queries whose --json is kept in testdata/golden. The impact calls are the
// precision rules of the walk (testdata/navapp/app/src/main/java/navapp/impact).
var goldenCalls = [][]string{
	{"impact", "navapp.impact.BaseActivity.observeLogout"}, // an override cuts QuietActivity
	{"impact", "navapp.impact.defaultLabel"},               // a default argument left out
	{"impact", "navapp.impact.FirstActivity.<init>"},       // a constructor overrides nothing
	{"impact", "navapp.impact.CounterActivity.getCount"},
	{"impact", "navapp.impact.CartViewModel.total"}, // a ViewModel through a generic base
	{"impact", "navapp.impact.MAX_ITEMS"},           // a const val, found in the sources
	{"impact", "navapp.impact.Profile.getNickname"}, // generated copy/equals do not spread it
	{"impact", "navapp.impact.Session.listen"},
	{"impact", "navapp.typed.SettingsViewModel.openSettings"},
	{"impact", "navapp.components.Tracker.track"},                               // the manifest's components and a worker, not its abstract base
	{"impact", "navapp.impact.Session.listen", "--module", "!app"},              // the fixture's one module: all outside
	{"impact", "navapp.watch.SessionNavigator.signOut"},                         // one navigator calling another crosses it
	{"impact", "navapp.sections.ContactsFragment.ContactsRow", "--kind", "all"}, // the preview in the screen's class
	{"impact", "navapp.tabs.TabHomeViewModel.title"},                            // a tab registered in a hand-written DI module
	{"impact", "navapp.injected.PaymentsRepository.<init>"},                     // made only by Dagger's glue: its injected screen
	{"impact", "navapp.injected.GetTopicsUseCase"},                              // a class reaches the screens of its members
	{"impact", "navapp.provided.StartModule.provideStart"},                      // a start key DI hands a navigator's constructor
	{"used-by", "navapp.injected.PaymentsRepository"},                           // Dagger's glue marked generated
	{"used-by", "navapp.sections.ContactsFragment.ContactsScreen"},              // its preview is not the screen's code
	{"used-by", "navapp.impact.defaultLabel"},
	{"used-by", "navapp.impact.defaultLabel", "--module", "!app"},
	{"uses", "navapp.impact.PlainCopyActivity.onCreate"},
	// what each use is to a ViewModel: its screen, its constructor, the base class calling a hook
	{"used-by", "ContactsViewModel.search", "ContactsViewModel.getContacts", "SignViewModel.getDeepLink", "SignViewModel.openNextScreen"},
	{"find", "Activity"},
	{"find", "Count", "--type", "method", "--type", "field"},
	{"find", ".", "--owner", "actions.*ViewModel", "--type", "method"}, // visibility and overrides
	{"find", ".", "--owner", "BusWaitActivity.special", "--all"},       // a copy of an inline function: no line of the library's
	{"screens"},
	{"screens", "--module", ":app"},
	{"screens", "--host", "ViewsActivity"},
	{"screens", "--host", "PagerActivity"}, // fragments its code makes, not a base nor one another Activity makes
	{"screens", "--unreachable"},
	{"screens", "WelcomeScreen"}, // by the composable the route draws
	{"nav-path", "AboutFragment"},
	{"nav-path", "AlertActivity"}, // opened only by a service taking a push
	{"nav-path", "Terms"},         // registered in a section an inline navigation wrapper runs
	{"nav-path", "PvStart"},       // the start key a plain @Provides returns
	{"nav-path", "Draft"},         // the key a Navigation 3 deep link matcher decodes
	{"nav-path", "LicensesActivity"},
	{"nav-path", "PickActivity"},     // through the ActivityResultContract SettingsFragment makes
	{"nav-path", "ScanActivity"},     // a contract `object` nested in the Activity it opens
	{"nav-path", "PickAllActivity"},  // a top-level contract `object`
	{"nav-path", "TabNewsActivity"},  // from a ViewModel only the tab's composable names
	{"nav-path", "TieTarget"},        // of equally cheap ways, the one through the start destination
	{"nav-path", "Checkout"},         // a route a ViewModel posts on LiveData (nav-events)
	{"nav-path", "MbPost"},           // hosted by the Activity reading the Map a DI module adds its entry to
	{"nav-path", "NextActivity"},     // the call from onCreate explains the step, not the ViewModel StartActivity makes
	{"nav-path", "CardLimits"},       // the project's own route base, in its own nested graph
	{"nav-path", "PaymentsFragment"}, // dagger-android screens: their bases in the library
	{"nav-path", "NewsFragment"},     // a ViewPager2 page, made in the adapter's createFragment
	{"nav-path", "InfoDialog"},
	{"nav-path", "Login"},
	{"nav-path", "comments/{postId}"},
	{"nav-path", "Message"},
	{"nav-path", "Item"},
	{"nav-path", "ReadyActivity"},    // by hand, not through WaitActivity opening it by itself (nav_path.costs.auto)
	{"nav-path", "PolledActivity"},   // by itself, from a nested ViewModel
	{"nav-path", "NotifiedActivity"}, // by itself, from a lambda Kotlin 2 makes a method
	{"nav-path", "PreparedActivity"}, // a tap: the ViewModel's constructor only makes the intent
	{"nav-path", "NoticeActivity"},   // through push handling, the push marker named
	{"nav-path", "Settings", "--via", "Profile"},
	{"nav-path", "Settings", "--via", "Login"},
	{"nav-path", "InfoDialog", "--ways"},
	{"nav-path", "InfoDialog", "--entry", "deeplink"},
	{"nav-path", "InfoDialog", "--from", "ListFragment"},
	{"nav-path", "InfoDialog", "--avoid", "Main*"},
	{"graph", "ViewsActivity"},
	{"graph", "Home"},
	{"graph", "MainActivity", "--to", "InfoDialog"},
	{"graph", "MainActivity", "--to", "Settings", "--depth", "1"},
	{"graph", "MainActivity", "--depth", "3", "--avoid", "Home"},
	{"graph", "MainActivity", "--depth", "2", "--module", "!app"},
	{"graph", "InfoDialog", "--in", "--depth", "5"},
	{"graph"}, // the whole graph: every way, the navigators, the bases, the entries
	{"graph", "--module", "!app"},
	{"changes", "--files", "changed.txt"},
	{"changes", "--files", "line.txt", "--to", "LoudActivity"},          // a changed line's whole way, and a file left out
	{"changes", "--files", "line.txt", "--to", "BaseActivity.onCreate"}, // a method, not other code of its class
	{"screens", "--kind", "preview"},
	{"screens", "Screen", "--kind", "route", "--no-preview"},
	{"impact", "navapp.sections.WelcomeScreen", "--kind", "all"},
	{"crash", "crash/invoice.txt"}, // the frame of the ViewModel's coroutine, not the shared one that threw
	{"crash", "crash/invoice-r8.txt", "--mapping", "crash/mapping.txt"},
	{"crash", "crash/invoice-r8.txt"}, // obfuscated, no mapping
	{"crash", "crash/worker.txt"},     // a cause, its entry a worker
	{"crash", "crash/statement.txt"},  // a constructor, not its property's getter on the same line
}

// goldenText: the queries whose text is kept too, one per way of printing an answer.
var goldenText = [][]string{
	{"impact", "navapp.impact.BaseActivity.observeLogout"},
	{"impact", "navapp.impact.CartViewModel.total", "--nav"},
	{"impact", "navapp.impact.Session.listen", "--to", "LoudActivity"},
	{"used-by", "navapp.impact.defaultLabel"},
	{"uses", "navapp.impact.PlainCopyActivity.onCreate"},
	{"used-by", "ContactsViewModel.search", "ContactsViewModel.getContacts"},
	{"find", "Activity"},
	{"screens"},
	{"screens", "--unreachable"},
	{"screens", "--module", "!app"},
	{"nav-path", "InfoDialog"},
	{"nav-path", "InfoDialog", "--ways"},
	{"nav-path", "InfoDialog", "--verbose"},
	{"nav-path", "Settings", "--via", "Profile"},
	{"nav-path", "NotifiedActivity"}, // a step the screen takes by itself
	{"nav-path", "NoticeActivity"},   // a push marker
	{"graph", "MainActivity", "--to", "InfoDialog"},
	{"graph"},
	{"changes", "--files", "changed.txt"},
	{"changes", "--files", "line.txt", "--to", "LoudActivity"}, // a changed line's whole way, and a file left out
	{"changes", "--files", "lambdas.txt", "--no-paths"},        // lambdas of one function as one entry with their lines
	{"changes", "--files", "header.txt", "--no-paths"},         // a class's header: its constructor, not an access$ accessor
	{"used-by", "HeaderActivity.greet", "--all"},               // the accessor on greet's line, not the header's
	{"impact", "navapp.impact.Timeout.check"},                  // a base callback: its subclasses, not code casting to the base
	{"crash", "crash/invoice.txt"},
}

// TestGolden: the --json of goldenCalls on the fixture, without the run's meta, against
// testdata/golden (go test -run TestGolden -update rewrites them).
func TestGolden(t *testing.T) {
	root := fixture.FixtureRoot(t)
	changed := "app/src/main/java/navapp/impact/Overrides.kt\napp/src/main/res/navigation/views_graph.xml\n"
	if err := os.WriteFile(filepath.Join(root, "changed.txt"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "line.txt"), []byte("app/src/main/java/navapp/impact/Overrides.kt:27\nREADME.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lambdas.txt"), []byte("app/src/main/java/navapp/strings/StringApp.kt:21-36\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "header.txt"), []byte("app/src/main/java/navapp/impact/Accessors.kt:10\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, f := range []string{"changed.txt", "line.txt", "lambdas.txt", "header.txt"} {
		os.Chtimes(filepath.Join(root, f), old, old)
	}
	color := false
	run := func(args ...string) []byte {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Dir, cmd.Env = root, append(os.Environ(), "CODEMAP_AS_MAIN=1", "NO_COLOR=1")
		if color {
			cmd.Env = append(os.Environ(), "CODEMAP_AS_MAIN=1", "NO_COLOR=", "FORCE_COLOR=1")
		}
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("codemap %s: %v\n%s", strings.Join(args, " "), err, stderr.Bytes())
		}
		return out
	}
	run("build")
	type golden struct {
		call []string
		text bool
	}
	var calls []golden
	for _, c := range goldenCalls {
		calls = append(calls, golden{c, false})
	}
	for _, c := range goldenText {
		calls = append(calls, golden{c, true})
	}
	seen := map[string]bool{}
	for _, gc := range calls {
		call, name := gc.call, goldenName(gc.call)+".json"
		var got []byte
		if gc.text {
			name = goldenName(call) + ".txt"
			got = seconds.ReplaceAll(run(call...), []byte("N.Ns"))
			color = true // the colors are on top of the text, which stays as it is
			if plain := seconds.ReplaceAll(sgr.ReplaceAll(run(call...), nil), []byte("N.Ns")); !bytes.Equal(plain, got) {
				t.Errorf("codemap %s in colors is other text at %s", strings.Join(call, " "), firstDiff(plain, got))
			}
			color = false
		} else {
			got = withoutMeta(run(append(call, "--json")...))
		}
		if seen[name] {
			t.Fatalf("two calls write %s", name)
		}
		seen[name] = true
		path := filepath.Join(fixture.TestdataDir(), "golden", name)
		if *update {
			os.MkdirAll(filepath.Dir(path), 0o755)
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (go test -run TestGolden -update writes it)", name, err)
		} else if !bytes.Equal(got, want) {
			t.Errorf("codemap %s differs from %s at %s (go test -run TestGolden -update rewrites it; check the diff)",
				strings.Join(call, " "), path, firstDiff(got, want))
		}
	}
}

var (
	unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	seconds    = regexp.MustCompile(`\b\d+\.\d+s\b`) // the time a text answer took
	sgr        = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

func goldenName(call []string) string {
	return strings.Trim(unsafeName.ReplaceAllString(strings.Join(call, "_"), "-"), "-")
}

// withoutMeta drops the top-level "meta" object: times, hashes and the git state of the run.
func withoutMeta(out []byte) []byte {
	var kept []string
	skip := false
	for _, line := range strings.SplitAfter(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, `  "meta": {`):
			skip = true
		case skip:
			skip = !strings.HasPrefix(line, "  }")
		default:
			kept = append(kept, line)
		}
	}
	return []byte(strings.Join(kept, ""))
}

// firstDiff: the first line where got and want differ, with its number.
func firstDiff(got, want []byte) string {
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(g), len(w)) {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}
		if i < len(w) {
			wl = w[i]
		}
		if gl != wl {
			return fmt.Sprintf("line %d: got %q, want %q", i+1, gl, wl)
		}
	}
	return "the end"
}
