package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type PricePeriodRepo struct {
	db *sql.DB
}

func NewPricePeriodRepo(db *sql.DB) *PricePeriodRepo {
	return &PricePeriodRepo{db: db}
}

func (r *PricePeriodRepo) List(status, severity string, barcodeID, page, pageSize int) ([]models.PricePeriod, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if severity != "" {
		where += fmt.Sprintf(" AND severity = $%d", argIdx)
		args = append(args, severity)
		argIdx++
	}
	if barcodeID > 0 {
		where += fmt.Sprintf(" AND barcode_id = $%d", argIdx)
		args = append(args, barcodeID)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM price_periods %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, barcode_id, anomaly_type, severity, hit_reason, handler, deadline, closed_at, status FROM price_periods %s ORDER BY deadline ASC NULLS LAST LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.PricePeriod
	for rows.Next() {
		var item models.PricePeriod
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.AnomalyType, &item.Severity, &item.HitReason, &item.Handler, &item.Deadline, &item.ClosedAt, &item.Status); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *PricePeriodRepo) GetByBarcodeID(barcodeID int) ([]models.PricePeriod, error) {
	rows, err := r.db.Query("SELECT id, barcode_id, anomaly_type, severity, hit_reason, handler, deadline, closed_at, status FROM price_periods WHERE barcode_id = $1", barcodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.PricePeriod
	for rows.Next() {
		var item models.PricePeriod
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.AnomalyType, &item.Severity, &item.HitReason, &item.Handler, &item.Deadline, &item.ClosedAt, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PricePeriodRepo) Create(item *models.PricePeriod) error {
	return r.db.QueryRow(
		"INSERT INTO price_periods (barcode_id, anomaly_type, severity, hit_reason, handler, deadline, closed_at, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id",
		item.BarcodeID, item.AnomalyType, item.Severity, item.HitReason, item.Handler, item.Deadline, item.ClosedAt, item.Status,
	).Scan(&item.ID)
}

func (r *PricePeriodRepo) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE price_periods SET status = $1 WHERE id = $2", status, id)
	return err
}
