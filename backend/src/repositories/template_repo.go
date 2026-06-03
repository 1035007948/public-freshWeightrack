package repositories

import (
	"database/sql"
	"time"

	"fresh-weightrack/backend/src/models"
)

type TemplateRepo struct {
	db *sql.DB
}

func NewTemplateRepo(db *sql.DB) *TemplateRepo {
	return &TemplateRepo{db: db}
}

func (r *TemplateRepo) List(keyword string) ([]models.ScaleTemplate, error) {
	query := "SELECT id, rule_code, threshold, weight, effective_at, expired_at, description FROM scale_templates ORDER BY effective_at DESC"
	args := []interface{}{}

	if keyword != "" {
		query = "SELECT id, rule_code, threshold, weight, effective_at, expired_at, description FROM scale_templates WHERE rule_code ILIKE $1 OR description ILIKE $1 ORDER BY effective_at DESC"
		args = append(args, "%"+keyword+"%")
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.ScaleTemplate
	for rows.Next() {
		var item models.ScaleTemplate
		var expiredAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.RuleCode, &item.Threshold, &item.Weight, &item.EffectiveAt, &expiredAt, &item.Description); err != nil {
			return nil, err
		}
		if expiredAt.Valid {
			item.ExpiredAt = &expiredAt.Time
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *TemplateRepo) GetByID(id int) (*models.ScaleTemplate, error) {
	var item models.ScaleTemplate
	var expiredAt sql.NullTime
	err := r.db.QueryRow("SELECT id, rule_code, threshold, weight, effective_at, expired_at, description FROM scale_templates WHERE id = $1", id).
		Scan(&item.ID, &item.RuleCode, &item.Threshold, &item.Weight, &item.EffectiveAt, &expiredAt, &item.Description)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if expiredAt.Valid {
		item.ExpiredAt = &expiredAt.Time
	}
	return &item, nil
}

func (r *TemplateRepo) Create(item *models.ScaleTemplate) error {
	return r.db.QueryRow(
		"INSERT INTO scale_templates (rule_code, threshold, weight, effective_at, expired_at, description) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		item.RuleCode, item.Threshold, item.Weight, item.EffectiveAt, item.ExpiredAt, item.Description,
	).Scan(&item.ID)
}

func (r *TemplateRepo) FindExpired(now time.Time) ([]models.ScaleTemplate, error) {
	rows, err := r.db.Query("SELECT id, rule_code, threshold, weight, effective_at, expired_at, description FROM scale_templates WHERE expired_at IS NOT NULL AND expired_at < $1", now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.ScaleTemplate
	for rows.Next() {
		var item models.ScaleTemplate
		var expiredAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.RuleCode, &item.Threshold, &item.Weight, &item.EffectiveAt, &expiredAt, &item.Description); err != nil {
			return nil, err
		}
		if expiredAt.Valid {
			item.ExpiredAt = &expiredAt.Time
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *TemplateRepo) CountByRuleCode(ruleCode string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM scale_templates WHERE rule_code = $1", ruleCode).Scan(&count)
	return count, err
}

func (r *TemplateRepo) FindByRuleCode(ruleCode string) (*models.ScaleTemplate, error) {
	var item models.ScaleTemplate
	var expiredAt sql.NullTime
	err := r.db.QueryRow("SELECT id, rule_code, threshold, weight, effective_at, expired_at, description FROM scale_templates WHERE rule_code = $1", ruleCode).
		Scan(&item.ID, &item.RuleCode, &item.Threshold, &item.Weight, &item.EffectiveAt, &expiredAt, &item.Description)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if expiredAt.Valid {
		item.ExpiredAt = &expiredAt.Time
	}
	return &item, nil
}
