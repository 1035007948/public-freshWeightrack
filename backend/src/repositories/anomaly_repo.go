package repositories

import (
	"database/sql"
	"fmt"

	"fresh-weightrack/backend/src/models"
)

type AnomalyRepo struct {
	db *sql.DB
}

func NewAnomalyRepo(db *sql.DB) *AnomalyRepo {
	return &AnomalyRepo{db: db}
}

func (r *AnomalyRepo) List(status, severity, keyword string, page, pageSize int) ([]models.AnomalyRecord, int, error) {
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

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM anomaly_records %s", where)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, code, name, responsible_person, status, created_at, updated_at FROM anomaly_records %s ORDER BY updated_at DESC LIMIT $%d OFFSET $%d", where, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.AnomalyRecord
	for rows.Next() {
		var item models.AnomalyRecord
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.ResponsiblePerson, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *AnomalyRepo) GetByID(id int) (*models.AnomalyRecord, error) {
	var item models.AnomalyRecord
	err := r.db.QueryRow("SELECT id, code, name, responsible_person, status, created_at, updated_at FROM anomaly_records WHERE id = $1", id).
		Scan(&item.ID, &item.Code, &item.Name, &item.ResponsiblePerson, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AnomalyRepo) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE anomaly_records SET status = $1, updated_at = NOW() WHERE id = $2", status, id)
	return err
}

func (r *AnomalyRepo) Create(item *models.AnomalyRecord) error {
	return r.db.QueryRow(
		"INSERT INTO anomaly_records (code, name, responsible_person, status) VALUES ($1, $2, $3, $4) RETURNING id",
		item.Code, item.Name, item.ResponsiblePerson, item.Status,
	).Scan(&item.ID)
}

func (r *AnomalyRepo) CountByStatus() (map[string]int, error) {
	rows, err := r.db.Query("SELECT status, COUNT(*) FROM anomaly_records GROUP BY status")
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

func (r *AnomalyRepo) FindByBarcodeCode(code string) ([]models.AnomalyRecord, error) {
	rows, err := r.db.Query("SELECT id, code, name, responsible_person, status, created_at, updated_at FROM anomaly_records WHERE code ILIKE $1", "%"+code+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.AnomalyRecord
	for rows.Next() {
		var item models.AnomalyRecord
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.ResponsiblePerson, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
