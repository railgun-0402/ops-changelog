package formatter

import (
	"strings"
	"testing"
	"time"

	gh "github.com/railgun-0402/ops-changelog/internal/github"
)

func TestPrintPRs(t *testing.T) {
	since := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	pr := gh.PR{
		Number:   42,
		Title:    "Update cache",
		Author:   "alice",
		URL:      "https://github.com/org/repo/pull/42",
		MergedAt: time.Date(2026, 1, 2, 10, 30, 0, 0, time.FixedZone("JST", 9*60*60)),
	}
	labelled := pr
	labelled.Labels = []string{"service:api", "bug"}
	entry := strings.Repeat("─", 72) + "\n" +
		"[2026-01-02 01:30]  #42  Update cache\n" +
		"  Author : alice\n" +
		"  URL    : https://github.com/org/repo/pull/42\n"

	for _, tt := range []struct {
		name    string
		service string
		prs     []gh.PR
		want    string
	}{
		{"empty", "", nil, "No merged PRs found for all services in org/repo since 2026-01-02 00:00 UTC\n"},
		{"empty service", "api", nil, "No merged PRs found for service:api in org/repo since 2026-01-02 00:00 UTC\n"},
		{"no labels", "", []gh.PR{pr}, "Merged PRs for all services in org/repo (since 2026-01-02 00:00 UTC)\n" + entry + "\n"},
		{"service", "api", []gh.PR{labelled}, "Merged PRs for service:api in org/repo (since 2026-01-02 00:00 UTC)\n" + entry + "  Labels : service:api, bug\n\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			PrintPRs(&out, tt.prs, "org/repo", tt.service, since)
			if got := out.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
