// builder.go provides a specialized string builder wrapper for line-oriented
// terminal frame composition.

package ui

import "strings"

// LineBuilder wraps strings.Builder with helper methods for line-based rendering
type LineBuilder struct {
	strings.Builder
}

// WriteLine appends a string and a newline
func (b *LineBuilder) WriteLine(s string) {
	b.WriteString(s)
	b.WriteByte('\n')
}
