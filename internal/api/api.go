// Package api makes responses.
package api

import (
	"example.com/sarif-test/internal/clock"
	"example.com/sarif-test/internal/text"
)

// Response returns a message with the time.
func Response(s string) string { return clock.Now() + " " + text.Quote(s) }
