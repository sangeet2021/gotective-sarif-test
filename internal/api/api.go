// Package api makes responses.
package api

import (
	"example.com/sarif-test/internal/text"
)

// Response returns a message.
func Response(s string) string { return text.Quote(s) }
