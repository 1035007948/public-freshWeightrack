package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type BarcodeRepo struct {
	db *sql.DB
}

func NewBarcodeRepo(db *sql.DB) *BarcodeRepo {
	return &BarcodeRepo{db: db}
}

func (r *BarcodeRepo) List(status, keyword, sortBy, sortDir string, page, pageSize int) ([]models.WeighingBarcode, int, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if keyword != "" {
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+keyword+"%")
		argIdx++
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM weighing_barcodes %s", where)
	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "created_at"
	if sortBy != "" {
		orderBy = sortBy
	}
	orderDir := "DESC"
	if sortDir == "asc" {
		orderDir = "ASC"
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, code, name, responsible_person, status, created_at, updated_at FROM weighing_barcodes %s ORDER BY %s %s LIMIT $%d OFFSET $%d", where, orderBy, orderDir, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.WeighingBarcode
	for rows.Next() {
		var item models.WeighingBarcode
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.ResponsiblePerson, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *BarcodeRepo) GetByID(id int) (*models.WeighingBarcode, error) {
	var item models.WeighingBarcode
	err := r.db.QueryRow("SELECT id, code, name, responsible_person, status, created_at, updated_at FROM weighing_barcodes WHERE id = $1", id).
		Scan(&item.ID, &item.Code, &item.Name, &item.ResponsiblePerson, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *BarcodeRepo) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE weighing_barcodes SET status = $1, updated_at = NOW() WHERE id = $2", status, id)
	return err
}

func (r *BarcodeRepo) Create(item *models.WeighingBarcode) error {
	return r.db.QueryRow(
		"INSERT INTO weighing_barcodes (code, name, responsible_person, status) VALUES ($1, $2, $3, $4) RETURNING id",
		item.Code, item.Name, item.ResponsiblePerson, item.Status,
	).Scan(&item.ID)
}

func (r *BarcodeRepo) CountByStatus() (map[string]int, error) {
	rows, err := r.db.Query("SELECT status, COUNT(*) FROM weighing_barcodes GROUP BY status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, nil
}
