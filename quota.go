package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type parsedQuotaKey struct {
	raw    string
	prefix string
	short  string
	weekly bool
}

// quotaSegments renders all active Antigravity quota buckets in deterministic
// order (shorter windows before weekly, then alphabetically by key).
func quotaSegments(quota map[string]QuotaBucket) []string {
	if len(quota) == 0 {
		return nil
	}

	var keys []parsedQuotaKey
	shortCounts := make(map[string]int)

	for k, b := range quota {
		if b.Disabled || (b.RemainingFraction == nil && b.RemainingAmount == nil) {
			continue
		}
		pk := parseQuotaKey(k)
		keys = append(keys, pk)
		shortCounts[pk.short]++
	}

	if len(keys) == 0 {
		return nil
	}

	sort.Slice(keys, func(i, j int) bool {
		if keys[i].weekly != keys[j].weekly {
			return !keys[i].weekly // shorter windows first (e.g. 5h before 7d)
		}
		return keys[i].raw < keys[j].raw
	})

	segments := make([]string, 0, len(keys))
	for _, pk := range keys {
		label := pk.short
		if shortCounts[pk.short] > 1 && pk.prefix != "" {
			label = pk.prefix + ":" + pk.short
		}

		bucket := quota[pk.raw]
		fillColor := cyan
		if pk.weekly {
			fillColor = blue
		}

		if seg := renderQuotaBucket(label, bucket, pk.weekly, fillColor); seg != "" {
			segments = append(segments, seg)
		}
	}

	return segments
}

// parseQuotaKey extracts a compact display label and window class from a quota
// bucket ID (e.g. "gemini-weekly" -> prefix="gemini", short="7d", weekly=true).
func parseQuotaKey(key string) parsedQuotaKey {
	norm := strings.ToLower(strings.ReplaceAll(key, "_", "-"))

	suffixes := []struct {
		match  string
		short  string
		weekly bool
	}{
		{"five-hour", "5h", false},
		{"5h", "5h", false},
		{"hourly", "1h", false},
		{"1h", "1h", false},
		{"daily", "1d", false},
		{"24h", "1d", false},
		{"1d", "1d", false},
		{"weekly", "7d", true},
		{"7d", "7d", true},
	}

	for _, s := range suffixes {
		if norm == s.match {
			return parsedQuotaKey{raw: key, short: s.short, weekly: s.weekly}
		}
		if strings.HasSuffix(norm, "-"+s.match) {
			prefix := strings.TrimSuffix(norm, "-"+s.match)
			return parsedQuotaKey{raw: key, prefix: prefix, short: s.short, weekly: s.weekly}
		}
	}

	weekly := strings.Contains(norm, "week") || strings.Contains(norm, "7d")
	return parsedQuotaKey{raw: key, short: key, weekly: weekly}
}

// renderQuotaBucket renders a single quota bucket: "7d ●●○○○ 43% (2d 22h)".
func renderQuotaBucket(label string, bucket QuotaBucket, weekly bool, fillColor string) string {
	var seg string

	if bucket.RemainingFraction != nil {
		rem := *bucket.RemainingFraction
		if rem < 0 {
			rem = 0
		}
		if rem > 1 {
			rem = 1
		}
		utilization := (1.0 - rem) * 100
		pct := int(math.Round(utilization))

		pctColor := utilizationColor(pct)

		// 5 circles: each represents 20%. Adding 10 before dividing rounds to
		// the nearest circle rather than truncating:
		//
		//	 0–9%   → ○○○○○  (0 filled)
		//	10–29%  → ●○○○○  (1 filled)
		//	30–49%  → ●●○○○  (2 filled)
		//	50–69%  → ●●●○○  (3 filled)
		//	70–89%  → ●●●●○  (4 filled)
		//	90–100% → ●●●●●  (5 filled)
		filled := (pct + 10) / 20
		if filled > 5 {
			filled = 5
		}
		empty := 5 - filled

		var circleBar string
		if filled > 0 {
			circleBar += fillColor + strings.Repeat("●", filled) + reset
		}
		if empty > 0 {
			circleBar += dim + strings.Repeat("○", empty) + reset
		}

		seg = fmt.Sprintf("%s %s %s%d%%%s", label, circleBar, pctColor+bold, pct, reset)
	} else if bucket.RemainingAmount != nil {
		seg = fmt.Sprintf("%s %s%s left%s", label, green+bold, humanTokens(int(math.Round(*bucket.RemainingAmount))), reset)
	} else {
		return ""
	}

	if remaining := quotaResetDuration(bucket, weekly); remaining != "" {
		seg += dim + " (" + reset + remaining + dim + ")" + reset
	}

	return seg
}

// quotaResetDuration returns the formatted countdown until a bucket resets,
// preferring reset_in_seconds and falling back to reset_time.
func quotaResetDuration(bucket QuotaBucket, weekly bool) string {
	if bucket.ResetInSeconds != nil {
		dur := time.Duration(*bucket.ResetInSeconds) * time.Second
		return formatDuration(dur, weekly)
	}
	if bucket.ResetTime != "" {
		return timeUntilReset(bucket.ResetTime, weekly)
	}
	return ""
}
