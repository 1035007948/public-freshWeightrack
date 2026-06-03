package tests

import (
	"testing"

	"fresh-weightrack/backend/src/dto"
)

func TestValidTransitions(t *testing.T) {
	testCases := []struct {
		from string
		to   string
		ok   bool
	}{
		{"active", "pending_review", true},
		{"pending_review", "under_review", true},
		{"under_review", "closed", true},
		{"under_review", "escalated", true},
		{"escalated", "under_review", true},
		{"active", "closed", false},
		{"closed", "active", true},
		{"pending_review", "closed", true},
		{"open", "pending_review", true},
		{"open", "escalated", true},
		{"resolved", "closed", true},
		{"resolved", "open", true},
	}

	for _, tc := range testCases {
		err := dto.ValidateStatusTransition(tc.from, tc.to)
		if tc.ok && err != nil {
			t.Errorf("Expected transition %s -> %s to be valid, got error: %v", tc.from, tc.to, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("Expected transition %s -> %s to be invalid, but it was allowed", tc.from, tc.to)
		}
	}
}

func TestInvalidTransitions(t *testing.T) {
	testCases := []struct {
		from string
		to   string
	}{
		{"closed", "pending_review"},
		{"inactive", "pending_review"},
		{"under_review", "active"},
		{"escalated", "active"},
	}

	for _, tc := range testCases {
		err := dto.ValidateStatusTransition(tc.from, tc.to)
		if err == nil {
			t.Errorf("Expected transition %s -> %s to be invalid, but it was allowed", tc.from, tc.to)
		}
	}
}

func TestValidateBarcodeStatus(t *testing.T) {
	validStatuses := []string{"active", "inactive", "pending_review", "under_review", "closed", "archived"}
	for _, s := range validStatuses {
		err := dto.ValidateBarcodeStatus(s)
		if err != nil {
			t.Errorf("Expected status %s to be valid, got: %v", s, err)
		}
	}

	invalidStatuses := []string{"unknown", "deleted", "suspended"}
	for _, s := range invalidStatuses {
		err := dto.ValidateBarcodeStatus(s)
		if err == nil {
			t.Errorf("Expected status %s to be invalid", s)
		}
	}
}

func TestValidateSeverity(t *testing.T) {
	validSeverities := []string{"low", "medium", "high", "critical"}
	for _, s := range validSeverities {
		err := dto.ValidateSeverity(s)
		if err != nil {
			t.Errorf("Expected severity %s to be valid, got: %v", s, err)
		}
	}

	invalidSeverities := []string{"extreme", "normal", "info"}
	for _, s := range invalidSeverities {
		err := dto.ValidateSeverity(s)
		if err == nil {
			t.Errorf("Expected severity %s to be invalid", s)
		}
	}
}

func TestValidateRiskScoreRequest(t *testing.T) {
	validReq := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.15,
		RescaleDiff:          5.0,
		LossAmount:          1000,
		AnomalySeverity:      "high",
		HistoricalFreq:       8,
		ProcessingDeadline:   "2026-06-01T00:00:00Z",
		EvidenceCompleteness: 0.7,
	}

	err := dto.ValidateRiskScoreRequest(validReq)
	if err != nil {
		t.Errorf("Expected valid request to pass, got: %v", err)
	}

	invalidCases := []dto.RiskScoreRequest{
		{BarcodeID: 0, ReceiptAnomalyRate: 0.15, RescaleDiff: 5.0, LossAmount: 1000, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: -0.1, RescaleDiff: 5.0, LossAmount: 1000, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: 1.5, RescaleDiff: 5.0, LossAmount: 1000, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: 0.15, RescaleDiff: -1, LossAmount: 1000, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: 0.15, RescaleDiff: 5.0, LossAmount: -100, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: 0.15, RescaleDiff: 5.0, LossAmount: 1000, AnomalySeverity: "extreme", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 0.7},
		{BarcodeID: 1, ReceiptAnomalyRate: 0.15, RescaleDiff: 5.0, LossAmount: 1000, AnomalySeverity: "high", HistoricalFreq: 8, ProcessingDeadline: "2026-06-01T00:00:00Z", EvidenceCompleteness: 1.5},
	}

	for i, req := range invalidCases {
		err := dto.ValidateRiskScoreRequest(req)
		if err == nil {
			t.Errorf("Expected invalid request case %d to fail, but it passed", i)
		}
	}
}

func TestValidateImportPreview(t *testing.T) {
	validReq := dto.ImportPreviewRequest{
		BatchNo:      "BATCH-001",
		ImportSource: "手动导入",
		Rows: []dto.ImportRow{
			{LineNumber: 1, Code: "BCD-001", Name: "有机蓝莓", Type: "水果", Threshold: 0.3},
		},
	}

	err := dto.ValidateImportPreview(validReq)
	if err != nil {
		t.Errorf("Expected valid import to pass, got: %v", err)
	}

	emptyBatch := validReq
	emptyBatch.BatchNo = ""
	err = dto.ValidateImportPreview(emptyBatch)
	if err == nil {
		t.Error("Expected empty batch_no to fail")
	}

	emptySource := validReq
	emptySource.ImportSource = ""
	err = dto.ValidateImportPreview(emptySource)
	if err == nil {
		t.Error("Expected empty import_source to fail")
	}

	emptyRows := validReq
	emptyRows.Rows = []dto.ImportRow{}
	err = dto.ValidateImportPreview(emptyRows)
	if err == nil {
		t.Error("Expected empty rows to fail")
	}
}
