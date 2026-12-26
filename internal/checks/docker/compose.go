package docker

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mtntasci/AlafGadget/internal/model"
)

var dangerousCapabilities = map[string]bool{
	"ALL":        true,
	"SYS_ADMIN":  true,
	"NET_ADMIN":  true,
	"SYS_PTRACE": true,
	"SYS_MODULE": true,
}

func analyzeComposeFile(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	data, err := os.ReadFile(entry.AbsPath)
	if err != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: err.Error(),
		}
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: err.Error(),
		}
	}

	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil
	}

	servicesNode := findMappingValue(doc.Content[0], "services")
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode {
		return nil, nil
	}

	var findings []model.Finding

	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcName := servicesNode.Content[i].Value
		svcBody := servicesNode.Content[i+1]
		if svcBody.Kind != yaml.MappingNode {
			continue
		}

		// AG-DOC-005: privileged: true
		if privNode := findMappingValue(svcBody, "privileged"); privNode != nil && privNode.Kind == yaml.ScalarNode {
			if strings.EqualFold(strings.TrimSpace(privNode.Value), "true") {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-DOC-005",
					Severity:    model.SeverityCritical,
					File:        entry.RelPath,
					Line:        privNode.Line,
					Column:      privNode.Column,
					Title:       "Privileged container enabled in Docker Compose",
					Description: "Service \"" + svcName + "\" runs with privileged: true, granting full host kernel capabilities.",
					Evidence:    "services." + svcName + ".privileged: true",
				})
			}
		}

		// AG-DOC-006: network_mode: host
		if netNode := findMappingValue(svcBody, "network_mode"); netNode != nil && netNode.Kind == yaml.ScalarNode {
			if strings.EqualFold(strings.TrimSpace(netNode.Value), "host") {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-DOC-006",
					Severity:    model.SeverityHigh,
					File:        entry.RelPath,
					Line:        netNode.Line,
					Column:      netNode.Column,
					Title:       "Host network mode enabled in Docker Compose",
					Description: "Service \"" + svcName + "\" shares the host network namespace (network_mode: host).",
					Evidence:    "services." + svcName + ".network_mode: host",
				})
			}
		}

		// AG-DOC-006: Docker socket bind mount (/var/run/docker.sock)
		if volNode := findMappingValue(svcBody, "volumes"); volNode != nil && volNode.Kind == yaml.SequenceNode {
			for _, item := range volNode.Content {
				if volStr, line, col, ok := extractDockerSockMount(item); ok {
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-DOC-006",
						Severity:    model.SeverityHigh,
						File:        entry.RelPath,
						Line:        line,
						Column:      col,
						Title:       "Docker daemon socket mounted into container",
						Description: "Service \"" + svcName + "\" mounts /var/run/docker.sock, effectively granting root control over the host.",
						Evidence:    "services." + svcName + ".volumes: " + volStr,
					})
				}
			}
		}

		// AG-DOC-006: Dangerous Linux capabilities in cap_add
		if capNode := findMappingValue(svcBody, "cap_add"); capNode != nil && capNode.Kind == yaml.SequenceNode {
			for _, item := range capNode.Content {
				if item.Kind != yaml.ScalarNode {
					continue
				}
				capName := strings.ToUpper(strings.TrimSpace(item.Value))
				if dangerousCapabilities[capName] {
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-DOC-006",
						Severity:    model.SeverityHigh,
						File:        entry.RelPath,
						Line:        item.Line,
						Column:      item.Column,
						Title:       "Dangerous Linux capability added (" + capName + ")",
						Description: "Service \"" + svcName + "\" adds capability " + capName + ", weakening container isolation.",
						Evidence:    "services." + svcName + ".cap_add: " + capName,
					})
				}
			}
		}
	}

	return findings, nil
}

func findMappingValue(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func extractDockerSockMount(item *yaml.Node) (val string, line, col int, ok bool) {
	switch item.Kind {
	case yaml.ScalarNode:
		if strings.Contains(item.Value, "docker.sock") {
			return item.Value, item.Line, item.Column, true
		}
	case yaml.MappingNode:
		if src := findMappingValue(item, "source"); src != nil && strings.Contains(src.Value, "docker.sock") {
			return src.Value, src.Line, src.Column, true
		}
	}
	return "", 0, 0, false
}
