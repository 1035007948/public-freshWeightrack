package tests

import (
	"testing"

	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/services"
)

func TestCalculateRiskScore_AllFactors(t *testing.T) {
	svc := services.NewCalcService()

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.25,
		RescaleDiff:          8.5,
		LossAmount:          2000,
		AnomalySeverity:      "high",
		HistoricalFreq:       12,
		ProcessingDeadline:   "2026-06-01T00:00:00Z",
		EvidenceCompleteness: 0.8,
	}

	resp, err := svc.CalculateRiskScore(req, "")
	if err != nil {
		t.Fatalf("CalculateRiskScore failed: %v", err)
	}

	if resp.TotalScore < 0 || resp.TotalScore > 100 {
		t.Errorf("TotalScore should be between 0 and 100, got %f", resp.TotalScore)
	}

	if resp.Priority == "" {
		t.Error("Priority should not be empty")
	}

	if len(resp.ScoreBreakdown) != 7 {
		t.Errorf("Expected 7 score breakdown items, got %d", len(resp.ScoreBreakdown))
	}

	totalContribution := 0.0
	for _, comp := range resp.ScoreBreakdown {
		if comp.Factor == "" {
			t.Error("Factor should not be empty")
		}
		if comp.Weight <= 0 {
			t.Errorf("Weight should be positive for factor %s", comp.Factor)
		}
		if comp.Contribution < 0 {
			t.Errorf("Contribution should not be negative for factor %s", comp.Factor)
		}
		totalContribution += comp.Contribution
	}

	if resp.TotalScore > 0 && totalContribution == 0 {
		t.Error("Total contribution should not be zero when TotalScore > 0")
	}
}

func TestCalculateRiskScore_SeverityMapping(t *testing.T) {
	svc := services.NewCalcService()

	testCases := []struct {
		severity    string
		expectedMin float64
	}{
		{"low", 0},
		{"medium", 0},
		{"high", 0},
		{"critical", 0},
	}

	for _, tc := range testCases {
		req := dto.RiskScoreRequest{
			BarcodeID:            1,
			ReceiptAnomalyRate:   0.15,
			RescaleDiff:          5.0,
			LossAmount:          1000,
			AnomalySeverity:      tc.severity,
			HistoricalFreq:       5,
			ProcessingDeadline:   "2026-06-01T00:00:00Z",
			EvidenceCompleteness: 0.5,
		}

		resp, err := svc.CalculateRiskScore(req, "")
		if err != nil {
			t.Fatalf("CalculateRiskScore failed for severity %s: %v", tc.severity, err)
		}

		if resp.TotalScore < tc.expectedMin {
			t.Errorf("For severity %s, TotalScore %f is below expected minimum %f", tc.severity, resp.TotalScore, tc.expectedMin)
		}
	}
}

func TestCalculateRiskScore_PriorityAssignment(t *testing.T) {
	svc := services.NewCalcService()

	validPriorities := map[string]bool{"low": true, "medium": true, "high": true, "critical": true}

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.5,
		RescaleDiff:          15.0,
		LossAmount:          5000,
		AnomalySeverity:      "critical",
		HistoricalFreq:       20,
		ProcessingDeadline:   "2026-05-26T00:00:00Z",
		EvidenceCompleteness: 0.3,
	}

	resp, err := svc.CalculateRiskScore(req, "")
	if err != nil {
		t.Fatalf("CalculateRiskScore failed: %v", err)
	}

	if !validPriorities[resp.Priority] {
		t.Errorf("Invalid priority: %s", resp.Priority)
	}
}

func TestCalculateRiskScore_Recommendation(t *testing.T) {
	svc := services.NewCalcService()

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.5,
		RescaleDiff:          15.0,
		LossAmount:          5000,
		AnomalySeverity:      "critical",
		HistoricalFreq:       20,
		ProcessingDeadline:   "2026-05-26T00:00:00Z",
		EvidenceCompleteness: 0.3,
	}

	resp, err := svc.CalculateRiskScore(req, "")
	if err != nil {
		t.Fatalf("CalculateRiskScore failed: %v", err)
	}

	if resp.Recommendation == "" {
		t.Error("Recommendation should not be empty")
	}
}

func TestCalculateRiskScore_DefaultWeights(t *testing.T) {
	svc := services.NewCalcService()

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.15,
		RescaleDiff:          5.0,
		LossAmount:          1000,
		AnomalySeverity:      "medium",
		HistoricalFreq:       5,
		ProcessingDeadline:   "2026-06-01T00:00:00Z",
		EvidenceCompleteness: 0.7,
	}

	resp, err := svc.CalculateRiskScore(req, "")
	if err != nil {
		t.Fatalf("CalculateRiskScore with default weights failed: %v", err)
	}

	if resp.TotalScore < 0 || resp.TotalScore > 100 {
		t.Errorf("TotalScore should be between 0 and 100 with default weights, got %f", resp.TotalScore)
	}
}

func TestCalculateRiskScore_CustomWeights(t *testing.T) {
	svc := services.NewCalcService()

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.15,
		RescaleDiff:          5.0,
		LossAmount:          1000,
		AnomalySeverity:      "medium",
		HistoricalFreq:       5,
		ProcessingDeadline:   "2026-06-01T00:00:00Z",
		EvidenceCompleteness: 0.7,
	}

	customWeights := `{"receipt_anomaly_rate":0.30,"rescale_diff":0.10,"loss_amount":0.25,"anomaly_severity":0.15,"historical_freq":0.10,"processing_deadline":0.05,"evidence_completeness":0.05}`

	resp, err := svc.CalculateRiskScore(req, customWeights)
	if err != nil {
		t.Fatalf("CalculateRiskScore with custom weights failed: %v", err)
	}

	if resp.TotalScore < 0 || resp.TotalScore > 100 {
		t.Errorf("TotalScore should be between 0 and 100 with custom weights, got %f", resp.TotalScore)
	}
}

func TestCalculateRiskScore_InvalidWeights(t *testing.T) {
	svc := services.NewCalcService()

	req := dto.RiskScoreRequest{
		BarcodeID:            1,
		ReceiptAnomalyRate:   0.15,
		RescaleDiff:          5.0,
		LossAmount:          1000,
		AnomalySeverity:      "medium",
		HistoricalFreq:       5,
		ProcessingDeadline:   "2026-06-01T00:00:00Z",
		EvidenceCompleteness: 0.7,
	}

	_, err := svc.CalculateRiskScore(req, "invalid json")
	if err == nil {
		t.Error("Expected error for invalid weights JSON")
	}
}
