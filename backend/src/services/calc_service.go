package services

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"fresh-weightrack/backend/src/dto"
)

type WeightsConfig struct {
	ReceiptAnomalyRate  float64 `json:"receipt_anomaly_rate"`
	RescaleDiff         float64 `json:"rescale_diff"`
	LossAmount          float64 `json:"loss_amount"`
	AnomalySeverity     float64 `json:"anomaly_severity"`
	HistoricalFreq      float64 `json:"historical_freq"`
	ProcessingDeadline  float64 `json:"processing_deadline"`
	EvidenceCompleteness float64 `json:"evidence_completeness"`
}

var DefaultWeights = WeightsConfig{
	ReceiptAnomalyRate:  0.20,
	RescaleDiff:         0.15,
	LossAmount:          0.20,
	AnomalySeverity:     0.15,
	HistoricalFreq:      0.10,
	ProcessingDeadline:  0.10,
	EvidenceCompleteness: 0.10,
}

type CalcService struct{}

func NewCalcService() *CalcService {
	return &CalcService{}
}

func (s *CalcService) CalculateRiskScore(req dto.RiskScoreRequest, weightsJSON string) (*dto.RiskScoreResponse, error) {
	weights := DefaultWeights
	if weightsJSON != "" {
		if err := json.Unmarshal([]byte(weightsJSON), &weights); err != nil {
			return nil, fmt.Errorf("invalid weights config: %w", err)
		}
	}

	if err := dto.ValidateRiskScoreRequest(req); err != nil {
		return nil, err
	}

	totalWeight := weights.ReceiptAnomalyRate + weights.RescaleDiff + weights.LossAmount +
		weights.AnomalySeverity + weights.HistoricalFreq + weights.ProcessingDeadline +
		weights.EvidenceCompleteness
	if totalWeight <= 0 {
		return nil, fmt.Errorf("total weight must be positive, got %f", totalWeight)
	}

	severityScore := severityToScore(req.AnomalySeverity)
	deadlineScore := deadlineToScore(req.ProcessingDeadline)

	breakdown := []dto.ScoreComponent{
		{
			Factor:      "receipt_anomaly_rate",
			Weight:      weights.ReceiptAnomalyRate / totalWeight,
			RawValue:    req.ReceiptAnomalyRate,
			Normalized:  req.ReceiptAnomalyRate,
			Contribution: (weights.ReceiptAnomalyRate / totalWeight) * req.ReceiptAnomalyRate,
		},
		{
			Factor:      "rescale_diff",
			Weight:      weights.RescaleDiff / totalWeight,
			RawValue:    req.RescaleDiff,
			Normalized:  normalizeValue(req.RescaleDiff, 0, 100),
			Contribution: (weights.RescaleDiff / totalWeight) * normalizeValue(req.RescaleDiff, 0, 100),
		},
		{
			Factor:      "loss_amount",
			Weight:      weights.LossAmount / totalWeight,
			RawValue:    req.LossAmount,
			Normalized:  normalizeValue(req.LossAmount, 0, 10000),
			Contribution: (weights.LossAmount / totalWeight) * normalizeValue(req.LossAmount, 0, 10000),
		},
		{
			Factor:      "anomaly_severity",
			Weight:      weights.AnomalySeverity / totalWeight,
			RawValue:    severityScore,
			Normalized:  severityScore,
			Contribution: (weights.AnomalySeverity / totalWeight) * severityScore,
		},
		{
			Factor:      "historical_freq",
			Weight:      weights.HistoricalFreq / totalWeight,
			RawValue:    float64(req.HistoricalFreq),
			Normalized:  normalizeValue(float64(req.HistoricalFreq), 0, 30),
			Contribution: (weights.HistoricalFreq / totalWeight) * normalizeValue(float64(req.HistoricalFreq), 0, 30),
		},
		{
			Factor:      "processing_deadline",
			Weight:      weights.ProcessingDeadline / totalWeight,
			RawValue:    deadlineScore,
			Normalized:  deadlineScore,
			Contribution: (weights.ProcessingDeadline / totalWeight) * deadlineScore,
		},
		{
			Factor:      "evidence_completeness",
			Weight:      weights.EvidenceCompleteness / totalWeight,
			RawValue:    req.EvidenceCompleteness,
			Normalized:  1.0 - req.EvidenceCompleteness,
			Contribution: (weights.EvidenceCompleteness / totalWeight) * (1.0 - req.EvidenceCompleteness),
		},
	}

	totalScore := 0.0
	for _, c := range breakdown {
		totalScore += c.Contribution
	}
	totalScore = math.Round(totalScore*100) / 100

	priority := scoreToPriority(totalScore)
	recommendation := generateRecommendation(totalScore, req)

	return &dto.RiskScoreResponse{
		BarcodeID:      req.BarcodeID,
		TotalScore:     totalScore,
		Priority:       priority,
		ScoreBreakdown: breakdown,
		Recommendation: recommendation,
	}, nil
}

