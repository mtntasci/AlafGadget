# AGENTS.md — AI Coding Agent Integration Guide for AlafGadget

This document defines mandatory pre-commit and pre-push verification rules for AI coding agents (Antigravity, Claude Code, Cursor, Windsurf, Copilot, etc.) working in repositories protected by **AlafGadget** (`alafgadget`).

## Mandatory Pre-Commit / Pre-Push Check

Before creating a commit, opening a pull request, or pushing changes to a remote repository, the agent MUST run:

```bash
alafgadget scan . --format json
```

For human-readable terminal inspection during interactive sessions:

```bash
alafgadget scan .
```

When running against AlafGadget's own repository (which contains intentionally vulnerable fixtures under `testdata/`):

```bash
alafgadget scan . --exclude testdata --format json
```

## Interpreting Exit Codes

| Exit Code | Meaning | Required Agent Action |
| :--- | :--- | :--- |
| `0` | Scan completed with **0 CRITICAL** and **0 HIGH** findings | Safe to proceed (still report any `MEDIUM`/`LOW` findings or `errors` to the user) |
| `1` | One or more **CRITICAL** or **HIGH** findings detected | **STOP.** Do not commit or push. Present the findings and fix them (or get explicit user approval before proceeding) |
| `2` | Invalid CLI usage or target directory could not be scanned | **STOP.** Fix the command or path error and re-run |

## Interpreting the JSON Schema

When invoked with `--format json`, AlafGadget outputs pure JSON (no banners, spinners, or ANSI sequences) to `stdout`:

- `status`: `"PASS"`, `"FAIL"`, or `"UNKNOWN"`
- `min_severity`: Active minimum severity filter (`"critical"`, `"high"`, `"medium"`, `"low"`, `"info"`)
- `summary`:
  - `files_scanned`, `checks_executed`, `checks_passed`, `checks_failed`, `checks_unknown`
  - `critical`, `high`, `medium`, `low`, `info`
  - `total_findings`, `filtered_out`, `error_count`
- `checks`: Per-check status array (`id`, `status`)
- `findings`: Deterministically sorted array (`check_id`, `rule_id`, `severity`, `file`, `line`, `column`, `title`, `description`, `evidence`)
- `errors`: Non-fatal file/parse errors (`check_id`, `file`, `phase`, `message`)

## Non-Negotiable Agent Rules

1. **Never ignore `CRITICAL` or `HIGH` findings:** If exit code is `1`, halt commit/push and resolve the underlying issue or ask the user for explicit approval.
2. **Never hide `UNKNOWN` checks or `errors`:** If `summary.checks_unknown > 0` or `summary.error_count > 0`, explicitly inform the user which files or checks could not be inspected.
3. **Never disable or bypass checks:** AlafGadget does not support inline ignore comments by design. Do not use `--exclude` to hide newly introduced production files.
4. **Never leak raw secrets:** AlafGadget automatically redacts sensitive values (`[REDACTED]`) in `evidence`. Do not print unredacted secret values from files into chat or logs.
5. **Respect read-only behavior:** AlafGadget only inspects files; the agent is responsible for applying clean, minimal fixes and re-running `alafgadget scan . --format json` to confirm exit code `0`.
