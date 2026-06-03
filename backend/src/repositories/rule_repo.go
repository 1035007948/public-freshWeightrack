package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type RuleRepo struct {
	db *sql.DB
}

func NewRuleRepo(db *sql.DB) *RuleRepo {
	return &RuleRepo{db: db}
}

func (r *RuleRepo) List(checkResult string, page, pageSize int) ([]models.RuleConfig, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if checkResult != "" {
		where += fmt.Sprintf(" AND check_result = $%d", argIdx)
		args = append(args, checkResult)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM rule_configs %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, batch_no, import_source, check_result, error_count, success_count, snapshot_version, weights_config, created_at FROM rule_configs %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.RuleConfig
	for rows.Next() {
		var item models.RuleConfig
		var weightsConfig sql.NullString
		if err := rows.Scan(&item.ID, &item.BatchNo, &item.ImportSource, &item.CheckResult, &item.ErrorCount, &item.SuccessCount, &item.SnapshotVersion, &weightsConfig, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		if weightsConfig.Valid {
			item.WeightsConfig = weightsConfig.String
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *RuleRepo) GetByBatchNo(batchNo string) (*models.RuleConfig, error) {
	var item models.RuleConfig
	var weightsConfig sql.NullString
	err := r.db.QueryRow("SELECT id, batch_no, import_source, check_result, error_count, success_count, snapshot_version, weights_config, created_at FROM rule_configs WHERE batch_no = $1", batchNo).
		Scan(&item.ID, &item.BatchNo, &item.ImportSource, &item.CheckResult, &item.ErrorCount, &item.SuccessCount, &item.SnapshotVersion, &weightsConfig, &item.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if weightsConfig.Valid {
		item.WeightsConfig = weightsConfig.String
	}
	return &item, nil
}

func (r *RuleRepo) Create(item *models.RuleConfig) error {
	return r.db.QueryRow(
		"INSERT INTO rule_configs (batch_no, import_source, check_result, error_count, success_count, snapshot_version, weights_config) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id",
		item.BatchNo, item.ImportSource, item.CheckResult, item.ErrorCount, item.SuccessCount, item.SnapshotVersion, item.WeightsConfig,
	).Scan(&item.ID)
}

func (r *RuleRepo) UpdateCheckResult(batchNo, result string, errorCount, successCount int) error {
	_, err := r.db.Exec("UPDATE rule_configs SET check_result = $1, error_count = $2, success_count = $3 WHERE batch_no = $4", result, errorCount, successCount, batchNo)
	return err
}
