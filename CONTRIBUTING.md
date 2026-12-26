# Contributing to AlafGadget

Thank you for contributing to **AlafGadget**! This guide covers local setup, coding standards, testing requirements, and how to add a new inspection check.

## Core Design Principles

1. **100% Local & Offline:** Never introduce network calls, telemetry, or external API lookups.
2. **Consistent & Reproducible Output:** Identical input must always produce identical findings in the same order.
3. **Read-Only Execution:** Checks must never modify, create, or delete files in the target project.
4. **No Inline Ignore Comments:** AlafGadget intentionally avoids inline suppression comments.
5. **Secret Redaction by Design:** Always pass sensitive evidence through `internal/checks/redact.go` helpers before returning findings.
6. **Minimal Dependencies:** Prefer the Go standard library (`stdlib`). New third-party dependencies require strong justification.

## Local Development Setup

Requires **Go 1.23+**.

```bash
git clone https://github.com/mtntasci/AlafGadget.git
cd AlafGadget

# Format, vet, and test
gofmt -l .
go vet ./...
go test -race ./...

# Build and run self-scan (dogfooding)
go build -o alafgadget ./cmd/alafgadget
./alafgadget scan . --exclude testdata
```

*(Note: On Windows without CGO/GCC, run `go test ./...`; `-race` runs automatically on Linux in GitHub Actions CI.)*

## Adding a New Check Module

Every inspection module implements `checks.Check` from `internal/checks/check.go`:

```go
type Check interface {
	ID() string
	Name() string
	Run(ctx context.Context, proj model.Project) Result
}
```

### Step-by-Step Guide

1. **Create a new package** under `internal/checks/<name>/` (e.g. `internal/checks/headers/headers.go`).
2. **Follow the Check contract:**
   - Skip binary files (`if f.IsBinary { continue }`) for text-based inspections.
   - Stream large files line by line via `scanner.StreamLines(f.AbsPath, ...)` instead of loading unbounded files into memory.
   - Record non-fatal read/parse errors as `model.ScanError{CheckID: ..., File: f.RelPath, Phase: "check", Message: err.Error()}`.
   - Return results via `checks.NewResult(checkID, findings, errs)` so `PASS`, `FAIL`, and `UNKNOWN` statuses are computed consistently.
   - Mask any sensitive values in `Finding.Evidence` using `checks.RedactSecret`, `checks.RedactConnectionString`, or `checks.RedactLineValue`.
3. **Register the check** in `defaultRegistry()` inside `internal/app/app.go`.
4. **Write TDD fixtures and unit tests:**
   - Place isolated fixtures under `testdata/<name>/`.
   - Cover **Positive** (vulnerable), **Negative** (safe), **Edge Case**, **Redaction** (no raw secret in evidence), **Consistent Ordering**, and **Error Handling** (`UNKNOWN` on broken/unreadable files).
   - Avoid committing raw provider token literals that trigger secret scanners; construct synthetic token strings dynamically in Go tests.
5. **Update documentation:** Add the new rule IDs (`AG-<CAT>-NNN`), severities, and descriptions to `README.md`.

## Known Scope & Limitations (v0.1.0)

- **Static & Local Only:** AlafGadget does not execute code, query remote CVE databases, or perform inter-procedural taint tracking across files.
- **SQL Injection:** Go files use AST inspection (`go/parser` + `go/ast`); JS/TS, Python, PHP, and Ruby use line-based regex heuristics.
- **File Permissions:** POSIX permission bit checks (`AG-PRM-001`..`004`) run on Linux and macOS and are safely skipped on Windows.

## Pre-PR Verification Checklist

- [ ] `gofmt -l .` produces no output
- [ ] `go vet ./...` exits `0`
- [ ] `go test ./...` (and `go test -race ./...` on Unix) passes
- [ ] `./alafgadget scan . --exclude testdata --format json` exits `0`
- [ ] Standard English code comments and clear English commit messages
