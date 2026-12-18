package build

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/v-kravchenko/codemap/internal/config"
	"github.com/v-kravchenko/codemap/internal/fixture"
)

// A class build cannot read is named on stderr with its cause, not only counted in the stats.
func TestBuildWarnsOfBadClass(t *testing.T) {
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
	var cut string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if cut == "" && err == nil && strings.HasSuffix(p, ".class") {
			if data, _ := os.ReadFile(p); len(data) > 1000 {
				os.WriteFile(p, data[:len(data)/2], 0o644)
				cut, _ = filepath.Rel(root, p)
			}
		}
		return nil
	})
	var logged []string
	b := NewBuilder(root, DiscoverModules(root), 2, func(s string) { logged = append(logged, s) })
	b.Build()
	if b.Stats["parse_errors"] != "1" || len(logged) != 1 || !strings.Contains(logged[0], cut+" left out of the map: bad class file") {
		t.Errorf("cut %s: parse_errors %s, logged %q", cut, b.Stats["parse_errors"], logged)
	}
}
