// Package docker implements Check 3 (Docker & Docker Compose Security: AG-DOC-001 through AG-DOC-006).
package docker

import (
	"context"
	"path"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

const checkID = "docker"

// Check inspects Dockerfiles and Docker Compose files for insecure image, user, secret,
// port, privilege, and host-exposure configurations.
type Check struct{}

// New creates a new Docker & Compose Security check.
func New() *Check {
	return &Check{}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "Docker & Compose Security" }

var sensitiveExposePorts = map[string]string{
	"22":   "SSH",
	"23":   "Telnet",
	"2375": "Unencrypted Docker daemon",
	"2376": "Docker daemon TLS",
	"3389": "RDP",
	"5900": "VNC",
}

var sensitiveDockerKeyTokens = []string{
	"password",
	"passwd",
	"secret",
	"api_key",
	"apikey",
	"access_key",
	"private_key",
	"auth_token",
	"access_token",
	"client_secret",
	"token",
}

// Run inspects all Dockerfiles and Docker Compose files in the project.
func (c *Check) Run(ctx context.Context, proj model.Project) checks.Result {
	var (
		findings []model.Finding
		errs     []model.ScanError
	)

	for _, f := range proj.Files {
		if ctx.Err() != nil {
			break
		}
		if f.IsBinary {
			continue
		}

		base := path.Base(f.RelPath)
		lowerBase := strings.ToLower(base)

		switch {
		case isDockerfile(base):
			ff, scanErr := analyzeDockerfile(f)
			if scanErr != nil {
				errs = append(errs, *scanErr)
			}
			findings = append(findings, ff...)
		case isComposeFile(lowerBase):
			ff, scanErr := analyzeComposeFile(f)
			if scanErr != nil {
				errs = append(errs, *scanErr)
			}
			findings = append(findings, ff...)
		}
	}

	return checks.NewResult(checkID, findings, errs)
}

func isDockerfile(base string) bool {
	return base == "Dockerfile" ||
		strings.HasPrefix(base, "Dockerfile.") ||
		strings.HasSuffix(base, ".Dockerfile")
}

func isComposeFile(lowerBase string) bool {
	if lowerBase == "compose.yml" || lowerBase == "compose.yaml" {
		return true
	}
	return strings.HasPrefix(lowerBase, "docker-compose") &&
		(strings.HasSuffix(lowerBase, ".yml") || strings.HasSuffix(lowerBase, ".yaml"))
}

type dockerStage struct {
	fromLine int
	image    string
	hasUser  bool
	lastUser string
	userLine int
	userRaw  string
	fromRaw  string
}

func analyzeDockerfile(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	var (
		findings   []model.Finding
		stages     []dockerStage
		stageNames = make(map[string]bool)
	)

	err := scanner.StreamLines(entry.AbsPath, func(lineNum int, line string) error {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			return nil
		}

		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			return nil
		}

		instr := strings.ToUpper(fields[0])
		rest := strings.TrimSpace(trimmed[len(fields[0]):])

		switch instr {
		case "FROM":
			image, alias := parseFromInstruction(fields[1:])
			stages = append(stages, dockerStage{
				fromLine: lineNum,
				image:    image,
				fromRaw:  trimmed,
			})

			lowerImage := strings.ToLower(image)
			if lowerImage != "scratch" && !stageNames[lowerImage] && isUnpinnedImage(image) {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-DOC-001",
					Severity:    model.SeverityMedium,
					File:        entry.RelPath,
					Line:        lineNum,
					Column:      1,
					Title:       "Unpinned or :latest base image in Dockerfile",
					Description: "Using :latest or omitting an explicit version tag/digest makes container builds unpredictable and hard to reproduce.",
					Evidence:    checks.TruncateEvidence(trimmed),
				})
			}

			if alias != "" {
				stageNames[strings.ToLower(alias)] = true
			}

		case "USER":
			if len(stages) > 0 {
				idx := len(stages) - 1
				stages[idx].hasUser = true
				stages[idx].lastUser = strings.TrimSpace(fields[1])
				stages[idx].userLine = lineNum
				stages[idx].userRaw = trimmed
			}

		case "ENV", "ARG":
			if key, val, ok := parseEnvOrArgAssignment(rest); ok {
				if isSensitiveDockerKey(key) && isConcreteSecretValue(val) {
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-DOC-003",
						Severity:    model.SeverityHigh,
						File:        entry.RelPath,
						Line:        lineNum,
						Column:      1,
						Title:       "Hardcoded secret in Dockerfile " + instr,
						Description: "Secrets defined via ENV or ARG are baked into image layers or build history. Inject secrets at runtime instead.",
						Evidence:    checks.RedactLineValue(trimmed, val),
					})
				}
			}

		case "EXPOSE":
			for _, tok := range fields[1:] {
				port := strings.SplitN(tok, "/", 2)[0]
				if svc, risky := sensitiveExposePorts[port]; risky {
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-DOC-004",
						Severity:    model.SeverityLow,
						File:        entry.RelPath,
						Line:        lineNum,
						Column:      1,
						Title:       "Sensitive management port exposed (" + port + "/" + svc + ")",
						Description: "Exposing remote administration or daemon ports increases container attack surface.",
						Evidence:    checks.TruncateEvidence(trimmed),
					})
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: err.Error(),
		}
	}

	// AG-DOC-002: Verify final build stage drops root privileges.
	if len(stages) > 0 {
		finalStage := stages[len(stages)-1]
		if !finalStage.hasUser {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DOC-002",
				Severity:    model.SeverityMedium,
				File:        entry.RelPath,
				Line:        finalStage.fromLine,
				Column:      1,
				Title:       "Final Dockerfile stage runs as root (missing USER)",
				Description: "No USER instruction was found in the final build stage, so the container runs as root by default.",
				Evidence:    checks.TruncateEvidence(finalStage.fromRaw),
			})
		} else if isRootUser(finalStage.lastUser) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DOC-002",
				Severity:    model.SeverityMedium,
				File:        entry.RelPath,
				Line:        finalStage.userLine,
				Column:      1,
				Title:       "Final Dockerfile stage explicitly runs as root",
				Description: "The final stage sets USER to root/0. Switch to a dedicated non-root user.",
				Evidence:    checks.TruncateEvidence(finalStage.userRaw),
			})
		}
	}

	return findings, nil
}

