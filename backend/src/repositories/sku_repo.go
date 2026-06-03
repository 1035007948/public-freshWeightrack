package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type SKURepo struct {
	db *sql.DB
}

func NewSKURepo(db *sql.DB) *SKURepo {
	return &SKURepo{db: db}
}

func (r *SKURepo) List(status, skuType, keyword string, page, pageSize int) ([]models.FreshSKU, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if skuType != "" {
		where += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, skuType)
		argIdx++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (code ILIKE $%d OR remark ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+keyword+"%")
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM fresh_skus %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, barcode_id, code, type, batch, priority, remark, status FROM fresh_skus %s ORDER BY priority DESC, id ASC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.FreshSKU
	for rows.Next() {
		var item models.FreshSKU
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.Code, &item.Type, &item.Batch, &item.Priority, &item.Remark, &item.Status); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *SKURepo) GetByBarcodeID(barcodeID int) ([]models.FreshSKU, error) {
	rows, err := r.db.Query("SELECT id, barcode_id, code, type, batch, priority, remark, status FROM fresh_skus WHERE barcode_id = $1", barcodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.FreshSKU
	for rows.Next() {
		var item models.FreshSKU
		if err := rows.Scan(&item.ID, &item.BarcodeID, &item.Code, &item.Type, &item.Batch, &item.Priority, &item.Remark, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *SKURepo) Create(item *models.FreshSKU) error {
	return r.db.QueryRow(
		"INSERT INTO fresh_skus (barcode_id, code, type, batch, priority, remark, status) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id",
		item.BarcodeID, item.Code, item.Type, item.Batch, item.Priority, item.Remark, item.Status,
	).Scan(&item.ID)
}
