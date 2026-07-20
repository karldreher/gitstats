// Package poller runs the GitHub commit polling loop and updates metrics.
package poller

import (
	"context"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/karldreher/gitstats/internal/ghclient"
	"github.com/karldreher/gitstats/internal/metrics"
	"github.com/karldreher/gitstats/internal/persistence"
)

var pollReady atomic.Bool

var conventionalRE = regexp.MustCompile(
	`^(feat|fix|docs|style|refactor|perf|test|chore)(\(.+\))?: .{1,50}`,
)
var commitTypeRE = regexp.MustCompile(
	`^(feat|fix|docs|style|refactor|perf|test|chore)`,
)

// IsReady reports whether at least one poll has completed successfully.
func IsReady() bool { return pollReady.Load() }

// Run starts the polling loop. It runs an immediate first poll, then ticks
// every POLL_INTERVAL_MINUTES (default 15). Blocks until ctx is cancelled.
func Run(ctx context.Context, client *ghclient.Client, store persistence.StateStore) {
	interval := pollInterval()
	doPoll(client, store)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			doPoll(client, store)
		case <-ctx.Done():
			return
		}
	}
}

func doPoll(client *ghclient.Client, store persistence.StateStore) {
	since := resolveSince(client.Mode(), store)
	log.Printf("polling since %s", since.Format(time.RFC3339))

	commits, err := client.FetchCommits(since)
	if err != nil {
		log.Println("poll error:", err)
		return
	}
	log.Printf("fetched %d commits", len(commits))

	repoCount := map[string]int{}
	for _, c := range commits {
		commitType, conventional := parseConventional(c.Message)
		conventionalType := metrics.ConventionalTypeLabel(commitType, conventional)
		breaking := parseBreaking(c.Message)
		metrics.CommitsTotal.WithLabelValues(c.Repo, c.Author, commitType, conventional, conventionalType, breaking).Inc()
		if store != nil {
			_ = store.Increment(persistence.LabelKey(c.Repo, c.Author, commitType, conventional, breaking))
		}
		repoCount[c.Repo]++
	}
	for repo, n := range repoCount {
		log.Printf("  repo %s: %d commits", repo, n)
	}

	if store != nil {
		_ = store.Set(persistence.KeyLastPolledAt, float64(time.Now().Unix()))
		if err := store.Flush(); err != nil {
			log.Println("persistence flush error:", err)
		}
	}

	if pollReady.CompareAndSwap(false, true) {
		log.Printf("first poll complete, readiness probe will now return 200")
	}
}

func resolveSince(mode ghclient.Mode, store persistence.StateStore) time.Time {
	if store != nil {
		if state, err := store.Load(); err == nil {
			if ts, ok := state[persistence.KeyLastPolledAt]; ok && ts > 0 {
				t := time.Unix(int64(ts), 0)
				log.Printf("resuming from last poll at %s", t.Format(time.RFC3339))
				return t
			}
		}
	}
	if mode == ghclient.PersonalMode {
		t := time.Now().AddDate(0, 0, -30)
		log.Printf("no prior state: starting 30-day backfill from %s", t.Format(time.RFC3339))
		return t
	}
	log.Printf("no prior state: org mode, polling from now")
	return time.Now()
}

func parseConventional(message string) (commitType, conventional string) {
	subject := strings.SplitN(message, "\n", 2)[0]
	if conventionalRE.MatchString(subject) {
		if m := commitTypeRE.FindString(subject); m != "" {
			return m, "true"
		}
	}
	return "undefined", "false"
}

// parseBreaking reports whether the commit's subject line contains an
// exclamation point, e.g. the conventional-commit breaking-change marker
// (`feat!:`, `feat(scope)!:`). Returns "true" or "false".
func parseBreaking(message string) string {
	subject := strings.SplitN(message, "\n", 2)[0]
	if strings.Contains(subject, "!") {
		return "true"
	}
	return "false"
}

func pollInterval() time.Duration {
	if v := os.Getenv("POLL_INTERVAL_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Minute
		}
	}
	return 15 * time.Minute
}
