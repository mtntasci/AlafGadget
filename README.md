# 🕵️‍♂️ AlafGadget

[🇹🇷 Türkçe dokümantasyon için tıklayın (ReadmeTr.md)](ReadmeTr.md)

> 🤖 **This project was proudly and honorably developed using Artificial Intelligence.** *(Yes, this document too!)*
>
> 🎵 *While reviewing this project, let's remember the immortal lyrics of the legendary Turkish singer Orhan Gencebay: **"Hatasız kul olmaz, hatamla sev beni"** ("No human is without flaws; love me with my mistakes").* *(And of course, no code is without flaws either—which is exactly why AlafGadget exists!)*

**Local, deterministic security and configuration inspector for modern codebases and AI coding agents.**

AI-assisted software engineering makes shipping working code faster than ever. **However, code that compiles and runs is not automatically secure, properly configured, or ready for production.**

**AlafGadget** (`alafgadget`) closes that gap. It runs locally inside your project directory, performs deterministic static security and configuration inspections without uploading a single byte of source code, and delivers actionable reports for both human developers and AI coding agents.

## ✨ Key Principles

* **100% Local & Offline:** Your source code never leaves your machine. No cloud uploads, no accounts, no telemetry, and no external API calls.
* **Deterministic Analysis:** Powered by strict rules, AST parsing, and structural config inspection—not probabilistic LLM guesses. Same input always yields the exact same output.
* **Read-Only Safety:** AlafGadget never modifies, deletes, or auto-rewrites your files. You remain in full control.
* **Built for Humans & AI Agents:** Features a modern TrueColor terminal UI for developers and a clean, schema-consistent `--format json` output with standardized exit codes for AI coding agents (Antigravity, Claude Code, Cursor, Windsurf) and CI pipelines.
* **Secret Redaction by Design:** Detected tokens, passwords, and keys are automatically masked (`[REDACTED]`) in both terminal and JSON outputs to prevent secondary leaks.

## 🖥️ Terminal Preview

```text
   ▄▀█ █░░ ▄▀█ █▀▀ █▀▀ ▄▀█ █▀▄ █▀▀ █▀▀ ▀█▀
   █▀█ █▄▄ █▀█ █▀░ █▄█ █▀█ █▄▀ █▄█ ██▄ ░█░   v0.1.0 · local deterministic code inspector

╭─ Scan Context ───────────────────────────────────────────────────────────╮
│  Target     ./payment-service                                            │
│  Stacks     Go · Docker · Docker Compose                                 │
│  Scanned    142 files  ·  6 checks executed  ·  38ms                     │
╰──────────────────────────────────────────────────────────────────────────╯

  CRITICAL  0    │  HIGH  2    │  MEDIUM  1    │  LOW  0    │  UNKNOWN  0

  FAIL  HIGH  AG-SEC-002 · Potential exposed API key
  ├─ File      internal/config/settings.go:24:12
  ├─ Evidence  apiKey := "sk_live_[REDACTED]"
  ╰─ Detail    A known provider secret token pattern was detected in source code.

  FAIL  HIGH  AG-SQL-001 · Dynamic SQL query concatenation
  ├─ File      internal/user/repository.go:48:18
  ├─ Evidence  db.Query("SELECT * FROM users WHERE id = " + userID)
  ╰─ Detail    Unsanitized dynamic string construction in database/sql call.

╭─ Verdict: BLOCKED (Exit 1) ──────────────────────────────────────────────╮
│  2 high-severity findings require attention before commit or deploy.     │
╰──────────────────────────────────────────────────────────────────────────╯
```

## 🚀 Installation

### Build from Source (Go 1.23+)

```bash
git clone https://github.com/mtntasci/AlafGadget.git
cd AlafGadget
go build -o alafgadget ./cmd/alafgadget
```

Or install directly via `go install`:

```bash
go install github.com/mtntasci/AlafGadget/cmd/alafgadget@latest
```

### Cross-Platform Support

