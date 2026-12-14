package monitor

import (
	"context"
	"database/sql"
	"fmt"
)

type Target struct {
	ID  int64
	URL string
}

func GetEnabledTargets(ctx context.Context, db *sql.DB) ([]Target, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, url FROM monitoring_targets WHERE enabled = TRUE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []Target
	for rows.Next() {
		var target Target
		if err := rows.Scan(&target.ID, &target.URL); err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return targets, nil
}

func SaveCheckResult(ctx context.Context, db *sql.DB, targetID int64, result CheckResult) error {
	var statusCode sql.NullInt64

	if result.StatusCode != 0 {
		statusCode = sql.NullInt64{
			Int64: int64(result.StatusCode),
			Valid: true,
		}
	}

	var errorMessage sql.NullString

	if result.Error != "" {
		errorMessage = sql.NullString{
			String: result.Error,
			Valid:  true,
		}
	}

	query := `
		INSERT INTO check_results (
			target_id,
			status_code,
			response_time_ms,
			is_up,
			error
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := db.ExecContext(
		ctx,
		query,
		targetID,
		statusCode,
		result.ResponseTimeMs,
		result.IsUp,
		errorMessage,
	)

	if err != nil {
		return fmt.Errorf("failed to save check result: %w", err)
	}

	return nil
}
