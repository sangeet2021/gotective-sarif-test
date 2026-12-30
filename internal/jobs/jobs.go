// Package jobs runs background work.
package jobs

import (
	"example.com/sarif-test/internal/api"
)

// Run returns the result of the job.
func Run() string { return api.Response("done") }
