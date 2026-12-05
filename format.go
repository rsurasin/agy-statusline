package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// effortSegment renders the model reasoning effort level: "effort:high".
// Returns "" if model is nil or effort is not reported.
func effortSegment(model *Model) string {
	if model == nil || model.Effort == "" {
		return ""
	}

	level := strings.ToLower(strings.TrimSpace(model.Effort))
	color := white
	switch level {
	case "low":
		color = green
	case "medium":
		color = cyan
	case "high":
		color = yellow
	case "max":
		color = red
	}

	return "effort" + dim + ":" + reset + color + level + reset
}

// cycleModeSegment renders the active cycle mode (plan, auto, accept-edits).
// Returns "" in default mode.
func cycleModeSegment(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		return ""
	}

	color := white
	switch mode {
	case "plan":
		color = yellow
	case "auto":
		color = green
	case "accept-edits":
		color = cyan
	}

	return color + mode + reset
}

// contextSegment renders the context window segment: "149k/1m 14%".
func contextSegment(ctx *ContextWindow) string {
	// Derive used tokens from UsedPercentage × window size rather than summing
	// TotalInputTokens + TotalOutputTokens. UsedPercentage reflects the active
	// context occupancy including cache tokens and overhead, keeping the
	// displayed "Nk/Nk N%" self-consistent.
	used := int(float64(ctx.ContextWindowSize) * ctx.UsedPercentage / 100)
	total := ctx.ContextWindowSize
	pct := int(math.Round(ctx.UsedPercentage))

	color := utilizationColor(pct)

	return fmt.Sprintf("%s/%s %s%d%%%s",
		humanTokens(used), humanTokens(total),
		color+bold, pct, reset)
}

// utilizationColor returns the threshold ANSI color for a 0–100 percentage.
func utilizationColor(pct int) string {
	switch {
	case pct >= 80:
		return red
	case pct >= 50:
		return yellow
	default:
		return green
	}
}

// humanTokens formats a token count as a compact, human-friendly string.
// Uses one decimal place for sub-10k and million-scale values while dropping
// trailing ".0" (so 1,048,576 renders as "1m" rather than "1.0m"):
//
//	1500    → "1.5k"
//	43000   → "43k"
//	1048576 → "1m"
//	1500000 → "1.5m"
func humanTokens(n int) string {
	switch {
	case n >= 1_000_000:
		f := float64(n) / 1_000_000
		s := fmt.Sprintf("%.1f", f)
		return strings.TrimSuffix(s, ".0") + "m"
	case n >= 1_000:
		f := float64(n) / 1_000
		if n < 10_000 {
			s := fmt.Sprintf("%.1f", f)
			return strings.TrimSuffix(s, ".0") + "k"
		}
		return fmt.Sprintf("%.0fk", f)
	default:
		return strconv.Itoa(n)
	}
}

// costSegment renders estimated session spend: "$0.42" or "~$0.42".
// Returns "" if cost is nil or zero.
func costSegment(cost *Cost) string {
	if cost == nil || cost.TotalUSD <= 0 {
		return ""
	}
	prefix := ""
	if cost.Estimated {
		prefix = dim + "~" + reset
	}
	return fmt.Sprintf("%s$%.2f", prefix, cost.TotalUSD)
}

// formatDuration formats a positive duration compactly.
// Weekly buckets (or durations >= 24h): "2d 22h"  |  Shorter buckets: "3h 29m"
func formatDuration(dur time.Duration, weekly bool) string {
	if dur <= 0 {
		return "now"
	}

	if weekly || dur >= 24*time.Hour {
		days := int(dur.Hours()) / 24
		hours := int(dur.Hours()) % 24
		return fmt.Sprintf("%dd %dh", days, hours)
	}

	hours := int(dur.Hours())
	mins := int(dur.Minutes()) % 60
	return fmt.Sprintf("%dh %dm", hours, mins)
}

// timeUntilReset parses an ISO 8601 timestamp and returns a compact duration.
func timeUntilReset(isoStr string, weekly bool) string {
	if isoStr == "" {
		return ""
	}

	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999-07:00",
		"2006-01-02T15:04:05.999999Z",
		"2006-01-02T15:04:05-07:00",
		"2006-01-02T15:04:05Z",
	}

	var t time.Time
	var err error
	for _, layout := range formats {
		t, err = time.Parse(layout, isoStr)
		if err == nil {
			break
		}
	}
	if err != nil {
		return ""
	}

	return formatDuration(time.Until(t), weekly)
}
