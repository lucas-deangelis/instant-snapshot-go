package main

import (
	"testing"

	"github.com/hexops/autogold/v2"
)

func TestSummarizeWorklog_TableDrivenSnapshots(t *testing.T) {
	tests := []struct {
		name   string
		opts   SummaryOptions
		expect autogold.Value
	}{
		{
			name: "lenient",
			opts: SummaryOptions{
				MinMinutes:    10,
				TopCategories: 4,
				TagPrefix:     "incident:",
			},
			expect: autogold.Expect(nil),
		},
		{
			name: "strict",
			opts: SummaryOptions{
				MinMinutes:    60,
				TopCategories: 2,
				TagPrefix:     "incident:",
			},
			expect: autogold.Expect(nil),
		},
		{
			name: "jira-tags",
			opts: SummaryOptions{
				MinMinutes:    25,
				TopCategories: 5,
				TagPrefix:     "jira:",
			},
			expect: autogold.Expect(nil),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			summary := SummarizeWorklog(cloneDemoWorklog(), tt.opts)
			tt.expect.Equal(t, summary)
		})
	}
}
