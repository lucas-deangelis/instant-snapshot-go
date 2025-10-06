package main

import (
	"testing"

	"github.com/hexops/autogold/v2"
)

var demoWorklog = []WorklogEntry{
	{Developer: "Ana", Minutes: 90, Category: "feature", Tags: []string{"jira:PAY-32", "incident:follow-up"}},
	{Developer: "Ben", Minutes: 45, Category: "bugfix", Tags: []string{"incident:hotfix", "jira:BUG-19"}},
	{Developer: "Ana", Minutes: 30, Category: "research", Tags: []string{"note:spike"}},
	{Developer: "Cara", Minutes: 120, Category: "feature", Tags: []string{"jira:UX-5"}},
	{Developer: "Ben", Minutes: 15, Category: "", Tags: []string{"chore:cleanup"}},
	{Developer: "", Minutes: 60, Category: "support", Tags: []string{"incident:oncall", "jira:SUP-9"}},
	{Developer: "Cara", Minutes: 10, Category: "feature", Tags: []string{"note:pairing"}},
}

func cloneDemoWorklog() []WorklogEntry {
	cloned := make([]WorklogEntry, len(demoWorklog))
	for i, entry := range demoWorklog {
		copied := entry
		if entry.Tags != nil {
			copied.Tags = make([]string, len(entry.Tags))
			copy(copied.Tags, entry.Tags)
		}
		cloned[i] = copied
	}
	return cloned
}

func TestSummarizeWorklog_FileSnapshot(t *testing.T) {
	summary := SummarizeWorklog(cloneDemoWorklog(), SummaryOptions{
		MinMinutes:    20,
		TopCategories: 3,
		TagPrefix:     "incident:",
	})

	autogold.ExpectFile(t, summary)
}
