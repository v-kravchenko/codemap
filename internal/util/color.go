package util

import (
	"os"
	"strings"
	"unicode/utf8"
)

// The styles of the text answers: SGR codes of the 16 base colors, which a terminal's theme maps to
// colors readable on its background, dark or light.
const (
	StyleHead    = "1"    // a heading: Changed:, Screens: 6, Compose routes
	StyleName    = "1;36" // a screen or a class the answer is about
	StyleChanged = "1;33" // a changed symbol
	StyleModule  = "32"   // a module
	StyleDim     = "2"    // what explains: locations, arrows, hosts, timings
	StyleWarn    = "33"   // a warning
)

// Color: whether stdout's text answers carry colors (decisions/0044): on a terminal, unless NO_COLOR
// is set or TERM is dumb; CLICOLOR_FORCE or FORCE_COLOR turn them on elsewhere (a recorder, less -R).
// --json and files never do.
var Color = colorOn()

func colorOn() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if f := cmpEnv("CLICOLOR_FORCE", "FORCE_COLOR"); f != "" && f != "0" {
		return enableVT()
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	st, err := os.Stdout.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0 && enableVT()
}

func cmpEnv(names ...string) string {
	for _, n := range names {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

// Paint: s in the style, or s as is without colors.
func Paint(style, s string) string {
	if !Color || s == "" || style == "" {
		return s
	}
	return "\x1b[" + style + "m" + s + "\x1b[0m"
}

// PaintPad: s in the style, padded with spaces outside the colors to width runes, as %-*s pads.
func PaintPad(style, s string, width int) string {
	return Paint(style, s) + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}
