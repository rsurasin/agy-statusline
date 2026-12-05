#!/usr/bin/env bash
# test.sh — Pipe mock Antigravity CLI JSON payloads into the agy-statusline binary.
#
# NOTE on token display: The statusline derives the displayed token count from
# used_percentage × context_window_size, NOT from total_input_tokens +
# total_output_tokens. This keeps the displayed "Nk/Nk N%" self-consistent.
set -euo pipefail

BIN="./agy-statusline"

if [ ! -x "$BIN" ]; then
    echo "Binary not found. Run 'make build' first."
    exit 1
fi

divider() {
    printf '\n%s\n' "────────────────────────────────────────────────────────"
}

# assert_contains OUTPUT EXPECTED_SUBSTRING TEST_NAME
assert_contains() {
    local output="$1" expected="$2" label="$3"
    local plain
    plain=$(echo "$output" | sed 's/\x1b\[[0-9;]*m//g')
    if [[ "$plain" != *"$expected"* ]]; then
        echo "FAIL: $label"
        echo "  Expected to contain: $expected"
        echo "  Got: $plain"
        FAILURES=$((FAILURES + 1))
    fi
}

FAILURES=0

# ---------------------------------------------------------------------------
# Test 1: Full Antigravity payload (1 MiB context, 5h + 7d quota, plan mode, cost)
# ---------------------------------------------------------------------------
divider
echo "Test 1: Full Antigravity payload"
echo "Expected L1: Gemini 4 Argon (Medium) | @code-reviewer | effort:medium | plan | repo:branch"
echo "Expected L2: 149k/1m 14% | 5h ●○○○○ 10% (3h 29m) | 7d ●●○○○ 43% (2d 22h) | \$0.42"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "id": "Gemini 4 Argon (Medium)", "display_name": "Gemini 4 Argon (Medium)", "effort": "medium" },
  "agent": { "name": "code-reviewer" },
  "cycle_mode": "plan",
  "workspace": { "current_dir": "'"$(pwd)"'" },
  "context_window": {
    "total_input_tokens": 88244,
    "total_output_tokens": 61074,
    "context_window_size": 1048576,
    "used_percentage": 14.24
  },
  "quota": {
    "gemini-5h": { "remaining_fraction": 0.90, "reset_in_seconds": 12540 },
    "gemini-weekly": { "remaining_fraction": 0.57, "reset_in_seconds": 252000 }
  },
  "cost": { "total_usd": 0.4213, "estimated": false }
}
' | $BIN)
echo "$OUTPUT"
assert_contains "$OUTPUT" "Gemini 4 Argon (Medium)" "Test 1: model name"
assert_contains "$OUTPUT" "@code-reviewer" "Test 1: agent"
assert_contains "$OUTPUT" "effort:medium" "Test 1: effort"
assert_contains "$OUTPUT" "plan" "Test 1: cycle mode"
assert_contains "$OUTPUT" "149k/1m" "Test 1: context tokens"
assert_contains "$OUTPUT" "14%" "Test 1: context percentage"
assert_contains "$OUTPUT" "5h ●○○○○ 10% (3h 29m)" "Test 1: 5h bucket"
assert_contains "$OUTPUT" "7d ●●○○○ 43% (2d 22h)" "Test 1: 7d bucket"
assert_contains "$OUTPUT" '$0.42' "Test 1: cost"
echo ""

# ---------------------------------------------------------------------------
# Test 2: Minimal payload — no agent, no effort, no cycle mode, single weekly quota
# ---------------------------------------------------------------------------
divider
echo "Test 2: Minimal payload"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "display_name": "Gemini 4 Flash" },
  "workspace": { "current_dir": "'"$(pwd)"'" },
  "context_window": {
    "context_window_size": 1048576,
    "used_percentage": 2.3
  },
  "quota": {
    "gemini-weekly": { "remaining_fraction": 0.9378, "reset_in_seconds": 560580 }
  }
}
' | $BIN)
echo "$OUTPUT"
assert_contains "$OUTPUT" "Gemini 4 Flash" "Test 2: model name"
assert_contains "$OUTPUT" "24k/1m" "Test 2: context tokens"
assert_contains "$OUTPUT" "2%" "Test 2: context percentage"
assert_contains "$OUTPUT" "7d ○○○○○ 6% (6d 11h)" "Test 2: weekly bucket"
echo ""

# ---------------------------------------------------------------------------
# Test 3: High utilization + max effort + auto mode + estimated cost
# ---------------------------------------------------------------------------
divider
echo "Test 3: High utilization — context 85% (red), 5h 85% (red), 7d 72% (yellow), effort:max"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "display_name": "Gemini 4 Neon", "effort": "max" },
  "cycle_mode": "auto",
  "workspace": { "current_dir": "'"$(pwd)"'" },
  "context_window": {
    "context_window_size": 200000,
    "used_percentage": 85.0
  },
  "quota": {
    "gemini-5h": { "remaining_fraction": 0.15, "reset_in_seconds": 3600 },
    "gemini-weekly": { "remaining_fraction": 0.28, "reset_in_seconds": 172800 }
  },
  "cost": { "total_usd": 3.75, "estimated": true }
}
' | $BIN)
echo "$OUTPUT"
assert_contains "$OUTPUT" "Gemini 4 Neon" "Test 3: model name"
assert_contains "$OUTPUT" "effort:max" "Test 3: effort"
assert_contains "$OUTPUT" "auto" "Test 3: cycle mode"
assert_contains "$OUTPUT" "170k/200k 85%" "Test 3: context"
assert_contains "$OUTPUT" "5h ●●●●○ 85% (1h 0m)" "Test 3: 5h bucket"
assert_contains "$OUTPUT" "7d ●●●●○ 72% (2d 0h)" "Test 3: 7d bucket"
assert_contains "$OUTPUT" '~$3.75' "Test 3: estimated cost"
echo ""

