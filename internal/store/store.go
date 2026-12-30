// Package store keeps data.
package store

import (
	"example.com/sarif-test/internal/api"
)

// Load returns the stored message.
func Load() string { return api.Response("stored") }
