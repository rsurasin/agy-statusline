package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderFullAntigravityPayload(t *testing.T) {
	// Representative payload based on Antigravity CLI statusLine docs.
	raw := `{
		"cwd": "/tmp",
		"session_id": "12345678-abcd-ef01-2345-6789abcdef01",
		"conversation_id": "12345678-abcd-ef01-2345-6789abcdef01",
		"transcript_path": "/tmp/transcript.jsonl",
		"conversation_title": "Explain the factorial function",
		"model": {
			"id": "Gemini 4 Argon (Medium)",
			"display_name": "Gemini 4 Argon (Medium)",
			"effort": "medium"
		},
		"agent": {
			"name": "code-reviewer"
		},
		"workspace": {
			"current_dir": "/tmp",
			"project_dir": "/tmp"
		},
		"version": "1.4.5",
		"context_window": {
			"total_input_tokens": 88244,
			"total_output_tokens": 61074,
			"context_window_size": 1048576,
			"used_percentage": 14.24,
			"remaining_percentage": 85.76,
			"current_usage": {
				"input_tokens": 63382,
				"output_tokens": 346,
				"cache_creation_input_tokens": 0,
				"cache_read_input_tokens": 20857
			}
		},
		"exceeds_200k_tokens": false,
		"product": "antigravity",
		"quota": {
			"gemini-weekly": {
				"remaining_fraction": 0.9378,
				"reset_time": "2026-07-06T07:50:32Z",
				"reset_in_seconds": 560580
			}
		},
		"agent_state": "idle",
		"vcs": { "type": "git" },
		"cycle_mode": "plan",
		"sandbox": { "enabled": false },
		"artifact_count": 2,
		"plan_tier": "Pro",
		"email": "developer@example.com",
		"task_count": 1,
		"terminal_width": 111,
		"cost": {
			"total_usd": 0.4213,
			"subagent_usd": 0,
			"estimated": false
		}
	}`

	var input StatusInput
	if err := json.Unmarshal([]byte(raw), &input); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	out := stripANSI(render(&input))
	lines := strings.Split(out, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out)
	}

	line1, line2 := lines[0], lines[1]

	for _, want := range []string{"Gemini 4 Argon (Medium)", "@code-reviewer", "effort:medium", "plan"} {
		if !strings.Contains(line1, want) {
			t.Errorf("line1 = %q, want to contain %q", line1, want)
		}
	}

	for _, want := range []string{"149k/1m 14%", "7d ○○○○○ 6% (6d 11h)", "$0.42"} {
		if !strings.Contains(line2, want) {
			t.Errorf("line2 = %q, want to contain %q", line2, want)
		}
	}
}

func TestRenderStartupNullFields(t *testing.T) {
	// Before model selection and first response, model, context current_usage,
	// and exceeds_200k_tokens may be null, and context_window_size may be 0.
	raw := `{
		"cwd": "",
		"model": null,
		"context_window": {
			"context_window_size": 0,
			"used_percentage": 0,
			"current_usage": null
		},
		"exceeds_200k_tokens": null,
		"product": "antigravity"
	}`

	var input StatusInput
	if err := json.Unmarshal([]byte(raw), &input); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	out := stripANSI(render(&input))
	if strings.Contains(out, "\n") {
		t.Errorf("expected single line when line2 is empty, got %q", out)
	}
}

func TestRenderModelIDFallback(t *testing.T) {
	in := &StatusInput{
		Model: &Model{ID: "gemini-4-pro"},
	}
	line1 := stripANSI(buildLine1(in))
	if line1 != "gemini-4-pro" {
		t.Errorf("buildLine1() = %q, want %q", line1, "gemini-4-pro")
	}
}
