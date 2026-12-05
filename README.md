# agy-statusline

A Go binary that renders a custom two-line ANSI statusline for the [Antigravity CLI](https://antigravity.google/docs/cli/statusline) (`agy`).

```
Gemini 4 Argon (Medium) | @code-reviewer | effort:medium | plan | my-repo:main +12/-3
149k/1m 14% | 5h ●○○○○ 10% (3h 29m) | 7d ●●○○○ 43% (2d 22h) | $0.42
```

## Features

- **Model & agent** — displays the active model name and named agent (e.g. `@code-reviewer`)
- **Effort level** — color-coded `effort:low` / `medium` / `high` / `max` from `model.effort`
- **Cycle mode** — displays active Shift+Tab mode (`plan`, `auto`, `accept-edits`) when not in default mode
- **Git & Starship** — native `repo:branch +added/-removed` with parallel staged/unstaged diff stats, or automatic Starship passthrough (`directory` + `git_branch` with 5s per-CWD caching) when `starship` is on `PATH`
- **Context window** — `149k/1m 14%` with color-coded utilization (green/yellow/red)
- **Quota buckets** — 5-circle utilization meters with countdown timers rendered directly from the Antigravity `quota` payload (ordered shortest window first, auto-disambiguated when multiple providers share a window)
- **Session cost** — `$0.42` (or `~$0.42` when estimated) when cost telemetry is reported
- **ANSI colors** — uses 16-color ANSI codes that follow your terminal's color scheme

## Prerequisites

- Go 1.25+ (or use the included Nix flake via `nix develop`)
- Antigravity CLI (`agy`) with `statusLine` support

## Build & Install

```sh
make install
```

This builds the binary and copies it to `~/.gemini/antigravity-cli/agy-statusline`.

## Configuration

Add the following to `~/.gemini/antigravity-cli/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "~/.gemini/antigravity-cli/agy-statusline"
  }
}
```

Or configure it interactively inside `agy`:

```text
/statusline ~/.gemini/antigravity-cli/agy-statusline
```

## How It Works

Antigravity CLI invokes the configured `statusLine` command with a JSON payload on `stdin` whenever agent state changes (including model, effort, workspace, context window, quota buckets, and session cost). The binary parses this payload, gathers git or Starship status for the working directory, and outputs two lines of ANSI-colored text to `stdout`.

Set `AGY_STATUSLINE_DEBUG=1` to emit diagnostic logs to `stderr`.

## Testing

```sh
make test
```

Runs Go unit tests with coverage and executes `test.sh`, which pipes mock Antigravity JSON payloads into the compiled binary across low/high utilization, multi-provider quotas, startup null states, and Starship passthrough scenarios.

## Acknowledgments

Ported from [claude-statusline](https://github.com/rsurasin/claude-statusline), originally inspired by [ClaudeCodeStatusLine](https://github.com/daniel3303/ClaudeCodeStatusLine) by [@daniel3303](https://github.com/daniel3303) and [cship](https://github.com/stephenleo/cship) by [@stephenleo](https://github.com/stephenleo).
