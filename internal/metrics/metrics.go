// Package metrics defines the Prometheus metrics exported by tacoma.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// CommitsTotal counts commits processed, partitioned by repo, author, type, and conventional-commit flag.
var CommitsTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gitstats_commits",
		Help: "Total number of commits received, labeled by repo, author, prefix, conventional compliance, conventional commit type, and breaking-change flag.",
	},
	[]string{"repo", "author", "prefix", "conventional", "conventional_type", "breaking"},
)

// ConventionalTypeLabel returns the conventional_type label value: commitType
// when conventional is "true", or "" (Prometheus's canonical empty label
// value, standing in for "not applicable") otherwise.
func ConventionalTypeLabel(commitType, conventional string) string {
	if conventional == "true" {
		return commitType
	}
	return ""
}
