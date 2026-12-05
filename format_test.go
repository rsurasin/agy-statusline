package main

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// stripANSI removes ANSI escape sequences from a string.
func stripANSI(s string) string {
	return regexp.MustCompile(`\033\[[0-9;]*m`).ReplaceAllString(s, "")
}

func TestHumanTokens(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1k"},
		{1024, "1k"},
		{1500, "1.5k"},
		{3200, "3.2k"},
		{10000, "10k"},
		{42500, "42k"},
		{43000, "43k"},
		{200000, "200k"},
		{523000, "523k"},
		{1000000, "1m"},
		{1048576, "1m"},
		{1500000, "1.5m"},
		{2000000, "2m"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := humanTokens(tt.input)
			if got != tt.want {
				t.Errorf("humanTokens(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestEffortSegment(t *testing.T) {
	tests := []struct {
		name      string
		model     *Model
		wantPlain string
		wantColor string
	}{
		{"nil model", nil, "", ""},
		{"empty effort", &Model{DisplayName: "Gemini 4"}, "", ""},
		{"low", &Model{Effort: "low"}, "effort:low", green},
		{"medium", &Model{Effort: "medium"}, "effort:medium", cyan},
		{"high", &Model{Effort: "high"}, "effort:high", yellow},
		{"max", &Model{Effort: "max"}, "effort:max", red},
		{"case normalized", &Model{Effort: "HIGH"}, "effort:high", yellow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effortSegment(tt.model)
			plain := stripANSI(got)
			if plain != tt.wantPlain {
				t.Errorf("effortSegment() plain = %q, want %q", plain, tt.wantPlain)
			}
			if tt.wantColor != "" && !strings.Contains(got, tt.wantColor) {
				t.Errorf("effortSegment() missing expected color %q", tt.wantColor)
			}
		})
	}
}

func TestCycleModeSegment(t *testing.T) {
	tests := []struct {
		mode      string
		wantPlain string
		wantColor string
	}{
		{"", "", ""},
		{"plan", "plan", yellow},
		{"auto", "auto", green},
		{"accept-edits", "accept-edits", cyan},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			got := cycleModeSegment(tt.mode)
			plain := stripANSI(got)
			if plain != tt.wantPlain {
				t.Errorf("cycleModeSegment(%q) plain = %q, want %q", tt.mode, plain, tt.wantPlain)
			}
			if tt.wantColor != "" && !strings.Contains(got, tt.wantColor) {
				t.Errorf("cycleModeSegment(%q) missing expected color %q", tt.mode, tt.wantColor)
			}
		})
	}
}

func TestContextSegment(t *testing.T) {
	tests := []struct {
		name      string
		ctx       ContextWindow
		wantRatio string
		wantPct   string
		wantColor string
	}{
		{
			name:      "14% on 1MiB window green",
			ctx:       ContextWindow{ContextWindowSize: 1048576, UsedPercentage: 14.24},
			wantRatio: "149k/1m",
			wantPct:   "14%",
			wantColor: green,
		},
		{
			name:      "55% yellow",
			ctx:       ContextWindow{ContextWindowSize: 200000, UsedPercentage: 55},
			wantRatio: "110k/200k",
			wantPct:   "55%",
			wantColor: yellow,
		},
		{
			name:      "0.75% rounds to 1%",
			ctx:       ContextWindow{ContextWindowSize: 200000, UsedPercentage: 0.75},
			wantRatio: "1.5k/200k",
			wantPct:   "1%",
			wantColor: green,
		},
		{
			name:      "85% red",
			ctx:       ContextWindow{ContextWindowSize: 200000, UsedPercentage: 85},
			wantRatio: "170k/200k",
			wantPct:   "85%",
			wantColor: red,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contextSegment(&tt.ctx)
			plain := stripANSI(got)

			if !strings.Contains(plain, tt.wantRatio) {
				t.Errorf("contextSegment() plain = %q, want to contain %q", plain, tt.wantRatio)
			}
			if !strings.Contains(plain, tt.wantPct) {
				t.Errorf("contextSegment() plain = %q, want to contain %q", plain, tt.wantPct)
			}
			if !strings.Contains(got, tt.wantColor) {
				t.Errorf("contextSegment() missing expected color code %q", tt.wantColor)
			}
		})
	}
}

func TestCostSegment(t *testing.T) {
	tests := []struct {
		name string
		cost *Cost
		want string
	}{
		{"nil", nil, ""},
		{"zero", &Cost{TotalUSD: 0}, ""},
		{"exact", &Cost{TotalUSD: 0.4213, Estimated: false}, "$0.42"},
		{"estimated", &Cost{TotalUSD: 1.5, Estimated: true}, "~$1.50"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripANSI(costSegment(tt.cost))
			if got != tt.want {
				t.Errorf("costSegment() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTimeUntilReset(t *testing.T) {
	t.Run("hourly format", func(t *testing.T) {
		future := time.Now().Add(3*time.Hour + 29*time.Minute + 30*time.Second).Format(time.RFC3339)
		got := timeUntilReset(future, false)
		if got != "3h 29m" {
			t.Errorf("timeUntilReset() = %q, want %q", got, "3h 29m")
		}
	})

	t.Run("weekly format", func(t *testing.T) {
		future := time.Now().Add(2*24*time.Hour + 22*time.Hour + 30*time.Minute).Format(time.RFC3339)
		got := timeUntilReset(future, true)
		if got != "2d 22h" {
			t.Errorf("timeUntilReset() = %q, want %q", got, "2d 22h")
		}
	})

	t.Run("past timestamp", func(t *testing.T) {
		past := time.Now().Add(-1 * time.Hour).Format(time.RFC3339)
		got := timeUntilReset(past, false)
		if got != "now" {
			t.Errorf("timeUntilReset() = %q, want %q", got, "now")
		}
	})

	t.Run("invalid string", func(t *testing.T) {
		got := timeUntilReset("not-a-date", false)
		if got != "" {
			t.Errorf("timeUntilReset() = %q, want %q", got, "")
		}
	})

	t.Run("empty string", func(t *testing.T) {
		got := timeUntilReset("", false)
		if got != "" {
			t.Errorf("timeUntilReset() = %q, want %q", got, "")
		}
	})
}
