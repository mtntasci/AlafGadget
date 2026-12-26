package fixtures

import "os"

var (
	SafeAPIKey      = os.Getenv("API_KEY")
	SafePlaceholder = "changeme_placeholder"
	SafeDSN         = "postgres://appuser:${DB_PASSWORD}@localhost:5432/orders"
)
