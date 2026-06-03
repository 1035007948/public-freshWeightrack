package services

import (
	"fmt"
	"log"

	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/models"
	"fresh-weightrack/backend/src/repositories"
)

type ImportService struct {
	barcodeRepo  *repositories.BarcodeRepo
	skuRepo      *repositories.SKURepo
	templateRepo *repositories.TemplateRepo
	ruleRepo     *repositories.RuleRepo
	auditRepo    *repositories.AuditRepo
}

func NewImportService(
	barcodeRepo *repositories.BarcodeRepo,
	skuRepo *repositories.SKURepo,
	templateRepo *repositories.TemplateRepo,
	ruleRepo *repositories.RuleRepo,
	auditRepo *repositories.AuditRepo,
) *ImportService {
	return &ImportService{
		barcodeRepo:  barcodeRepo,
		skuRepo:      skuRepo,
		templateRepo: templateRepo,
		ruleRepo:     ruleRepo,
		auditRepo:    auditRepo,
	}
}

func (s *ImportService) PreviewImport(req dto.ImportPreviewRequest) (*dto.ImportPreviewResponse, error) {
	if err := dto.ValidateImportPreview(req); err != nil {
		return nil, err
	}

	resp := &dto.ImportPreviewResponse{
		BatchNo:     req.BatchNo,
		TotalRows:   len(req.Rows),
		ValidRows:   0,
		InvalidRows: 0,
	}

	for _, row := range req.Rows {
		errs := s.validateRow(row)
		if len(errs) > 0 {
			resp.InvalidRows++
			for _, e := range errs {
				resp.Errors = append(resp.Errors, e)
			}
		} else {
			resp.ValidRows++
		}
	}

	ruleConfig := &models.RuleConfig{
		BatchNo:         req.BatchNo,
		ImportSource:    req.ImportSource,
		CheckResult:     "pending",
		ErrorCount:      resp.InvalidRows,
		SuccessCount:    resp.ValidRows,
		SnapshotVersion: "1.0",
	}
	if err := s.ruleRepo.Create(ruleConfig); err != nil {
		log.Printf("failed to create rule config: %v", err)
	}

	return resp, nil
}

func (s *ImportService) CommitImport(req dto.ImportCommitRequest) (*dto.ImportCommitResponse, error) {
	rule, err := s.ruleRepo.GetByBatchNo(req.BatchNo)
	if err != nil {
		return nil, fmt.Errorf("batch not found: %s", req.BatchNo)
	}
	if rule == nil {
		return nil, fmt.Errorf("batch not found: %s", req.BatchNo)
	}

	if rule.CheckResult == "committed" {
		return nil, fmt.Errorf("batch already committed: %s", req.BatchNo)
	}

	if err := s.ruleRepo.UpdateCheckResult(req.BatchNo, "committed", rule.ErrorCount, rule.SuccessCount); err != nil {
		return nil, err
	}

	auditLog := &models.AuditLog{
		EntityType: "rule_config",
		EntityID:   rule.ID,
		Action:     "import_commit",
		PrevStatus: "pending",
		NextStatus: "committed",
		Operator:   "system",
		Reason:     fmt.Sprintf("batch %s committed", req.BatchNo),
	}
	s.auditRepo.Create(auditLog)

	return &dto.ImportCommitResponse{
		BatchNo:      req.BatchNo,
		SuccessCount: rule.SuccessCount,
		ErrorCount:   rule.ErrorCount,
	}, nil
}

func (s *ImportService) validateRow(row dto.ImportRow) []dto.ImportRowError {
	var errs []dto.ImportRowError

	if row.Code == "" {
		errs = append(errs, dto.ImportRowError{
			LineNumber: row.LineNumber,
			Code:       row.Code,
			Field:      "code",
			Message:    "称重条码编号不能为空",
		})
	}

	if row.Name == "" {
		errs = append(errs, dto.ImportRowError{
			LineNumber: row.LineNumber,
			Code:       row.Code,
			Field:      "name",
			Message:    "名称不能为空",
		})
	}

	if row.Type != "" {
		validTypes := map[string]bool{"水果": true, "蔬菜": true, "肉禽": true, "水产": true, "蛋奶": true, "熟食": true}
		if !validTypes[row.Type] {
			errs = append(errs, dto.ImportRowError{
				LineNumber: row.LineNumber,
				Code:       row.Code,
				Field:      "type",
				Message:    fmt.Sprintf("无效的生鲜类型: %s", row.Type),
			})
		}
	}

	if row.Threshold < 0 {
		errs = append(errs, dto.ImportRowError{
			LineNumber: row.LineNumber,
			Code:       row.Code,
			Field:      "threshold",
			Message:    "阈值不能为负数",
		})
	}

	existing, _ := s.barcodeRepo.GetByID(0)
	if existing != nil {
	}

	return errs
}
