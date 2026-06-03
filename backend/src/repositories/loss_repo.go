package repositories

import (
	"database/sql"

	"fresh-weightrack/backend/src/models"
)

type LossRepo struct {
	db *sql.DB
}

func NewLossRepo(db *sql.DB) *LossRepo {
	return &LossRepo{db: db}
}

func (r *LossRepo) List(period string) ([]models.LossRecord, error) {
	query := "SELECT id, metric_name, period, current_value, target_value, trend, explanation FROM loss_records ORDER BY id ASC"
	args := []interface{}{}

	if period != "" {
		query = "SELECT id, metric_name, period, current_value, target_value, trend, explanation FROM loss_records WHERE period = $1 ORDER BY id ASC"
		args = append(args, period)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.LossRecord
	for rows.Next() {
		var item models.LossRecord
		if err := rows.Scan(&item.ID, &item.MetricName, &item.Period, &item.CurrentValue, &item.TargetValue, &item.Trend, &item.Explanation); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *LossRepo) Create(item *models.LossRecord) error {
	return r.db.QueryRow(
		"INSERT INTO loss_records (metric_name, period, current_value, target_value, trend, explanation) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		item.MetricName, item.Period, item.CurrentValue, item.TargetValue, item.Trend, item.Explanation,
	).Scan(&item.ID)
}

func (r *LossRepo) SumLossAmount() (float64, error) {
	var total sql.NullFloat64
	err := r.db.QueryRow("SELECT SUM(current_value) FROM loss_records").Scan(&total)
	if err != nil {
		return 0, err
	}
	if !total.Valid {
		return 0, nil
	}
	return total.Float64, nil
}

func (r *LossRepo) AvgCurrentVsTarget() (float64, error) {
	var avg sql.NullFloat64
	err := r.db.QueryRow("SELECT AVG(current_value - target_value) FROM loss_records").Scan(&avg)
	if err != nil {
		return 0, err
	}
	if !avg.Valid {
		return 0, nil
	}
	return avg.Float64, nil
}
