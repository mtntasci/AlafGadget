package report

import (
	"encoding/json"
	"io"
)

// WriteJSON serializes rep as clean, indented JSON with HTML escaping disabled.
// No banners, spinners, or ANSI escape sequences are ever written.
func WriteJSON(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
