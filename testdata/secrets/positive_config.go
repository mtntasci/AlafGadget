package fixtures

const (
	// Triggers AG-SEC-003 (connection string with embedded password).
	DatabaseDSN = "postgres://appuser:LocalFixturePass987@db.internal:5432/orders"

	// Triggers AG-SEC-004 (hardcoded secret assignment).
	JWTSecret = "fixture_static_signing_value_98765"
)
