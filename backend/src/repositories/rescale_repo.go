package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type RescaleRepo struct {
	db *sql.DB
}

func NewRescaleRepo(db *sql.DB) *RescaleRepo {
	return &RescaleRepo{db: db}
}

func (r *RescaleRepo) List(barcodeID, page, pageSize int) ([]models.RescaleResult, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if barcodeID > 0 {
		where += fmt.Sprintf(" AND barcode_id = $%d", argIdx)
		args = append(args, barcodeID)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM rescale_results %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, barcode_id, operator, action, prev_status, next_status, reason, created_at FROM rescale_results %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.RescaleResult
	for rows.Next() {
		var item models.RescaleResult
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.Operator, &item.Action, &item.PrevStatus, &item.NextStatus, &item.Reason, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *RescaleRepo) GetByBarcodeID(barcodeID int) ([]models.RescaleResult, error) {
	rows, err := r.db.Query("SELECT id, barcode_id, operator, action, prev_status, next_status, reason, created_at FROM rescale_results WHERE barcode_id = $1 ORDER BY created_at DESC", barcodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.RescaleResult
	for rows.Next() {
		var item models.RescaleResult
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.Operator, &item.Action, &item.PrevStatus, &item.NextStatus, &item.Reason, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *RescaleRepo) Create(item *models.RescaleResult) error {
	return r.db.QueryRow(
		"INSERT INTO rescale_results (barcode_id, operator, action, prev_status, next_status, reason) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		item.BarcodeID, item.Operator, item.Action, item.PrevStatus, item.NextStatus, item.Reason,
	).Scan(&item.ID)
}

func (r *RescaleRepo) AvgDiff() (float64, error) {
	var avg sql.NullFloat64
	err := r.db.QueryRow("SELECT AVG(CASE WHEN next_status = 'closed' THEN 0 ELSE 1 END) FROM rescale_results").Scan(&avg)
	if err != nil {
		return 0, err
	}
	if !avg.Valid {
		return 0, nil
	}
	return avg.Float64, nil
}
