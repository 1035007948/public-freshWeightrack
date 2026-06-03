package services

import (
	"fmt"
	"log"

	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/models"
	"fresh-weightrack/backend/src/repositories"
)

type BarcodeService struct {
	barcodeRepo  *repositories.BarcodeRepo
	skuRepo      *repositories.SKURepo
	priceRepo    *repositories.PricePeriodRepo
	rescaleRepo  *repositories.RescaleRepo
	auditRepo    *repositories.AuditRepo
	anomalyRepo  *repositories.AnomalyRepo
	templateRepo *repositories.TemplateRepo
	evidenceRepo *repositories.EvidenceRepo
}

func NewBarcodeService(
	barcodeRepo *repositories.BarcodeRepo,
	skuRepo *repositories.SKURepo,
	priceRepo *repositories.PricePeriodRepo,
	rescaleRepo *repositories.RescaleRepo,
	auditRepo *repositories.AuditRepo,
	anomalyRepo *repositories.AnomalyRepo,
	templateRepo *repositories.TemplateRepo,
	evidenceRepo *repositories.EvidenceRepo,
) *BarcodeService {
	return &BarcodeService{
		barcodeRepo:  barcodeRepo,
		skuRepo:      skuRepo,
		priceRepo:    priceRepo,
		rescaleRepo:  rescaleRepo,
		auditRepo:    auditRepo,
		anomalyRepo:  anomalyRepo,
		templateRepo: templateRepo,
		evidenceRepo: evidenceRepo,
	}
}

