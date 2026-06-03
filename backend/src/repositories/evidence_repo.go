package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type EvidenceRepo struct {
	db *sql.DB
}

func NewEvidenceRepo(db *sql.DB) *EvidenceRepo {
	return &EvidenceRepo{db: db}
}

func (r *EvidenceRepo) List(source, keyword string, page, pageSize int) ([]models.AnomalyReceipt, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if source != "" {
		where += fmt.Sprintf(" AND source = $%d", argIdx)
		args = append(args, source)
		argIdx++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (evidence_code ILIKE $%d OR summary ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+keyword+"%")
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM anomaly_receipts %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, evidence_code, source, summary, attachment, collected_at, confirmer FROM anomaly_receipts %s ORDER BY collected_at DESC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.AnomalyReceipt
	for rows.Next() {
		var item models.AnomalyReceipt
		if err := rows.Scan(&item.ID, &item.EvidenceCode, &item.Source, &item.Summary, &item.Attachment, &item.CollectedAt, &item.Confirmer); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *EvidenceRepo) Create(item *models.AnomalyReceipt) error {
	return r.db.QueryRow(
		"INSERT INTO anomaly_receipts (evidence_code, source, summary, attachment, collected_at, confirmer) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		item.EvidenceCode, item.Source, item.Summary, item.Attachment, item.CollectedAt, item.Confirmer,
	).Scan(&item.ID)
}
