package query

import "testing"

// TestFindFilter: the filter before the regexp passes every name the pattern matches: alternatives,
// \b and a pattern over a class and its member (each was answered with nothing).
func TestFindFilter(t *testing.T) {
	for _, c := range []struct {
		pattern string
		parts   []string
		want    bool
	}{
		{"Dao$", []string{"TopicDao"}, true},
		{"Repository$|Dao$", []string{"TopicDao"}, true},
		{"Repository$|Dao$", []string{"TopicsRepository"}, true},
		{"Repository$|Dao$", []string{"TopicMapper"}, false},
		{`UserData\b`, []string{"UserData"}, true},
		{`UserData\b`, []string{"UserPrefs"}, false},
		{"ButtonsKt.PrimaryButton", []string{"com/x/ButtonsKt", ".", "PrimaryButton"}, true},
		{"core.ui.Buttons", []string{"com/x/core/ui/ButtonsKt"}, true},
		{`Main\$Inner`, []string{"com/x/Main$Inner"}, true},
		{"(Topic)+s", []string{"Topics"}, true},
		{"Topics?Vm", []string{"TopicVm"}, true},
		{"[a-z]+", []string{"x"}, true},  // nothing required
		{"Foo(", []string{"Foo("}, true}, // not a regexp: the text itself
		{"Foo(", []string{"Foo"}, false},
		{"ÜBER", []string{"über"}, true}, // case beyond ASCII is the regexp's
	} {
		var buf []byte
		if got := holds(needs(c.pattern), &buf, c.parts...); got != c.want {
			t.Errorf("%q over %q: %v, want %v (needs %q)", c.pattern, c.parts, got, c.want, needs(c.pattern))
		}
	}
}

// TestKotlinModuleName: the suffix kotlinc gives an `internal` member of a module's class.
func TestKotlinModuleName(t *testing.T) {
	for dir, want := range map[string]string{"app": "app", "feature-x": "feature_x", "impl": "impl", "data.v2": "data_v2"} {
		if got := kotlinModuleName(dir); got != want {
			t.Errorf("kotlinModuleName(%q) = %q, want %q", dir, got, want)
		}
	}
}
