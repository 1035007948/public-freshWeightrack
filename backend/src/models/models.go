package models

import "time"

type WeighingBarcode struct {
	ID               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ResponsiblePerson string   `json:"responsible_person"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type FreshSKU struct {
	ID        int    `json:"id"`
	BarcodeID int    `json:"barcode_id"`
	Code      string `json:"code"`
	Type      string `json:"type"`
	Batch     string `json:"batch"`
	Priority  int    `json:"priority"`
	Remark    string `json:"remark"`
	Status    string `json:"status"`
}

type ScaleTemplate struct {
	ID           int       `json:"id"`
	RuleCode     string    `json:"rule_code"`
	Threshold    float64   `json:"threshold"`
	Weight       float64   `json:"weight"`
	EffectiveAt  time.Time `json:"effective_at"`
	ExpiredAt    *time.Time `json:"expired_at"`
	Description  string    `json:"description"`
}

type PricePeriod struct {
	ID          int        `json:"id"`
	BarcodeID   int        `json:"barcode_id"`
	AnomalyType string     `json:"anomaly_type"`
	Severity    string     `json:"severity"`
	HitReason   string     `json:"hit_reason"`
	Handler     string     `json:"handler"`
	Deadline    *time.Time `json:"deadline"`
	ClosedAt    *time.Time `json:"closed_at"`
	Status      string     `json:"status"`
}

type AnomalyReceipt struct {
	ID           int       `json:"id"`
	EvidenceCode string    `json:"evidence_code"`
	Source       string    `json:"source"`
	Summary      string    `json:"summary"`
	Attachment   string    `json:"attachment"`
	CollectedAt  time.Time `json:"collected_at"`
	Confirmer    string    `json:"confirmer"`
}

type LossRecord struct {
	ID           int     `json:"id"`
	MetricName   string  `json:"metric_name"`
	Period       string  `json:"period"`
	CurrentValue float64 `json:"current_value"`
	TargetValue  float64 `json:"target_value"`
	Trend        string  `json:"trend"`
	Explanation  string  `json:"explanation"`
}

type RescaleResult struct {
	ID          int       `json:"id"`
	BarcodeID   int       `json:"barcode_id"`
	Operator    string    `json:"operator"`
	Action      string    `json:"action"`
	PrevStatus  string    `json:"prev_status"`
	NextStatus  string    `json:"next_status"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}

type RuleConfig struct {
	ID              int       `json:"id"`
	BatchNo         string    `json:"batch_no"`
	ImportSource    string    `json:"import_source"`
	CheckResult     string    `json:"check_result"`
	ErrorCount      int       `json:"error_count"`
	SuccessCount    int       `json:"success_count"`
	SnapshotVersion string    `json:"snapshot_version"`
	WeightsConfig   string    `json:"weights_config"`
	CreatedAt       time.Time `json:"created_at"`
}

type AnomalyRecord struct {
	ID               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ResponsiblePerson string   `json:"responsible_person"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID          int       `json:"id"`
	EntityType  string    `json:"entity_type"`
	EntityID    int       `json:"entity_id"`
	Action      string    `json:"action"`
	PrevStatus  string    `json:"prev_status"`
	NextStatus  string    `json:"next_status"`
	Operator    string    `json:"operator"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}