# ---------------------------------------------------------------------------
# Test 4: Exhausted quotas (0.0 remaining = 100% used) in non-git directory
# ---------------------------------------------------------------------------
divider
echo "Test 4: Maxed out quotas in non-git directory (/tmp)"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "display_name": "Gemini 4 Pro", "effort": "high" },
  "workspace": { "current_dir": "/tmp" },
  "context_window": {
    "context_window_size": 200000,
    "used_percentage": 62.0
  },
  "quota": {
    "gemini-5h": { "remaining_fraction": 0.0, "reset_in_seconds": 0 },
    "gemini-weekly": { "remaining_fraction": 0.0, "reset_in_seconds": 86400 }
  }
}
' | $BIN)
echo "$OUTPUT"
assert_contains "$OUTPUT" "Gemini 4 Pro" "Test 4: model name"
assert_contains "$OUTPUT" "effort:high" "Test 4: effort"
assert_contains "$OUTPUT" "124k/200k 62%" "Test 4: context"
assert_contains "$OUTPUT" "5h ●●●●● 100% (now)" "Test 4: 5h maxed out"
assert_contains "$OUTPUT" "7d ●●●●● 100% (1d 0h)" "Test 4: 7d maxed out"
echo ""

# ---------------------------------------------------------------------------
# Test 5: Multi-provider quota disambiguation + disabled bucket skipped
# ---------------------------------------------------------------------------
divider
echo "Test 5: Multi-provider quota disambiguation"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "display_name": "Claude Opus 4.6", "effort": "low" },
  "workspace": { "current_dir": "/tmp" },
  "context_window": {
    "context_window_size": 200000,
    "used_percentage": 30.0
  },
  "quota": {
    "gemini-weekly": { "remaining_fraction": 0.80, "reset_in_seconds": 259200 },
    "claude-weekly": { "remaining_fraction": 0.40, "reset_in_seconds": 172800 },
    "disabled-pool": { "remaining_fraction": 0.10, "disabled": true }
  }
}
' | $BIN)
echo "$OUTPUT"
assert_contains "$OUTPUT" "effort:low" "Test 5: effort"
assert_contains "$OUTPUT" "claude:7d ●●●○○ 60% (2d 0h)" "Test 5: claude weekly"
assert_contains "$OUTPUT" "gemini:7d ●○○○○ 20% (3d 0h)" "Test 5: gemini weekly"
PLAIN=$(echo "$OUTPUT" | sed 's/\x1b\[[0-9;]*m//g')
if [[ "$PLAIN" == *"disabled-pool"* ]]; then
    echo "FAIL: Test 5: disabled quota bucket should not appear"
    FAILURES=$((FAILURES + 1))
fi
echo ""

# ---------------------------------------------------------------------------
# Test 6: Startup payload with null model and 0 context window
# ---------------------------------------------------------------------------
divider
echo "Test 6: Startup payload (null model, empty context)"
echo ""
OUTPUT=$(echo '
{
  "product": "antigravity",
  "cwd": "/tmp",
  "model": null,
  "context_window": {
    "context_window_size": 0,
    "used_percentage": 0,
    "current_usage": null
  },
  "exceeds_200k_tokens": null
}
' | $BIN)
echo "$OUTPUT"
echo ""

# ---------------------------------------------------------------------------
# Test 7: Starship passthrough (gated — only runs if starship is installed)
# ---------------------------------------------------------------------------
if command -v starship &>/dev/null; then
    divider
    echo "Test 7: Starship passthrough — git segment uses Starship formatting"
    echo ""
    OUTPUT=$(echo '
{
  "product": "antigravity",
  "model": { "display_name": "Gemini 4 Argon (Medium)", "effort": "medium" },
  "workspace": { "current_dir": "'"$(pwd)"'" },
  "context_window": {
    "context_window_size": 1048576,
    "used_percentage": 42.5
  }
}
' | $BIN)
    echo "$OUTPUT"
    PLAIN=$(echo "$OUTPUT" | sed 's/\x1b\[[0-9;]*m//g')
    LINE1=$(echo "$PLAIN" | head -1)
    REPO_NAME=$(basename "$(git rev-parse --show-toplevel 2>/dev/null)")
    if [[ "$LINE1" == *"${REPO_NAME}:"* ]]; then
        echo "FAIL: Test 7: native repo:branch format found — Starship should replace it"
        FAILURES=$((FAILURES + 1))
    fi
    echo ""
fi

divider
if [ "$FAILURES" -gt 0 ]; then
    echo "FAILED: $FAILURES assertion(s) failed"
    exit 1
fi
echo "All tests complete."
