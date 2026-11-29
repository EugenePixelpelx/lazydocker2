package utils

import (
	"runtime"
	"strings"
)

// QuoteCommandArgument preserves one argument through the application's argv
// parser and a POSIX shell. Use it as a complete, unquoted template action.
func QuoteCommandArgument(value string) string {
	if runtime.GOOS == "windows" {
		return quoteWindowsArgument(value)
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(value) + `"`
}

// Windows argv quoting doubles backslashes only before quotes and at the end.
func quoteWindowsArgument(value string) string {
	var output strings.Builder
	output.WriteByte('"')
	slashes := 0
	for _, r := range value {
		if r == '\\' {
			slashes++
			continue
		}
		if r == '"' {
			output.WriteString(strings.Repeat("\\", slashes*2+1))
		} else {
			output.WriteString(strings.Repeat("\\", slashes))
		}
		slashes = 0
		output.WriteRune(r)
	}
	output.WriteString(strings.Repeat("\\", slashes*2))
	output.WriteByte('"')
	return output.String()
}
