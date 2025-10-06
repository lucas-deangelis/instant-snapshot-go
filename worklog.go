package main

import (
	"math"
	"sort"
	"strings"
)

type WorklogEntry struct {
	Developer string
	Minutes   int
	Category  string
	Tags      []string
}

type SummaryOptions struct {
	MinMinutes    int
	TopCategories int
	TagPrefix     string
}

type DeveloperSummary struct {
	Name            string
	Minutes         int
	SharePercent    float64
	PrimaryCategory string
}

type CategorySummary struct {
	Name    string
	Minutes int
}

type SprintSummary struct {
	TotalMinutes    int
	TotalHours      float64
	Developers      []DeveloperSummary
	TopCategories   []CategorySummary
	HighlightedTags []string
}

func SummarizeWorklog(entries []WorklogEntry, opts SummaryOptions) SprintSummary {
	if opts.MinMinutes <= 0 {
		opts.MinMinutes = 1
	}
	if opts.TopCategories <= 0 {
		opts.TopCategories = 3
	}

	type developerAccumulator struct {
		minutes     int
		perCategory map[string]int
	}

	developers := make(map[string]*developerAccumulator)
	categories := make(map[string]int)
	highlighted := make(map[string]struct{})

	totalMinutes := 0

	for _, entry := range entries {
		if entry.Minutes < opts.MinMinutes {
			continue
		}

		name := strings.TrimSpace(entry.Developer)
		if name == "" {
			name = "unknown"
		}

		category := strings.TrimSpace(entry.Category)
		if category == "" {
			category = "uncategorized"
		}

		totalMinutes += entry.Minutes
		categories[category] += entry.Minutes

		acc, ok := developers[name]
		if !ok {
			acc = &developerAccumulator{perCategory: make(map[string]int)}
			developers[name] = acc
		}
		acc.minutes += entry.Minutes
		acc.perCategory[category] += entry.Minutes

		if opts.TagPrefix != "" {
			for _, tag := range entry.Tags {
				tag = strings.TrimSpace(tag)
				if strings.HasPrefix(tag, opts.TagPrefix) {
					highlighted[tag] = struct{}{}
				}
			}
		}
	}

	summary := SprintSummary{TotalMinutes: totalMinutes}

	if totalMinutes > 0 {
		summary.TotalHours = math.Round((float64(totalMinutes)/60)*10) / 10
	}

	summary.Developers = make([]DeveloperSummary, 0, len(developers))
	for name, acc := range developers {
		share := 0.0
		if totalMinutes > 0 {
			share = math.Round((float64(acc.minutes)/float64(totalMinutes))*1000) / 10
		}

		primaryCategory := ""
		primaryMinutes := -1
		for category, minutes := range acc.perCategory {
			if minutes > primaryMinutes || (minutes == primaryMinutes && category < primaryCategory) {
				primaryCategory = category
				primaryMinutes = minutes
			}
		}

		summary.Developers = append(summary.Developers, DeveloperSummary{
			Name:            name,
			Minutes:         acc.minutes,
			SharePercent:    share,
			PrimaryCategory: primaryCategory,
		})
	}

	sort.Slice(summary.Developers, func(i, j int) bool {
		if summary.Developers[i].Minutes == summary.Developers[j].Minutes {
			return summary.Developers[i].Name < summary.Developers[j].Name
		}
		return summary.Developers[i].Minutes > summary.Developers[j].Minutes
	})

	topCategories := make([]CategorySummary, 0, len(categories))
	for category, minutes := range categories {
		topCategories = append(topCategories, CategorySummary{
			Name:    category,
			Minutes: minutes,
		})
	}

	sort.Slice(topCategories, func(i, j int) bool {
		if topCategories[i].Minutes == topCategories[j].Minutes {
			return topCategories[i].Name < topCategories[j].Name
		}
		return topCategories[i].Minutes > topCategories[j].Minutes
	})

	if len(topCategories) > opts.TopCategories {
		topCategories = topCategories[:opts.TopCategories]
	}

	summary.TopCategories = topCategories

	if len(highlighted) > 0 {
		summary.HighlightedTags = make([]string, 0, len(highlighted))
		for tag := range highlighted {
			summary.HighlightedTags = append(summary.HighlightedTags, tag)
		}
		sort.Strings(summary.HighlightedTags)
	}

	return summary
}
