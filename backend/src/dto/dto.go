package dto

import "time"

type ListRequest struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Status   string `query:"status"`
	Keyword  string `query:"keyword"`
	SortBy   string `query:"sort_by"`
	SortDir  string `query:"sort_dir"`
}

type BarcodeListResponse struct {
	Items []BarcodeItem `json:"items"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
}

type BarcodeItem struct {
	ID               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ResponsiblePerson string   `json:"responsible_person"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type BarcodeDetail struct {
	ID               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ResponsiblePerson string   `json:"responsible_person"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	SKUs             []SKUItem `json:"skus"`
	PricePeriods     []PricePeriodItem `json:"price_periods"`
	RescaleResults   []RescaleResultItem `json:"rescale_results"`
}

type SKUItem struct {
	ID        int    `json:"id"`
	BarcodeID int    `json:"barcode_id"`
	Code      string `json:"code"`
	Type      string `json:"type"`
	Batch     string `json:"batch"`
	Priority  int    `json:"priority"`
	Remark    string `json:"remark"`
	Status    string `json:"status"`
}

type SKUListResponse struct {
	Items []SKUItem `json:"items"`
	Total int       `json:"total"`
	Page  int       `json:"page"`
	Size  int       `json:"size"`
}

type ScaleTemplateItem struct {
	ID          int        `json:"id"`
	RuleCode    string     `json:"rule_code"`
	Threshold   float64    `json:"threshold"`
	Weight      float64    `json:"weight"`
	EffectiveAt time.Time  `json:"effective_at"`
	ExpiredAt   *time.Time `json:"expired_at"`
	Description string     `json:"description"`
}

type ScaleTemplateListResponse struct {
	Items []ScaleTemplateItem `json:"items"`
	Total int                 `json:"total"`
}

type PricePeriodItem struct {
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

type PricePeriodListResponse struct {
	Items []PricePeriodItem `json:"items"`
	Total int               `json:"total"`
}

type AnomalyReceiptItem struct {
	ID           int       `json:"id"`
	EvidenceCode string    `json:"evidence_code"`
	Source       string    `json:"source"`
	Summary      string    `json:"summary"`
	Attachment   string    `json:"attachment"`
	CollectedAt  time.Time `json:"collected_at"`
	Confirmer    string    `json:"confirmer"`
}

type EvidenceListResponse struct {
	Items []AnomalyReceiptItem `json:"items"`
	Total int                  `json:"total"`
}

type LossRecordItem struct {
	ID           int     `json:"id"`
	MetricName   string  `json:"metric_name"`
	Period       string  `json:"period"`
	CurrentValue float64 `json:"current_value"`
	TargetValue  float64 `json:"target_value"`
	Trend        string  `json:"trend"`
	Explanation  string  `json:"explanation"`
}

type RescaleResultItem struct {
	ID         int       `json:"id"`
	BarcodeID  int       `json:"barcode_id"`
	Operator   string    `json:"operator"`
	Action     string    `json:"action"`
	PrevStatus string    `json:"prev_status"`
	NextStatus string    `json:"next_status"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

type RescaleListResponse struct {
	Items []RescaleResultItem `json:"items"`
	Total int                 `json:"total"`
}

type RuleConfigItem struct {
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

type RuleListResponse struct {
	Items []RuleConfigItem `json:"items"`
	Total int              `json:"total"`
}

type AnomalyRecordItem struct {
	ID               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ResponsiblePerson string   `json:"responsible_person"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ExceptionListResponse struct {
	Items []AnomalyRecordItem `json:"items"`
	Total int                  `json:"total"`
}

type AuditLogItem struct {
	ID         int       `json:"id"`
	EntityType string    `json:"entity_type"`
	EntityID   int       `json:"entity_id"`
	Action     string    `json:"action"`
	PrevStatus string    `json:"prev_status"`
	NextStatus string    `json:"next_status"`
	Operator   string    `json:"operator"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

type AuditLogListResponse struct {
	Items []AuditLogItem `json:"items"`
	Total int            `json:"total"`
}

type StatusTransitionRequest struct {
	NextStatus string `json:"next_status"`
	Operator   string `json:"operator"`
	Reason     string `json:"reason"`
}

type BatchReviewRequest struct {
	IDs      []int  `json:"ids"`
	Action   string `json:"action"`
	Operator string `json:"operator"`
	Reason   string `json:"reason"`
}

type BatchReviewResponse struct {
	SuccessCount int      `json:"success_count"`
	FailedIDs    []int    `json:"failed_ids"`
	Errors       []string `json:"errors"`
}

type ImportPreviewRequest struct {
	BatchNo      string           `json:"batch_no"`
	ImportSource string           `json:"import_source"`
	Rows         []ImportRow      `json:"rows"`
}

type ImportRow struct {
	LineNumber int    `json:"line_number"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Threshold  float64 `json:"threshold"`
}

type ImportPreviewResponse struct {
	BatchNo      string            `json:"batch_no"`
	TotalRows    int               `json:"total_rows"`
	ValidRows    int               `json:"valid_rows"`
	InvalidRows  int               `json:"invalid_rows"`
	Errors       []ImportRowError  `json:"errors"`
}

type ImportRowError struct {
	LineNumber int    `json:"line_number"`
	Code       string `json:"code"`
	Field      string `json:"field"`
	Message    string `json:"message"`
}

type ImportCommitRequest struct {
	BatchNo string `json:"batch_no"`
}

type ImportCommitResponse struct {
	BatchNo      string `json:"batch_no"`
	SuccessCount int    `json:"success_count"`
	ErrorCount   int    `json:"error_count"`
}

type RiskScoreRequest struct {
	BarcodeID          int     `json:"barcode_id"`
	ReceiptAnomalyRate float64 `json:"receipt_anomaly_rate"`
	RescaleDiff        float64 `json:"rescale_diff"`
	LossAmount         float64 `json:"loss_amount"`
	AnomalySeverity    string  `json:"anomaly_severity"`
	HistoricalFreq     int     `json:"historical_freq"`
	ProcessingDeadline string  `json:"processing_deadline"`
	EvidenceCompleteness float64 `json:"evidence_completeness"`
}

type RiskScoreResponse struct {
	BarcodeID      int              `json:"barcode_id"`
	TotalScore     float64          `json:"total_score"`
	Priority       string           `json:"priority"`
	ScoreBreakdown []ScoreComponent `json:"score_breakdown"`
	Recommendation string           `json:"recommendation"`
}

type ScoreComponent struct {
	Factor      string  `json:"factor"`
	Weight      float64 `json:"weight"`
	RawValue    float64 `json:"raw_value"`
	Normalized  float64 `json:"normalized"`
	Contribution float64 `json:"contribution"`
}

type MetricsSummary struct {
	TotalBarcodes      int                `json:"total_barcodes"`
	ActiveAnomalies    int                `json:"active_anomalies"`
	PendingReview      int                `json:"pending_review"`
	ResolvedToday      int                `json:"resolved_today"`
	AnomalyRate        float64            `json:"anomaly_rate"`
	AvgRescaleDiff     float64            `json:"avg_rescale_diff"`
	TotalLoss          float64            `json:"total_loss"`
	SeverityBreakdown  map[string]int     `json:"severity_breakdown"`
	TrendData          []TrendPoint       `json:"trend_data"`
}

type TrendPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type SeedResponse struct {
	Message string `json:"message"`
	Counts  map[string]int `json:"counts"`
}
