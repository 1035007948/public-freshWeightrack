package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type AuditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) *AuditRepo {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) List(entityType string, entityID int, page, pageSize int) ([]models.AuditLog, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if entityType != "" {
		where += fmt.Sprintf(" AND entity_type = $%d", argIdx)
		args = append(args, entityType)
		argIdx++
	}
	if entityID > 0 {
		where += fmt.Sprintf(" AND entity_id = $%d", argIdx)
		args = append(args, entityID)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit_logs %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, entity_type, entity_id, action, prev_status, next_status, operator, reason, created_at FROM audit_logs %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.AuditLog
	for rows.Next() {
		var item models.AuditLog
		if err := rows.Scan(&item.ID, &item.EntityType, &item.EntityID, &item.Action, &item.PrevStatus, &item.NextStatus, &item.Operator, &item.Reason, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *AuditRepo) Create(log *models.AuditLog) error {
	return r.db.QueryRow(
		"INSERT INTO audit_logs (entity_type, entity_id, action, prev_status, next_status, operator, reason) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id",
		log.EntityType, log.EntityID, log.Action, log.PrevStatus, log.NextStatus, log.Operator, log.Reason,
	).Scan(&log.ID)
}
