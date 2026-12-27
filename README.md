# 🕵️‍♂️ AlafGadget

[![License: MIT](https://img.shields.io/badge/License-MIT-7B61FF.svg?style=flat-square)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8.svg?style=flat-square&logo=go)](https://go.dev/)
[![Mode: 100% Local](https://img.shields.io/badge/Mode-100%25_Local-00E5FF.svg?style=flat-square)](https://gadget.alafforge.com)
[![Website](https://img.shields.io/badge/Website-gadget.alafforge.com-111520.svg?style=flat-square)](https://gadget.alafforge.com)
[![EN](https://flagcdn.com/24x18/gb.png)](README.md)
[![TR](https://flagcdn.com/24x18/tr.png)](ReadmeTr.md)

> 🤖 **This project was developed using Artificial Intelligence.** *(Yes, this document too!)*
>
> 🎵 *As the legendary Turkish artist Orhan Gencebay says in his famous song: **"Hatasız kul olmaz, hatamla sev beni"** ("No one is without faults; love me despite mine"). Neither humans nor AI can write flawless code. That's exactly why AlafGadget exists.*

## Find Security Risks in Your Projects Before They Become Problems

**AlafGadget** checks your projects for security risks and configuration mistakes before you commit or deploy. It runs entirely on your computer—without connecting to an external server or AI service. **Your source code never leaves your machine.**

You can use AlafGadget in two ways:
1. **Standalone Terminal App (`alafgadget`):** Opens its own interactive workspace (`gadget >`) showing system health, project details, security scans, and recent security advisories.
2. **Direct CLI (`alafgadget scan .`):** Runs checks directly from the command line—ideal for scripts, CI/CD pipelines, and AI coding agents.

---

## ✨ Why AlafGadget?

* **100% Local & Works Offline:** No cloud uploads, no accounts, and no telemetry. All security checks run directly on your computer.
* **No AI Guessing:** Uses clear, predictable rules and code parsing instead of AI guesses. The same code always gives the exact same result.
* **Read-Only & Safe:** AlafGadget never edits, deletes, or rewrites your files. You decide what to fix.
* **Automatic Secret Masking:** Passwords, tokens, and keys found in your files are automatically hidden with `[REDACTED]` in all reports.
* **Built for Developers & AI Agents:** Features an interactive terminal interface for humans, plus clean `--format json` output and standard exit codes for AI coding tools (Antigravity, Claude Code, Cursor, Windsurf).

---

## 🖥️ Two Ways to Use

### 1. Interactive Terminal App

Run `alafgadget` with no arguments to open the standalone terminal environment:

```text
╔══════════════════════════════════════════════════════════════════════════╗
║                               ALAFGADGET                                 ║
║             v0.1.0 · Single Go Binary · Works Offline                    ║
╚══════════════════════════════════════════════════════════════════════════╝

╭─ SYSTEM ─────────────────────────╮  ╭─ PROJECT ──────────────────────────╮
│  OS        Ubuntu 24.04          │  │  DIRECTORY  /home/user/my-api      │
│  ARCH      amd64                 │  │  STACKS     Go · Docker · Compose  │
│  CPU       12%                   │  │  FILES      1,284                  │
│  MEMORY    5.2 / 16.0 GB         │  │                                    │
╰──────────────────────────────────╯  ╰────────────────────────────────────╯

COMMANDS
  scan         Scan current project for security risks
  info         Show live system information (OS, CPU, RAM, Disk)
  advisories   Check critical security advisories from the last 10 days
  help         Show available commands and shortcuts
  clear        Clear the screen
  exit         Exit AlafGadget

gadget > scan
```

*(Note: When online, `advisories` and interactive `scan` can optionally fetch public critical security advisories from the last 10 days via a simple read-only request—without sending any of your project data. Offline? It silently skips advisories without errors.)*

### 2. Direct CLI Mode (For Terminal, CI & AI Agents)

Pass a command directly to run headless checks without opening the interactive screen:

```text
  FAIL  HIGH  AG-SEC-002 · Potential exposed API key
  ├─ File      internal/config/settings.go:24:12
  ├─ Evidence  apiKey := "sk_live_[REDACTED]"
  ╰─ Detail    A known API token pattern was detected in source code.

  FAIL  HIGH  AG-SQL-001 · Dynamic SQL query concatenation
  ├─ File      internal/user/repository.go:48:18
  ├─ Evidence  db.Query("SELECT * FROM users WHERE id = " + userID)
  ╰─ Detail    Unsanitized string concatenation in database/sql call.

╭─ Verdict: BLOCKED (Exit 1) ──────────────────────────────────────────────╮
│  2 high-severity findings require attention before commit or deploy.     │
╰──────────────────────────────────────────────────────────────────────────╯
```

---

## 🚀 Installation

### Install with Go (Go 1.23+)

```bash
go install github.com/mtntasci/AlafGadget/cmd/alafgadget@latest
```

### Build from Source

```bash
git clone https://github.com/mtntasci/AlafGadget.git
cd AlafGadget
go build -o alafgadget ./cmd/alafgadget
```

Runs as a single standalone binary on **Linux** (`amd64`, `arm64`), **macOS** (`amd64`, `arm64` / Apple Silicon), and **Windows** (`amd64`).

---

## 🛠️ Quick Commands & Flags

```bash
# Open the standalone interactive terminal app
alafgadget

# Scan the current folder directly from CLI
alafgadget scan .

# Scan another project folder
alafgadget scan ./my-project

# Output pure JSON (best for AI coding agents and CI/CD)
alafgadget scan . --format json

# Export scan results directly to a JSON file
alafgadget scan . --output report.json
alafgadget scan . -o reports/scan.json

# Show only high and critical findings
alafgadget scan . --severity high

# Skip extra folders or file patterns
alafgadget scan . --exclude testdata --exclude "*.gen.go"

# Turn off terminal colors
alafgadget scan . --no-color

# Show version or help
alafgadget version
alafgadget help
```

### CLI Flags (`scan`)

| Flag | Values / Default | What It Does |
| :--- | :--- | :--- |
| `--format` | `text` (default), `json` | Chooses visual terminal output or pure JSON. |
| `--severity` | `critical`, `high`, `medium`, `low`, `info` (default) | Filters findings by minimum severity level in both text and JSON reports. |
| `--exclude` | Folder or file pattern | Skips additional paths on top of default ignored folders (`.git`, `node_modules`, `vendor`, `dist`, `build`, etc.). |
| `--no-color` | `false` | Disables ANSI colors (also respects `NO_COLOR=1`). |

### Exit Codes

| Code | Meaning |
| :--- | :--- |
| **`0`** | **Clean:** Scan finished with zero `CRITICAL` or `HIGH` risks. |
| **`1`** | **Risks Found:** At least one `CRITICAL` or `HIGH` risk was found. |
| **`2`** | **Setup Error:** Invalid CLI flag or target project folder could not be opened. |

*(If an individual file cannot be read or parsed during a scan, AlafGadget does not crash—it marks that check as `UNKNOWN` and lists the issue under `errors` so unreadable files are never silently counted as safe.)*

---

## 🔍 Six Essential Checks. No Cloud. No AI.

Every check runs directly on your computer, masks sensitive values, and works without an internet connection.

### 1. Secrets Detection (`secrets`)
Finds private keys, API tokens, passwords embedded in connection strings, and exposed `.env` files.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-SEC-001` | `CRITICAL` | Private key blocks (`RSA`, `EC`, `OPENSSH`, `DSA`, `PGP`). |
| `AG-SEC-002` | `HIGH` | API keys & tokens (AWS, GitHub, Stripe, Slack, OpenAI, Anthropic, etc.). |
| `AG-SEC-003` | `HIGH` | Passwords inside connection strings (`postgres://`, `mysql://`, `mongodb+srv://`, `smtp://`). |
| `AG-SEC-004` | `MEDIUM` | Hardcoded passwords and secrets in code (ignores `os.Getenv`, `${VAR}`, and sample placeholders). |
| `AG-SEC-005` | `MEDIUM` | Real `.env` / `.env.production` files that are not ignored in `.gitignore`. |

### 2. SQL Injection Detection (`sql`)
Checks Go `database/sql` calls using AST analysis and scans JavaScript, TypeScript, Python, PHP, and Ruby files for unsafe SQL queries.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-SQL-001` | `HIGH` | **Go AST:** String concatenation (`+`) or `fmt.Sprintf` directly inside `database/sql` query calls. |
| `AG-SQL-002` | `MEDIUM` | **Go AST:** Variables dynamically concatenated into SQL query strings. |
| `AG-SQL-003` | `HIGH` | **Multi-Language:** Unsafe variable interpolation in SQL strings across `.js`, `.ts`, `.py`, `.php`, and `.rb`. |

### 3. Docker & Compose Security (`docker`)
Catches risky container settings in `Dockerfile` and `docker-compose.yml` files.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-DOC-001` | `MEDIUM` | Unpinned images or `:latest` tags in `FROM` (`scratch` excluded). |
| `AG-DOC-002` | `MEDIUM` | Missing `USER` or running as `root` in the final build stage. |
| `AG-DOC-003` | `HIGH` | Secrets hardcoded in `ENV` or `ARG` instructions. |
| `AG-DOC-004` | `LOW` | Exposed admin ports such as `22` or `2375`. |
| `AG-DOC-005` | `CRITICAL` | `privileged: true` containers in `docker-compose`. |
| `AG-DOC-006` | `HIGH` | `network_mode: host`, mounted `/var/run/docker.sock`, or dangerous capabilities (`SYS_ADMIN`, `ALL`). |

### 4. File Permissions (`permissions`)
Checks Unix/Linux/macOS file permissions for exposed keys and overly open files *(safely skipped on Windows)*.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-PRM-001` | `CRITICAL` | Private key files (`*.pem`, `*.key`, `id_rsa`, `id_ed25519`) readable by group or others. |
| `AG-PRM-002` | `HIGH` | Sensitive files (`.env*`, `*secret*`, `*credentials*`) open to everyone. |
| `AG-PRM-003` | `HIGH` | Files writable by everyone (`world-writable`). |
| `AG-PRM-004` | `LOW` | Unnecessary executable permissions on code or config files (`.go`, `.json`, `.yaml`, `.md`, `.sql`, `.env`). |

### 5. Configuration Security (`configuration`)
Spots unsafe settings left behind during development.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-CFG-001` | `HIGH` | Disabled TLS verification (`InsecureSkipVerify: true`, `NODE_TLS_REJECT_UNAUTHORIZED=0`, `verify=False`, `sslmode=disable`). |
| `AG-CFG-002` | `MEDIUM` | Enabled debug modes (`DEBUG=true`, `APP_DEBUG=true`). |
| `AG-CFG-003` | `MEDIUM` | Overly permissive wildcard CORS (`*`) policies. |
| `AG-CFG-004` | `HIGH` | Default usernames and passwords (`admin:admin`, `root:root`, `postgres:postgres`). |

### 6. Dependency Checks (`dependencies`)
Inspects Go, Node.js, and Python dependency files offline without sending package lists over the network.

| Rule | Severity | What It Finds |
| :--- | :--- | :--- |
| `AG-DEP-001` | `MEDIUM` | Local folder `replace` paths (`../`, `./`) left inside `go.mod`. |
| `AG-DEP-002` | `HIGH` | Wildcard (`*`, `latest`) or unencrypted (`http://`, `git://`) packages in `package.json`. |
| `AG-DEP-003` | `LOW` | Unpinned package versions in `requirements.txt` or `pyproject.toml`. |
| `AG-DEP-004` | `LOW` | Missing lockfiles (`go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`). |

---

## 🤖 Using with AI Coding Agents

AI coding tools write working code fast, but they can miss security details. Add this block to your project's `AGENTS.md` (or `CLAUDE.md` / `.cursorrules`) so your AI assistant checks its own work before committing:

```markdown
## AlafGadget Security Check

Before running `git commit` or `git push`:

1. Run `alafgadget scan . --format json`.
2. Check `status`, `summary`, `findings`, and `errors`.
3. If any `CRITICAL` or `HIGH` finding exists (Exit Code `1`), STOP and do not commit.
4. Show the findings to the user and ask how they want to proceed.
5. Do not treat `UNKNOWN` checks or `errors` as a clean pass.
```

---

## 🧪 Development & Testing

```bash
gofmt -l .
go vet ./...
go test -race ./...
./alafgadget scan . --exclude testdata
```

---

## ⚖️ Open Source & License

> **AlafGadget** is free and open-source software—part of the **[AlafForge](https://alafforge.com)** developer ecosystem ([gadget.alafforge.com](https://gadget.alafforge.com)). Feel free to use, inspect, fork, and improve it in personal or commercial projects.
>
> 📄 Released under the **[MIT License (`LICENSE`)](./LICENSE)**.  
> *Copyright © 2026 [Metin Taşçı (`@mtntasci`)](https://github.com/mtntasci) · [X / Twitter](https://x.com/mtntasci)*