func (s *CalcService) CalculateAnomalyRate(receiptRate, rescaleDiff, lossAmount, severity float64, historicalFreq int, weightsJSON string) float64 {
	weights := DefaultWeights
	if weightsJSON != "" {
		json.Unmarshal([]byte(weightsJSON), &weights)
	}

	severityScore := severityToScoreByValue(severity)
	histNorm := normalizeValue(float64(historicalFreq), 0, 30)

	rate := weights.ReceiptAnomalyRate*receiptRate +
		weights.RescaleDiff*normalizeValue(rescaleDiff, 0, 100) +
		weights.LossAmount*normalizeValue(lossAmount, 0, 10000) +
		weights.AnomalySeverity*severityScore +
		weights.HistoricalFreq*histNorm

	return math.Round(rate*1000) / 1000
}

func severityToScore(severity string) float64 {
	switch severity {
	case "critical":
		return 1.0
	case "high":
		return 0.75
	case "medium":
		return 0.5
	case "low":
		return 0.25
	default:
		return 0.5
	}
}

func severityToScoreByValue(severity float64) float64 {
	if severity >= 0.75 {
		return 1.0
	} else if severity >= 0.5 {
		return 0.75
	} else if severity >= 0.25 {
		return 0.5
	}
	return 0.25
}

func deadlineToScore(deadline string) float64 {
	if deadline == "" {
		return 0.5
	}
	t, err := time.Parse(time.RFC3339, deadline)
	if err != nil {
		return 0.5
	}
	hours := time.Until(t).Hours()
	if hours < 0 {
		return 1.0
	} else if hours < 24 {
		return 0.9
	} else if hours < 72 {
		return 0.7
	} else if hours < 168 {
		return 0.4
	}
	return 0.2
}

func normalizeValue(value, min, max float64) float64 {
	if max <= min {
		return 0
	}
	normalized := (value - min) / (max - min)
	if normalized < 0 {
		return 0
	}
	if normalized > 1 {
		return 1
	}
	return normalized
}

func scoreToPriority(score float64) string {
	if score >= 0.8 {
		return "critical"
	} else if score >= 0.6 {
		return "high"
	} else if score >= 0.4 {
		return "medium"
	}
	return "low"
}

func generateRecommendation(score float64, req dto.RiskScoreRequest) string {
	if score >= 0.8 {
		return fmt.Sprintf("称重条码%d风险极高(%.2f分)，建议立即安排门店整改，优先处理异常小票率%.1f%%和损耗金额%.0f元", req.BarcodeID, score, req.ReceiptAnomalyRate*100, req.LossAmount)
	} else if score >= 0.6 {
		return fmt.Sprintf("称重条码%d风险较高(%.2f分)，建议48小时内完成复核，关注复秤差异%.1f和证据完整度%.0f%%", req.BarcodeID, score, req.RescaleDiff, req.EvidenceCompleteness*100)
	} else if score >= 0.4 {
		return fmt.Sprintf("称重条码%d风险中等(%.2f分)，建议一周内完成常规复核", req.BarcodeID, score)
	}
	return fmt.Sprintf("称重条码%d风险较低(%.2f分)，可按常规流程处理", req.BarcodeID, score)
}