AlafGadget compiles to a single standalone binary across major platforms:

* **Linux:** `amd64`, `arm64`
* **macOS:** `amd64`, `arm64` (Apple Silicon)
* **Windows:** `amd64`

## 🛠️ Usage

AlafGadget supports **two execution modes**:

1. **Standalone Interactive Terminal App (`alafgadget`):** Run without arguments in an interactive terminal to launch the full-screen Bubble Tea TUI app with live `SYSTEM` & `PROJECT` cards, `gadget >` command prompt (history + `Tab` autocomplete), scrollable viewport, and interactive commands.
2. **Headless CLI / AI Agent Mode (`alafgadget scan ...`):** Pass arguments for direct non-interactive execution with strict `0 / 1 / 2` exit codes and pure `--format json` output.

### Interactive App Commands (`alafgadget`)

| Command | Description |
| :--- | :--- |
| `scan [path]` | Run all 6 security checks + optional 10-day advisories + system snapshot + scan performance |
| `info` | Display live cross-platform host telemetry (OS, CPU, RAM, Disk, Temp) |
| `advisories` | Show recent critical/high public advisories (last 10 days, silent offline fallback) |
| `help` | Show command reference and keyboard shortcuts (`↑/↓`, `Tab`, `PgUp/PgDn`, `Ctrl+L`, `Ctrl+C`) |
| `clear` | Clear output history and restore the welcome dashboard |
| `exit` | Cleanly exit the terminal application |

### Direct CLI Commands

```bash
# Launch standalone interactive terminal app
alafgadget

# Scan the current project directory
alafgadget scan .

# Scan a specific target path
alafgadget scan ./my-project

# Output pure JSON (ideal for AI agents and CI/CD)
alafgadget scan . --format json

# Filter output by minimum severity (critical, high, medium, low, info)
alafgadget scan . --severity high

# Exclude additional directories or file patterns
alafgadget scan . --exclude testdata --exclude "*.gen.go"

# Disable ANSI colors
alafgadget scan . --no-color

# Show version or help
alafgadget version
alafgadget help
```

> **Note:** Positional arguments and flags are order-independent. Both `alafgadget scan . --format json` and `alafgadget scan --format json .` work identically.

### CLI Flags

| Flag | Values / Default | Description |
| :--- | :--- | :--- |
| `--format` | `text` (default), `json` | Output format. `json` disables banners, spinners, and ANSI codes. |
| `--severity` | `critical`, `high`, `medium`, `low`, `info` (default) | Filters displayed findings in both terminal and JSON outputs. |
| `--exclude` | Repeatable string / glob | Appends paths or patterns to the default exclusion list. |
| `--no-color` | Boolean (`false`) | Disables colored terminal output (also respects `NO_COLOR=1`). |

Default excluded directories: `.git/`, `node_modules/`, `vendor/`, `dist/`, `build/`, `coverage/`, `.next/`, `.cache/`, `tmp/`.

### Exit Codes

| Exit Code | Meaning |
| :--- | :--- |
| **`0`** | **Passed:** Scan completed with zero `CRITICAL` or `HIGH` findings. |
| **`1`** | **Blocked:** At least one `CRITICAL` or `HIGH` severity finding was detected. |
| **`2`** | **Error:** Invalid CLI arguments or target root directory could not be accessed. |

*(Partial file read or syntax parse errors do not crash the scan with exit code `2`; instead, the affected check is marked as `UNKNOWN` and reported under the `errors` array so failures are never silently treated as `PASS`.)*

## 🔍 Core Inspection Modules (MVP)

AlafGadget runs **6 independent, panic-isolated checks**:

