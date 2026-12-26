package sqlfixtures

import (
	"context"
	"database/sql"
)

const (
	usersTable = "users"
	baseSelect = "SELECT id, email FROM " + usersTable
)

func SafeQueries(ctx context.Context, db *sql.DB, userID string) {
	// Parameterized queries should produce zero findings.
	_, _ = db.Query("SELECT * FROM users WHERE id = $1", userID)
	_, _ = db.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	_ = db.QueryRow(baseSelect+" WHERE id = $1", userID)
}
