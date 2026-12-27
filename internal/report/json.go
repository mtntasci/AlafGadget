package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteJSON serializes rep as clean, indented JSON with HTML escaping disabled.
// No banners, spinners, or ANSI escape sequences are ever written.
func WriteJSON(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteJSONFile writes rep as clean, indented JSON to filePath, creating parent directories if needed.
func WriteJSONFile(filePath string, rep Report) error {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, rep); err != nil {
		return fmt.Errorf("encode JSON report: %w", err)
	}

	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory %q: %w", dir, err)
		}
	}

	if err := os.WriteFile(filePath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write JSON report %q: %w", filePath, err)
	}
	return nil
}
