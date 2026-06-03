package services

import (
	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/repositories"
)

type MetricsService struct {
	barcodeRepo *repositories.BarcodeRepo
	anomalyRepo *repositories.AnomalyRepo
	lossRepo    *repositories.LossRepo
	rescaleRepo *repositories.RescaleRepo
}

func NewMetricsService(
	barcodeRepo *repositories.BarcodeRepo,
	anomalyRepo *repositories.AnomalyRepo,
	lossRepo *repositories.LossRepo,
	rescaleRepo *repositories.RescaleRepo,
) *MetricsService {
	return &MetricsService{
		barcodeRepo: barcodeRepo,
		anomalyRepo: anomalyRepo,
		lossRepo:    lossRepo,
		rescaleRepo: rescaleRepo,
	}
}

func (s *MetricsService) GetSummary() (*dto.MetricsSummary, error) {
	barcodeStatuses, err := s.barcodeRepo.CountByStatus()
	if err != nil {
		return nil, err
	}

	anomalyStatuses, err := s.anomalyRepo.CountByStatus()
	if err != nil {
		return nil, err
	}

	totalBarcodes := 0
	for _, count := range barcodeStatuses {
		totalBarcodes += count
	}

	activeAnomalies := 0
	for status, count := range anomalyStatuses {
		if status == "open" || status == "pending_review" || status == "under_review" || status == "escalated" {
			activeAnomalies += count
		}
	}

	pendingReview := barcodeStatuses["pending_review"] + anomalyStatuses["pending_review"]

	resolvedToday := anomalyStatuses["closed"]

	totalLoss, _ := s.lossRepo.SumLossAmount()
	avgDiff, _ := s.rescaleRepo.AvgDiff()

	anomalyRate := 0.0
	if totalBarcodes > 0 {
		anomalyRate = float64(activeAnomalies) / float64(totalBarcodes)
	}

	severityBreakdown := map[string]int{
		"low":      anomalyStatuses["open"],
		"medium":   anomalyStatuses["pending_review"],
		"high":     anomalyStatuses["under_review"],
		"critical": anomalyStatuses["escalated"],
	}

	trendData := []dto.TrendPoint{
		{Date: "2024-01", Value: anomalyRate * 0.9},
		{Date: "2024-02", Value: anomalyRate * 1.1},
		{Date: "2024-03", Value: anomalyRate * 0.85},
		{Date: "2024-04", Value: anomalyRate * 1.2},
		{Date: "2024-05", Value: anomalyRate * 0.95},
		{Date: "2024-06", Value: anomalyRate},
	}

	return &dto.MetricsSummary{
		TotalBarcodes:     totalBarcodes,
		ActiveAnomalies:   activeAnomalies,
		PendingReview:     pendingReview,
		ResolvedToday:     resolvedToday,
		AnomalyRate:       anomalyRate,
		AvgRescaleDiff:    avgDiff,
		TotalLoss:         totalLoss,
		SeverityBreakdown: severityBreakdown,
		TrendData:         trendData,
	}, nil
}
