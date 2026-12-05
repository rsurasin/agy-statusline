// Package main implements a custom statusline for the Antigravity CLI (agy).
//
// It reads a JSON payload from stdin (provided by agy's statusLine hook),
// and outputs two lines of ANSI-colored text:
//
//   - Line 1: Gemini 4 Argon | @code-reviewer | effort:high | plan | my-repo:main +12/-3
//   - Line 2: 149k/1m 14% | 5h ●○○○○ 10% (3h 29m) | 7d ●●○○○ 43% (2d 22h) | $0.42
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// ANSI 16-color codes. These follow whatever terminal palette is active
// (base16, catppuccin, nord, etc.) — no hardcoded RGB values needed.
const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	dim     = "\033[90m" // gray, not actual dim — plays well with terminal and tmux colors
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
)

// StatusInput is the JSON payload received from Antigravity CLI via stdin.
type StatusInput struct {
	CWD               string                 `json:"cwd"`
	SessionID         string                 `json:"session_id"`
	ConversationID    string                 `json:"conversation_id"`
	ConversationTitle string                 `json:"conversation_title"`
	TranscriptPath    string                 `json:"transcript_path"`
	Model             *Model                 `json:"model"`
	Agent             *Agent                 `json:"agent"`
	Workspace         Workspace              `json:"workspace"`
	Version           string                 `json:"version"`
	Context           *ContextWindow         `json:"context_window"`
	Exceeds200kTokens *bool                  `json:"exceeds_200k_tokens"`
	Product           string                 `json:"product"`
	Quota             map[string]QuotaBucket `json:"quota"`
	AgentState        string                 `json:"agent_state"`
	VCS               *VCS                   `json:"vcs"`
	CycleMode         string                 `json:"cycle_mode"`
	Sandbox           *Sandbox               `json:"sandbox"`
	Subagents         []Subagent             `json:"subagents"`
	ArtifactCount     int                    `json:"artifact_count"`
	PlanTier          string                 `json:"plan_tier"`
	Email             string                 `json:"email"`
	PendingInputCount int                    `json:"pending_input_count"`
	ToolConfirm       bool                   `json:"tool_confirmation_pending"`
	TaskCount         int                    `json:"task_count"`
	TerminalWidth     int                    `json:"terminal_width"`
	Vim               *Vim                   `json:"vim"`
	Cost              *Cost                  `json:"cost"`
}

// Model identifies the active model and its reasoning effort level.
type Model struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Effort      string `json:"effort"`
}

// Agent represents the active named agent (omitted for the default agent).
type Agent struct {
	Name string `json:"name"`
}

// Workspace holds the current and project directory paths.
type Workspace struct {
	CurrentDir string `json:"current_dir"`
	ProjectDir string `json:"project_dir"`
}

// CurrentUsage holds token counts for the most recent request turn.
type CurrentUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// ContextWindow holds context window size and utilization from Antigravity CLI.
type ContextWindow struct {
	TotalInputTokens    int           `json:"total_input_tokens"`
	TotalOutputTokens   int           `json:"total_output_tokens"`
	ContextWindowSize   int           `json:"context_window_size"`
	UsedPercentage      float64       `json:"used_percentage"`
	RemainingPercentage float64       `json:"remaining_percentage"`
	CurrentUsage        *CurrentUsage `json:"current_usage"`
}

// QuotaBucket represents a single quota pool reported by Antigravity CLI.
type QuotaBucket struct {
	RemainingFraction *float64 `json:"remaining_fraction"`
	RemainingAmount   *float64 `json:"remaining_amount"`
	ResetTime         string   `json:"reset_time"`
	ResetInSeconds    *int64   `json:"reset_in_seconds"`
	Disabled          bool     `json:"disabled"`
}

// VCS identifies the version control system in the current directory.
type VCS struct {
	Type string `json:"type"`
}

// Sandbox indicates whether the terminal sandbox is active.
type Sandbox struct {
	Enabled bool `json:"enabled"`
}

// Subagent represents a running or completed subagent.
type Subagent struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

// Vim holds the current Vim editor mode when enabled.
type Vim struct {
	Mode string `json:"mode"`
}

// Cost holds estimated session spend in US dollars.
type Cost struct {
	TotalUSD    float64 `json:"total_usd"`
	SubagentUSD float64 `json:"subagent_usd"`
	Estimated   bool    `json:"estimated"`
}

func main() {
	ensureCacheDir()

	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agy-statusline: stdin:", err)
		os.Exit(1)
	}

	var input StatusInput
	if err := json.Unmarshal(raw, &input); err != nil {
		fmt.Fprintln(os.Stderr, "agy-statusline: json:", err)
		os.Exit(1)
	}

	fmt.Print(render(&input))
}

// render produces the full ANSI-colored statusline output for input.
func render(in *StatusInput) string {
	line1 := buildLine1(in)
	line2 := buildLine2(in)

	if line2 == "" {
		return reset + line1 + reset
	}
	return reset + line1 + "\n" + reset + line2 + reset
}

// buildLine1 renders the top statusline:
// model | @agent | effort:<level> | <cycle_mode> | repo:branch +N/-N
func buildLine1(in *StatusInput) string {
	sep := dim + " | " + reset
	var s []string

	if in.Model != nil {
		name := in.Model.DisplayName
		if name == "" {
			name = in.Model.ID
		}
		if name != "" {
			s = append(s, bold+blue+name+reset)
		}
	}

	// Active named agent (omitted for the default agent).
	if in.Agent != nil && in.Agent.Name != "" {
		s = append(s, magenta+"@"+in.Agent.Name+reset)
	}

	if es := effortSegment(in.Model); es != "" {
		s = append(s, es)
	}

	if cm := cycleModeSegment(in.CycleMode); cm != "" {
		s = append(s, cm)
	}

	cwd := in.Workspace.CurrentDir
	if cwd == "" {
		cwd = in.CWD
	}
	if hasStarship() {
		if g := starshipSegment(cwd); g != "" {
			s = append(s, g)
		}
	} else {
		if g := gitSegment(cwd); g != "" {
			s = append(s, g)
		}
	}

	return strings.Join(s, sep)
}

// buildLine2 renders the bottom statusline:
// 149k/1m 14% | 5h ●○○○○ 10% (3h 29m) | 7d ●●○○○ 43% (2d 22h) | $0.42
func buildLine2(in *StatusInput) string {
	sep := dim + " | " + reset
	var s []string

	if in.Context != nil && in.Context.ContextWindowSize > 0 {
		s = append(s, contextSegment(in.Context))
	}

	s = append(s, quotaSegments(in.Quota)...)

	if cs := costSegment(in.Cost); cs != "" {
		s = append(s, cs)
	}

	return strings.Join(s, sep)
}