func (s *BarcodeService) ListBarcodes(req dto.ListRequest) (*dto.BarcodeListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	items, total, err := s.barcodeRepo.List(req.Status, req.Keyword, req.SortBy, req.SortDir, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	result := &dto.BarcodeListResponse{
		Total: total,
		Page:  req.Page,
		Size:  req.PageSize,
	}
	for _, item := range items {
		result.Items = append(result.Items, dto.BarcodeItem{
			ID:               item.ID,
			Code:             item.Code,
			Name:             item.Name,
			ResponsiblePerson: item.ResponsiblePerson,
			Status:           item.Status,
			CreatedAt:        item.CreatedAt,
			UpdatedAt:        item.UpdatedAt,
		})
	}
	return result, nil
}

func (s *BarcodeService) GetBarcodeDetail(id int) (*dto.BarcodeDetail, error) {
	barcode, err := s.barcodeRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if barcode == nil {
		return nil, fmt.Errorf("barcode not found: %d", id)
	}

	skus, _ := s.skuRepo.GetByBarcodeID(id)
	periods, _ := s.priceRepo.GetByBarcodeID(id)
	rescales, _ := s.rescaleRepo.GetByBarcodeID(id)

	detail := &dto.BarcodeDetail{
		ID:               barcode.ID,
		Code:             barcode.Code,
		Name:             barcode.Name,
		ResponsiblePerson: barcode.ResponsiblePerson,
		Status:           barcode.Status,
		CreatedAt:        barcode.CreatedAt,
		UpdatedAt:        barcode.UpdatedAt,
	}

	for _, sku := range skus {
		detail.SKUs = append(detail.SKUs, dto.SKUItem{
			ID: sku.ID, BarcodeID: sku.BarcodeID, Code: sku.Code,
			Type: sku.Type, Batch: sku.Batch, Priority: sku.Priority,
			Remark: sku.Remark, Status: sku.Status,
		})
	}
	for _, p := range periods {
		detail.PricePeriods = append(detail.PricePeriods, dto.PricePeriodItem{
			ID: p.ID, BarcodeID: p.BarcodeID, AnomalyType: p.AnomalyType,
			Severity: p.Severity, HitReason: p.HitReason, Handler: p.Handler,
			Deadline: p.Deadline, ClosedAt: p.ClosedAt, Status: p.Status,
		})
	}
	for _, r := range rescales {
		detail.RescaleResults = append(detail.RescaleResults, dto.RescaleResultItem{
			ID: r.ID, BarcodeID: r.BarcodeID, Operator: r.Operator,
			Action: r.Action, PrevStatus: r.PrevStatus, NextStatus: r.NextStatus,
			Reason: r.Reason, CreatedAt: r.CreatedAt,
		})
	}
	return detail, nil
}

func (s *BarcodeService) TransitionStatus(id int, req dto.StatusTransitionRequest) error {
	barcode, err := s.barcodeRepo.GetByID(id)
	if err != nil {
		return err
	}
	if barcode == nil {
		return fmt.Errorf("barcode not found: %d", id)
	}

	if err := dto.ValidateStatusTransition(barcode.Status, req.NextStatus); err != nil {
		return err
	}

	if err := s.barcodeRepo.UpdateStatus(id, req.NextStatus); err != nil {
		return err
	}

	auditLog := &models.AuditLog{
		EntityType: "weighing_barcode",
		EntityID:   id,
		Action:     "status_transition",
		PrevStatus: barcode.Status,
		NextStatus: req.NextStatus,
		Operator:   req.Operator,
		Reason:     req.Reason,
	}
	if err := s.auditRepo.Create(auditLog); err != nil {
		log.Printf("failed to create audit log: %v", err)
	}

	rescaleResult := &models.RescaleResult{
		BarcodeID:  id,
		Operator:   req.Operator,
		Action:     "status_transition",
		PrevStatus: barcode.Status,
		NextStatus: req.NextStatus,
		Reason:     req.Reason,
	}
	if err := s.rescaleRepo.Create(rescaleResult); err != nil {
		log.Printf("failed to create rescale result: %v", err)
	}

	return nil
}

func (s *BarcodeService) BatchReview(req dto.BatchReviewRequest) (*dto.BatchReviewResponse, error) {
	result := &dto.BatchReviewResponse{}
	for _, id := range req.IDs {
		barcode, err := s.barcodeRepo.GetByID(id)
		if err != nil || barcode == nil {
			result.FailedIDs = append(result.FailedIDs, id)
			result.Errors = append(result.Errors, fmt.Sprintf("barcode %d not found", id))
			continue
		}

		if err := dto.ValidateStatusTransition(barcode.Status, "under_review"); err != nil {
			result.FailedIDs = append(result.FailedIDs, id)
			result.Errors = append(result.Errors, fmt.Sprintf("barcode %d: %v", id, err))
			continue
		}

		if err := s.barcodeRepo.UpdateStatus(id, "under_review"); err != nil {
			result.FailedIDs = append(result.FailedIDs, id)
			result.Errors = append(result.Errors, fmt.Sprintf("barcode %d update failed", id))
			continue
		}

		auditLog := &models.AuditLog{
			EntityType: "weighing_barcode",
			EntityID:   id,
			Action:     "batch_review",
			PrevStatus: barcode.Status,
			NextStatus: "under_review",
			Operator:   req.Operator,
			Reason:     req.Reason,
		}
		s.auditRepo.Create(auditLog)

		rescaleResult := &models.RescaleResult{
			BarcodeID:  id,
			Operator:   req.Operator,
			Action:     "batch_review",
			PrevStatus: barcode.Status,
			NextStatus: "under_review",
			Reason:     req.Reason,
		}
		s.rescaleRepo.Create(rescaleResult)

		result.SuccessCount++
	}
	return result, nil
}

func (s *BarcodeService) CheckEvidenceCompleteness(barcodeID int) (float64, error) {
	barcode, err := s.barcodeRepo.GetByID(barcodeID)
	if err != nil || barcode == nil {
		return 0, fmt.Errorf("barcode not found")
	}

	skus, _ := s.skuRepo.GetByBarcodeID(barcodeID)
	periods, _ := s.priceRepo.GetByBarcodeID(barcodeID)

	completeness := 0.0
	if len(skus) > 0 {
		completeness += 0.33
	}
	if len(periods) > 0 {
		completeness += 0.33
	}

	templates, _ := s.templateRepo.List("")
	if len(templates) > 0 {
		completeness += 0.34
	}

	return completeness, nil
}
