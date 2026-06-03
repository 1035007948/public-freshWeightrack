package dto

import (
	"errors"
	"fmt"
)

var ValidBarcodeStatuses = []string{"active", "inactive", "pending_review", "under_review", "closed", "archived"}
var ValidAnomalyStatuses = []string{"open", "pending_review", "under_review", "resolved", "closed", "escalated"}
var ValidSeverities = []string{"low", "medium", "high", "critical"}
var ValidSKUStatuses = []string{"active", "inactive", "discontinued"}
var ValidCheckResults = []string{"pending", "passed", "failed", "partial"}

var ValidTransitions = map[string][]string{
	"active":         {"inactive", "pending_review"},
	"inactive":       {"active"},
	"pending_review": {"under_review", "active", "closed"},
	"under_review":   {"pending_review", "closed", "escalated"},
	"closed":         {"active"},
	"escalated":      {"under_review", "closed"},
	"open":           {"pending_review", "escalated"},
	"resolved":       {"closed", "open"},
}

func ValidateStatusTransition(current, next string) error {
	allowed, ok := ValidTransitions[current]
	if !ok {
		return fmt.Errorf("unknown current status: %s", current)
	}
	for _, s := range allowed {
		if s == next {
			return nil
		}
	}
	return fmt.Errorf("invalid transition from %s to %s", current, next)
}

func ValidateBarcodeStatus(status string) error {
	return validateInList(status, ValidBarcodeStatuses, "barcode status")
}

func ValidateAnomalyStatus(status string) error {
	return validateInList(status, ValidAnomalyStatuses, "anomaly status")
}

func ValidateSeverity(severity string) error {
	return validateInList(severity, ValidSeverities, "severity")
}

func ValidateImportPreview(req ImportPreviewRequest) error {
	if req.BatchNo == "" {
		return errors.New("batch_no is required")
	}
	if req.ImportSource == "" {
		return errors.New("import_source is required")
	}
	if len(req.Rows) == 0 {
		return errors.New("rows cannot be empty")
	}
	return nil
}

func ValidateRiskScoreRequest(req RiskScoreRequest) error {
	if req.BarcodeID <= 0 {
		return errors.New("barcode_id must be positive")
	}
	if req.ReceiptAnomalyRate < 0 || req.ReceiptAnomalyRate > 1 {
		return errors.New("receipt_anomaly_rate must be between 0 and 1")
	}
	if req.RescaleDiff < 0 {
		return errors.New("rescale_diff must be non-negative")
	}
	if req.LossAmount < 0 {
		return errors.New("loss_amount must be non-negative")
	}
	if req.EvidenceCompleteness < 0 || req.EvidenceCompleteness > 1 {
		return errors.New("evidence_completeness must be between 0 and 1")
	}
	return validateInList(req.AnomalySeverity, ValidSeverities, "anomaly_severity")
}

func validateInList(val string, list []string, name string) error {
	for _, v := range list {
		if v == val {
			return nil
		}
	}
	return fmt.Errorf("invalid %s: %s, must be one of %v", name, val, list)
}
