package report

import (
	"fmt"
	"os"
	"regexp"
)

// PlaceholderPattern matches a single {name} placeholder in a -format
// template. Names may contain letters, digits and underscores.
var PlaceholderPattern = regexp.MustCompile(`\{[A-Za-z0-9_]+\}`)

// RenderText builds the Waybar "text" label from a -format template.
//
// An empty template selects the caller-provided fallback layout. Any other
// template is rendered literally: each {name} placeholder is replaced by its
// value and everything else is copied through unchanged. Unknown placeholders
// are left as-is and reported on stderr, so a typo never blanks the module.
func RenderText(format string, values map[string]string, fallback string) string {
	if format == "" {
		return fallback
	}

	return PlaceholderPattern.ReplaceAllStringFunc(format, func(match string) string {
		name := match[1 : len(match)-1]
		if v, ok := values[name]; ok {
			return v
		}
		fmt.Fprintf(os.Stderr, "unknown format placeholder %s\n", match)
		return match
	})
}
