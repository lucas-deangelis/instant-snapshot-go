package main

import (
	"testing"

	"github.com/hexops/autogold/v2"
)

func TestSummarizeWorklog_InlineSnapshot(t *testing.T) {
	entries := []WorklogEntry{
		{Developer: "Dana", Minutes: 75, Category: "maintenance", Tags: []string{"incident:patch", "jira:OPS-2"}},
		{Developer: "Eli", Minutes: 50, Category: "maintenance", Tags: []string{"jira:OPS-1"}},
		{Developer: "Dana", Minutes: 40, Category: "feature", Tags: []string{"incident:follow-up"}},
		{Developer: "Eli", Minutes: 12, Category: "support", Tags: []string{"note:triage"}},
	}

	summary := SummarizeWorklog(entries, SummaryOptions{
		MinMinutes:    10,
		TopCategories: 2,
		TagPrefix:     "incident:",
	})

	// Start with Expect(nil) so autogold will inline the snapshot for you on the next update run.
	autogold.Expect(nil).Equal(t, summary)
}
