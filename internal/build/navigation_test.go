package build

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/fixture"
	"github.com/v-kravchenko/codemap/internal/snapshot"
)

// TestNavigationPresets: the routes of nav2-compose, nav2-compose-strings and nav3 in the fixture,
// and the methods that open each.
func TestNavigationPresets(t *testing.T) {
	root := fixture.FixtureRoot(t)
	c, err := config.LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	config.ApplyConfig(c)
	t.Cleanup(func() {
		d, _ := config.LoadConfig(t.TempDir())
		config.ApplyConfig(d)
	})
	b := NewBuilder(root, DiscoverModules(root), 2, func(string) {})
	b.Build()
	// the start of each NavHost and back stack; Wallet's is a route string of the project's own Page,
	// DocsGuide the other branch of an `if`, both unseen; Draft and Outbox the keys a deep link
	// matcher decodes
	if got, want := b.StartRoutesJSON(), `["\"feed","navapp/events/Shop","navapp/nav3dsl/Draft","navapp/nav3dsl/Inbox",`+
		`"navapp/nav3dsl/Outbox","navapp/sections/Onboarding",`+
		`"navapp/sections/PhotoGuide","navapp/tabs/TabHome","navapp/tie/TieStart","navapp/typed/Home"]`; got != want {
		t.Errorf("start routes %s, want %s", got, want)
	}

	// a function calling an inline function of its own file (`screen {}`) keeps its own lines, not
	// those of the inline body its SMAP maps back into the file
	for _, n := range b.Nodes {
		if n != nil && n.Kind == "M" && n.Name == "onboardingSteps" && n.LMin != 47 {
			t.Errorf("onboardingSteps lines %d-%d, want from 47", n.LMin, n.LMax)
		}
	}
	// while a copy of that inline function keeps the lines its caller wrote in it
	for e, l := range b.edgeLines {
		if src, dst := b.Nodes[e.Src], b.Nodes[e.Dst]; src.Name == "invoke" && dst.Name == "WelcomeScreen" &&
			strings.HasSuffix(b.Nodes[src.Owner].Name, "onboardingSteps$$inlined$screen$1$1") && l != 47 {
			t.Errorf("the copy of screen {} calls WelcomeScreen at line %d, want 47", l)
		}
	}

	opened := map[string][]string{}
	for e := range b.Edges {
		if e.Kind != snapshot.OPENS || b.Nodes[e.Dst].Kind != "ROUTE" {
			continue
		}
		m := b.Nodes[e.Src]
		name := strings.TrimPrefix(b.Nodes[m.Owner].Name, "navapp/") + "." + m.Name
		opened[b.Nodes[e.Dst].Sname] = append(opened[b.Nodes[e.Dst].Sname], name)
	}
	got := map[string][]string{}
	for _, s := range b.Screens {
		if s.Kind == "route" {
			slices.Sort(opened[s.Label])
			got[s.Label] = opened[s.Label]
		}
	}
	want := map[string][]string{
		// nav2-compose: NavHost's start, navigate(Route) and navigate(Route(args)) in clicks, a Flow;
		// opening the nested graph AuthGraph opens its start Login
		"Home":     {"typed/TypedAppKt.TypedApp"},
		"Profile":  {"typed/TypedAppKt.TypedApp$lambda$0$0$0$0$0"},
		"Settings": {"typed/SettingsViewModel$openSettings$1.invokeSuspend", "typed/TypedAppKt.TypedApp$lambda$0$0$0$1$0", "typed/TypedAppKt.TypedApp$lambda$0$0$1$0$0"},
		"Confirm":  {"typed/TypedAppKt.TypedApp$lambda$0$0$2"},
		"Login":    {"typed/TypedAppKt.TypedApp$lambda$0$0$0$2$0"},
		"Contacts": {"typed/TypedAppKt.TypedApp$lambda$0$0$0$3$0"},
		"TabHome":  {"tabs/TabsKt.TabsApp"}, // the start of a host whose graph DI fills
		// nav-events: a route set or posted on LiveData
		"Shop":     {"events/LiveEventsKt.ShopApp"},
		"Basket":   {"events/ShopViewModel.onBasket"},
		"Checkout": {"events/ShopViewModel.onCheckout"},
		// route_bases and child_bases: the project's own Page objects, opening the Section Cards
		// opens its first page; registering Cards in section() opens nothing
		"Wallet":     {"custom/PagesKt.PagesApp"},
		"CardList":   {"custom/PagesKt.PagesApp$lambda$0$0$0$0$0"},
		"CardLimits": {"custom/PagesKt.PagesApp$lambda$0$0$1$0$0$0"},
		// nav2-compose-strings: {id} and $id match any segment, the query is left out; "account" is a
		// nested graph that opens signin
		"feed":              {"strings/StringAppKt.StringApp", "strings/StringAppKt.StringApp$lambda$0$0$3$0$0$0"},
		"post/{id}":         {"strings/StringAppKt.StringApp$lambda$0$0$0$0$0"},
		"comments/{postId}": {"strings/StringAppKt.StringApp$lambda$0$0$2$0$0"},
		"signin":            {"strings/StringAppKt.StringApp$lambda$0$0$0$1$0"},
		// nav3: entry<T>, rememberNavBackStack(start), backStack.add(...)
		"Inbox":   {"nav3dsl/Nav3DslAppKt.Nav3DslApp"},
		"Message": {"nav3dsl/Nav3DslAppKt.Nav3DslApp$lambda$1$0$0$0"},
		"Compose": {"nav3dsl/Nav3DslAppKt.Nav3DslApp$lambda$1$1$0$0"},
		// nav3: the serializer handed to a deep link matcher, the fallback key
		"Draft":    {"nav3dsl/MailLinkActivity.<init>"},
		"Outbox":   {"nav3dsl/MailLinkActivity.<init>"},
		"MailHome": {"nav3dsl/MailLinkActivity.onCreate"},
		// nav3: `is T -> NavEntry(key)` in an entryProvider lambda
		"Catalog": {"nav3when/Nav3WhenAppKt.Nav3WhenApp"},
		"Item":    {"nav3when/Nav3WhenAppKt.Nav3WhenApp$lambda$2$0$0$0$0"},
		// nav2-compose through the project's own inline wrappers: section<T>(start) opens its start
		"Welcome": {"sections/SectionsAppKt.SectionsApp"},
		"Terms":   {"sections/SectionsAppKt$SectionsApp$1$1$1$1.invoke"},
		"About":   {"sections/SectionsAppKt$SectionsApp$1$1$1$2.invoke"},
		// a NavHost of the Activity's own, either the start
		"PhotoGuide": {"sections/GuideActivity.onCreate$lambda$0"},
		"DocsGuide":  {"sections/GuideActivity.onCreate$lambda$0"},
		// NavHost's start (navigation.start) and a button of the Activity open the two tabs
		"TieStart":  {"tie/ComposableSingletons$TieKt.lambda_1101734871$lambda$0"},
		"TieAlpha":  {"tie/ComposableSingletons$TieKt.lambda_1101734871$lambda$0$0$0"},
		"TieTarget": {"tie/ComposableSingletons$TieKt.lambda_1101734871$lambda$0$1$0$0$0$0", "tie/ComposableSingletons$TieKt.lambda_1101734871$lambda$0$1$0$1$0$0"},
		// nav3 entries DI modules add to a Set and a Map the Activity reads (di.multibinding)
		"MbFeed":  {"multibound/MbNavigator.<clinit>"},
		"MbPost":  {"multibound/ComposableSingletons$MultiboundKt.lambda_1442160871$lambda$0$0$0"},
		"PvNext":  {"provided/ProvidedActivity.onCreate$lambda$0$0$0$0$0"},
		"PvStart": {"provided/StartModule.provideStart"}, // the provider: DI hands the key to the navigator
		// scenes registering through an interface over a Set, a base's template method
		"ScFeed":   {"scenes/ScNavigator.<clinit>"},
		"ScDetail": {"scenes/ComposableSingletons$ScenesKt.lambda__911610120$lambda$0$0$0"},
		"ScLeft":   {"scenes/ScSideNavigator.<clinit>"},
		"ScRight":  {"scenes/ScSideNavigator.<clinit>"},
		"ScFlow":   {"scenes/ScFlowNavigator.<clinit>"},
	}
	if !reflect.DeepEqual(got, want) {
		for k, v := range want {
			if !reflect.DeepEqual(got[k], v) {
				t.Errorf("%s opened by %q, want %q", k, got[k], v)
			}
		}
		for k, v := range got {
			if _, ok := want[k]; !ok {
				t.Errorf("unexpected route %s opened by %q", k, v)
			}
		}
	}
}

func TestRouteSegments(t *testing.T) {
	for _, c := range []struct {
		open, route string
		match       bool
	}{
		{"post/42", "post/{id}", true},
		{"comments/\x01?sort=new", "comments/{postId}", true},
		{"post", "post/{id}", false},
		{"feed", "feed", true},
		{"feed/x", "feed", false},
		{"\x01", "feed", true},
	} {
		if got := segmentsMatch(routeSegments(c.open), routeSegments(c.route)); got != c.match {
			t.Errorf("%q against %q: %v, want %v", c.open, c.route, got, c.match)
		}
	}
}