func parseFromInstruction(tokens []string) (image, alias string) {
	i := 0
	for i < len(tokens) && strings.HasPrefix(tokens[i], "--") {
		i++
	}
	if i >= len(tokens) {
		return "", ""
	}
	image = tokens[i]
	if i+2 < len(tokens) && strings.EqualFold(tokens[i+1], "AS") {
		alias = tokens[i+2]
	}
	return image, alias
}

func isUnpinnedImage(image string) bool {
	if image == "" || strings.HasPrefix(image, "$") {
		return false
	}
	// Digest-pinned image (e.g., alpine@sha256:...) is pinned.
	if strings.Contains(image, "@sha256:") {
		return false
	}
	// Check tag after the last slash (so registry:port/repo is not confused with a tag).
	lastSlash := strings.LastIndex(image, "/")
	tail := image
	if lastSlash >= 0 {
		tail = image[lastSlash+1:]
	}
	colonIdx := strings.LastIndex(tail, ":")
	if colonIdx < 0 {
		return true
	}
	tag := strings.ToLower(tail[colonIdx+1:])
	return tag == "" || tag == "latest"
}

func isRootUser(user string) bool {
	u := strings.ToLower(strings.TrimSpace(user))
	primary := strings.SplitN(u, ":", 2)[0]
	return primary == "root" || primary == "0"
}

func parseEnvOrArgAssignment(rest string) (key, val string, ok bool) {
	if eqIdx := strings.IndexByte(rest, '='); eqIdx > 0 {
		key = strings.TrimSpace(rest[:eqIdx])
		val = strings.Trim(strings.TrimSpace(rest[eqIdx+1:]), `"'`)
		return key, val, key != "" && val != ""
	}
	fields := strings.Fields(rest)
	if len(fields) >= 2 {
		key = fields[0]
		val = strings.Trim(strings.Join(fields[1:], " "), `"'`)
		return key, val, key != "" && val != ""
	}
	return "", "", false
}

func isSensitiveDockerKey(key string) bool {
	lower := strings.ToLower(key)
	for _, tok := range sensitiveDockerKeyTokens {
		if strings.Contains(lower, tok) {
			return true
		}
	}
	return false
}

func isConcreteSecretValue(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" || strings.HasPrefix(trimmed, "$") {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, placeholder := range []string{"example", "changeme", "placeholder", "todo", "dummy", "sample", "your_"} {
		if strings.Contains(lower, placeholder) {
			return false
		}
	}
	return true
}