### 1. Secrets Detection (`secrets`)

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-SEC-001` | `CRITICAL` | Exposed private key blocks (`RSA`, `EC`, `OPENSSH`, `DSA`, `PGP`). |
| `AG-SEC-002` | `HIGH` | Known provider API keys & tokens (AWS, GitHub, Stripe, Slack, OpenAI, Anthropic, etc.). |
| `AG-SEC-003` | `HIGH` | Embedded credentials inside connection strings (`postgres://`, `mysql://`, `mongodb+srv://`, `smtp://`). |
| `AG-SEC-004` | `MEDIUM` | Hardcoded password/secret variable assignments (filters out `os.Getenv`, `${VAR}`, and placeholders). |
| `AG-SEC-005` | `MEDIUM` | Populated `.env` / `.env.production` files tracked or left unignored by `.gitignore`. |

### 2. SQL Injection Detection (`sql`)

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-SQL-001` | `HIGH` | **Go AST:** Dynamic string concatenation (`+`) or `fmt.Sprintf` directly inside `database/sql` query/exec methods. |
| `AG-SQL-002` | `MEDIUM` | **Go AST:** Dynamic runtime variable concatenation into SQL statement variables. |
| `AG-SQL-003` | `HIGH` | **Polyglot Regex:** Direct variable interpolation/concatenation in SQL queries across `.js`, `.ts`, `.py`, `.php`, and `.rb`. |

### 3. Docker & Compose Security (`docker`)

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-DOC-001` | `MEDIUM` | Unpinned base image or `:latest` tag in `FROM` (`scratch` exempted). |
| `AG-DOC-002` | `MEDIUM` | Missing `USER` directive or running as `root` / `0` in the final build stage. |
| `AG-DOC-003` | `HIGH` | Hardcoded secrets defined inside Dockerfile `ENV` or `ARG` instructions. |
| `AG-DOC-004` | `LOW` | Exposing sensitive administrative ports (e.g., `22`, `2375`). |
| `AG-DOC-005` | `CRITICAL` | `privileged: true` enabled in `docker-compose` services. |
| `AG-DOC-006` | `HIGH` | Host network mode, mounted `/var/run/docker.sock`, or dangerous `cap_add` (`SYS_ADMIN`, `ALL`). |

### 4. File Permissions (`permissions`)

*(Evaluated on Unix/Linux/macOS; safely skipped on Windows where POSIX permission bits do not apply.)*

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-PRM-001` | `CRITICAL` | Private key files (`*.pem`, `*.key`, `id_rsa`, `id_ed25519`) accessible to group or others. |
| `AG-PRM-002` | `HIGH` | Sensitive config files (`.env*`, `*secret*`, `*credentials*`) readable or writable by world. |
| `AG-PRM-003` | `HIGH` | World-writable files (`0002`) inside the project tree. |
| `AG-PRM-004` | `LOW` | Unnecessary executable bits set on source or data files (`.go`, `.json`, `.yaml`, `.md`, `.sql`, `.env`). |

### 5. Configuration Security (`configuration`)

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-CFG-001` | `HIGH` | Disabled TLS verification (`InsecureSkipVerify: true`, `NODE_TLS_REJECT_UNAUTHORIZED=0`, `verify=False`, `sslmode=disable`). |
| `AG-CFG-002` | `MEDIUM` | Debug mode or verbose stack trace exposure enabled (`DEBUG=true`, `APP_DEBUG=true`). |
| `AG-CFG-003` | `MEDIUM` | Permissive wildcard CORS (`*`) combined with credentials or unrestricted origin policies. |
| `AG-CFG-004` | `HIGH` | Default credentials left in configuration files (`admin:admin`, `root:root`, `postgres:postgres`). |

### 6. Dependency Configuration (`dependencies`)

*(Offline manifest configuration inspection—no external CVE network lookups in MVP.)*

| Rule ID | Severity | Description |
| :--- | :--- | :--- |
| `AG-DEP-001` | `MEDIUM` | Local filesystem `replace` directives (`../`, `./`) leaked in `go.mod`. |
| `AG-DEP-002` | `HIGH` | Wildcard (`*`, `latest`) or insecure (`http://`, `git://`) dependencies in `package.json`. |
| `AG-DEP-003` | `LOW` | Unpinned package versions in `requirements.txt` or `pyproject.toml`. |
| `AG-DEP-004` | `LOW` | Missing lockfile (`go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`). |

