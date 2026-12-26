package sqlfixtures

import (
	"context"
	"database/sql"
	"fmt"
)

func VulnerableQueries(ctx context.Context, db *sql.DB, userID string, status string) {
	// AG-SQL-001: direct + concatenation in Query
	_, _ = db.Query("SELECT * FROM users WHERE id = " + userID)

	// AG-SQL-001: fmt.Sprintf in ExecContext
	_, _ = db.ExecContext(ctx, fmt.Sprintf("DELETE FROM sessions WHERE user_id = '%s'", userID))

	// AG-SQL-001: direct + concatenation in QueryRow
	_ = db.QueryRow("SELECT name FROM users WHERE status = '" + status + "'")

	// AG-SQL-002: dynamic SQL string assignment via +
	query := "SELECT id, email FROM users WHERE status = '" + status + "'"
	_ = query

	// AG-SQL-002: dynamic SQL string assignment via fmt.Sprintf
	var updateSQL = fmt.Sprintf("UPDATE users SET active = 1 WHERE id = %s", userID)
	_ = updateSQL
}
