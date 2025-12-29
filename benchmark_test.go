package namespacer

import (
	"regexp"
	"testing"
)

var validFormatRegex = regexp.MustCompile(`^%([+# -])?([0-9]+)?[vdxXbop]$`)

func BenchmarkValidateFormatCurrent(b *testing.B) {
	formats := []string{
		"%d", "%+d", "%-10d", "%010d", "%x", "% d", "%+#d", "%+#v",
		"%+p", "%#x", "%10d", "%100d", "%%%d", "%%%+d", "%%% d",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, format := range formats {
			ValidateFormat(format)
		}
	}
}

func BenchmarkValidateFormatRegex(b *testing.B) {
	formats := []string{
		"%d", "%+d", "%-10d", "%010d", "%x", "% d", "%+#d", "%+#v",
		"%+p", "%#x", "%10d", "%100d", "%%%d", "%%%+d", "%%% d",
	}

	// Simple regex check (would need more logic for full validation)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, format := range formats {
			validFormatRegex.MatchString(format)
		}
	}
}