## 🤖 AI Coding Agent Integration

AlafGadget is designed to act as an independent verification gate for AI coding assistants (**Antigravity / `agy`**, **Claude Code**, **Cursor**, **Windsurf**, **GitHub Copilot**).

Add the following rules to your project's `AGENTS.md` (or `.cursorrules` / `CLAUDE.md`):

```markdown
## AlafGadget Verification Gate

Before creating a Git commit or pushing changes:

1. Run `alafgadget scan . --format json`.
2. Inspect `status`, `summary`, `findings`, and `errors`.
3. If any `CRITICAL` or `HIGH` finding is present (Exit Code `1`), STOP immediately.
4. Present the findings clearly to the user and ask how to proceed.
5. Never treat `UNKNOWN` checks or entries in `errors` as a clean pass.
6. Do not modify files to silence findings without explicit user approval.
```

## 📄 JSON Output Schema

```json
{
  "tool": "alafgadget",
  "version": "0.1.0",
  "project": "payment-service",
  "status": "FAIL",
  "min_severity": "info",
  "duration_ms": 38,
  "summary": {
    "files_scanned": 142,
    "checks_executed": 6,
    "checks_passed": 4,
    "checks_failed": 2,
    "checks_unknown": 0,
    "critical": 0,
    "high": 2,
    "medium": 0,
    "low": 0,
    "info": 0,
    "total_findings": 2,
    "filtered_out": 0,
    "error_count": 0
  },
  "checks": [
    { "id": "secrets", "status": "FAIL" },
    { "id": "sql", "status": "FAIL" },
    { "id": "docker", "status": "PASS" },
    { "id": "permissions", "status": "PASS" },
    { "id": "configuration", "status": "PASS" },
    { "id": "dependencies", "status": "PASS" }
  ],
  "findings": [
    {
      "check_id": "secrets",
      "rule_id": "AG-SEC-002",
      "severity": "high",
      "file": "internal/config/settings.go",
      "line": 24,
      "column": 12,
      "title": "Potential exposed API key",
      "description": "A known API key token pattern was detected in source code.",
      "evidence": "apiKey := \"sk_live_[REDACTED]\""
    }
  ],
  "errors": []
}
```

## 🏗️ Architecture & Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, design rules, known limitations, and a step-by-step guide to adding new check modules.

AlafGadget follows a clean modular monolith layout with strict dependency discipline (`stdlib` first, plus battle-tested parsers for YAML/TOML/`go.mod` and Lipgloss for terminal rendering):

```text
cmd/alafgadget/     # Minimal CLI entrypoint
internal/
  ├── app/          # End-to-end execution & exit code orchestration
  ├── cli/          # Position-independent argument wrapper
  ├── ui/           # Lipgloss TrueColor banner, theme & TTY spinner
  ├── scanner/      # Streaming file reader, binary detector & symlink guard
  ├── project/      # Multi-stack manifest detection
  ├── engine/       # Check registry, panic isolation & deterministic sorting
  ├── checks/       # Independent check implementations + central redaction
  └── report/       # Severity filtering, terminal renderer & JSON encoder
testdata/           # Isolated positive, negative & edge-case test fixtures
```

### Running Quality Checks

Every check requires Test-Driven Development (TDD) coverage across positive, negative, redaction, determinism, and error-handling scenarios:

```bash
gofmt -l .
go vet ./...
go test -race ./...
./alafgadget scan . --exclude testdata
```

## 🗺️ Roadmap

* [x] Deterministic local inspection engine & 6 core security checks (`v0.1.0`)
* [ ] Optional Git `pre-commit` / `pre-push` hook installer
* [ ] Diff-aware fast scanning (`--changed` via Git working tree)
* [ ] Behavioral Test Gap Analysis layer (identifying untested critical module scenarios)

## 📜 License

Released under the [MIT License](LICENSE).