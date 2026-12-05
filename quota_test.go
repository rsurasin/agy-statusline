package main

import (
	"strings"
	"testing"
	"time"
)

func floatPtr(v float64) *float64 { return &v }
func int64Ptr(v int64) *int64     { return &v }

func TestParseQuotaKey(t *testing.T) {
	tests := []struct {
		key        string
		wantPrefix string
		wantShort  string
		wantWeekly bool
	}{
		{"gemini-weekly", "gemini", "7d", true},
		{"claude-5h", "claude", "5h", false},
		{"five_hour", "", "5h", false},
		{"weekly", "", "7d", true},
		{"gemini-daily", "gemini", "1d", false},
		{"custom-pool", "", "custom-pool", false},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := parseQuotaKey(tt.key)
			if got.prefix != tt.wantPrefix || got.short != tt.wantShort || got.weekly != tt.wantWeekly {
				t.Errorf("parseQuotaKey(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tt.key, got.prefix, got.short, got.weekly,
					tt.wantPrefix, tt.wantShort, tt.wantWeekly)
			}
		})
	}
}

func TestRenderQuotaBucketCircles(t *testing.T) {
	tests := []struct {
		name       string
		remaining  float64
		wantPct    string
		wantFilled int
		wantEmpty  int
		wantColor  string
	}{
		{"0% used (1.0 remaining)", 1.0, "0%", 0, 5, green},
		{"6% used (0.9378 remaining)", 0.9378, "6%", 0, 5, green},
		{"10% used (0.90 remaining)", 0.90, "10%", 1, 4, green},
		{"43% used (0.57 remaining)", 0.57, "43%", 2, 3, green},
		{"50% used (0.50 remaining)", 0.50, "50%", 3, 2, yellow},
		{"85% used (0.15 remaining)", 0.15, "85%", 4, 1, red},
		{"90% used (0.10 remaining)", 0.10, "90%", 5, 0, red},
		{"100% used (0.0 remaining)", 0.0, "100%", 5, 0, red},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bucket := QuotaBucket{RemainingFraction: floatPtr(tt.remaining)}
			got := renderQuotaBucket("5h", bucket, false, cyan)
			plain := stripANSI(got)

			if !strings.Contains(plain, tt.wantPct) {
				t.Errorf("plain = %q, want to contain %q", plain, tt.wantPct)
			}
			if filled := strings.Count(plain, "●"); filled != tt.wantFilled {
				t.Errorf("filled = %d, want %d (plain=%q)", filled, tt.wantFilled, plain)
			}
			if empty := strings.Count(plain, "○"); empty != tt.wantEmpty {
				t.Errorf("empty = %d, want %d (plain=%q)", empty, tt.wantEmpty, plain)
			}
			if !strings.Contains(got, tt.wantColor) {
				t.Errorf("missing expected color %q", tt.wantColor)
			}
		})
	}
}

func TestQuotaSegmentsOrderingAndDisambiguation(t *testing.T) {
	t.Run("single provider uses compact labels and orders 5h before 7d", func(t *testing.T) {
		quota := map[string]QuotaBucket{
			"gemini-weekly": {
				RemainingFraction: floatPtr(0.57),
				ResetInSeconds:    int64Ptr(2*86400 + 22*3600),
			},
			"gemini-5h": {
				RemainingFraction: floatPtr(0.90),
				ResetInSeconds:    int64Ptr(3*3600 + 29*60),
			},
		}

		segs := quotaSegments(quota)
		if len(segs) != 2 {
			t.Fatalf("len(segs) = %d, want 2", len(segs))
		}

		first := stripANSI(segs[0])
		second := stripANSI(segs[1])

		if !strings.HasPrefix(first, "5h ") || !strings.Contains(first, "(3h 29m)") {
			t.Errorf("first segment = %q, want 5h bucket with (3h 29m)", first)
		}
		if !strings.HasPrefix(second, "7d ") || !strings.Contains(second, "(2d 22h)") {
			t.Errorf("second segment = %q, want 7d bucket with (2d 22h)", second)
		}
	})

	t.Run("multiple providers disambiguate colliding short labels", func(t *testing.T) {
		quota := map[string]QuotaBucket{
			"gemini-weekly": {RemainingFraction: floatPtr(0.80)},
			"claude-weekly": {RemainingFraction: floatPtr(0.40)},
		}

		segs := quotaSegments(quota)
		if len(segs) != 2 {
			t.Fatalf("len(segs) = %d, want 2", len(segs))
		}

		first := stripANSI(segs[0])
		second := stripANSI(segs[1])

		if !strings.HasPrefix(first, "claude:7d ") {
			t.Errorf("first = %q, want claude:7d prefix", first)
		}
		if !strings.HasPrefix(second, "gemini:7d ") {
			t.Errorf("second = %q, want gemini:7d prefix", second)
		}
	})

	t.Run("disabled buckets are skipped", func(t *testing.T) {
		quota := map[string]QuotaBucket{
			"gemini-weekly": {RemainingFraction: floatPtr(0.5), Disabled: true},
		}
		if segs := quotaSegments(quota); len(segs) != 0 {
			t.Errorf("expected disabled bucket to be skipped, got %v", segs)
		}
	})

	t.Run("falls back to reset_time when reset_in_seconds is nil", func(t *testing.T) {
		future := time.Now().Add(3*time.Hour + 29*time.Minute + 30*time.Second).Format(time.RFC3339)
		quota := map[string]QuotaBucket{
			"gemini-5h": {
				RemainingFraction: floatPtr(0.90),
				ResetTime:         future,
			},
		}
		segs := quotaSegments(quota)
		if len(segs) != 1 {
			t.Fatalf("len(segs) = %d, want 1", len(segs))
		}
		if plain := stripANSI(segs[0]); !strings.Contains(plain, "(3h 29m)") {
			t.Errorf("plain = %q, want to contain (3h 29m)", plain)
		}
	})

	t.Run("remaining_amount fallback", func(t *testing.T) {
		quota := map[string]QuotaBucket{
			"credits": {RemainingAmount: floatPtr(5000)},
		}
		segs := quotaSegments(quota)
		if len(segs) != 1 {
			t.Fatalf("len(segs) = %d, want 1", len(segs))
		}
		if plain := stripANSI(segs[0]); plain != "credits 5k left" {
			t.Errorf("plain = %q, want %q", plain, "credits 5k left")
		}
	})
}
