package routes

import (
	"strconv"

	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/models"
	"fresh-weightrack/backend/src/repositories"
	"fresh-weightrack/backend/src/services"

	"github.com/gofiber/fiber/v2"
)

type RouteHandler struct {
	barcodeService *services.BarcodeService
	calcService    *services.CalcService
	importService  *services.ImportService
	metricsService *services.MetricsService
	stateMachine   *services.StateMachine

	barcodeRepo  *repositories.BarcodeRepo
	skuRepo      *repositories.SKURepo
	templateRepo *repositories.TemplateRepo
	priceRepo    *repositories.PricePeriodRepo
	anomalyRepo  *repositories.AnomalyRepo
	evidenceRepo *repositories.EvidenceRepo
	lossRepo     *repositories.LossRepo
	rescaleRepo  *repositories.RescaleRepo
	ruleRepo     *repositories.RuleRepo
	auditRepo    *repositories.AuditRepo
}

func NewRouteHandler(
	barcodeService *services.BarcodeService,
	calcService *services.CalcService,
	importService *services.ImportService,
	metricsService *services.MetricsService,
	stateMachine *services.StateMachine,
	barcodeRepo *repositories.BarcodeRepo,
	skuRepo *repositories.SKURepo,
	templateRepo *repositories.TemplateRepo,
	priceRepo *repositories.PricePeriodRepo,
	anomalyRepo *repositories.AnomalyRepo,
	evidenceRepo *repositories.EvidenceRepo,
	lossRepo *repositories.LossRepo,
	rescaleRepo *repositories.RescaleRepo,
	ruleRepo *repositories.RuleRepo,
	auditRepo *repositories.AuditRepo,
) *RouteHandler {
	return &RouteHandler{
		barcodeService: barcodeService,
		calcService:    calcService,
		importService:  importService,
		metricsService: metricsService,
		stateMachine:   stateMachine,
		barcodeRepo:    barcodeRepo,
		skuRepo:        skuRepo,
		templateRepo:   templateRepo,
		priceRepo:      priceRepo,
		anomalyRepo:    anomalyRepo,
		evidenceRepo:   evidenceRepo,
		lossRepo:       lossRepo,
		rescaleRepo:    rescaleRepo,
		ruleRepo:       ruleRepo,
		auditRepo:      auditRepo,
	}
}

func (h *RouteHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/barcodes/list", h.ListBarcodes)
	api.Get("/barcodes/:id", h.GetBarcodeDetail)
	api.Put("/barcodes/:id/status", h.TransitionBarcodeStatus)
	api.Post("/barcodes/batch-review", h.BatchReview)

	api.Get("/skus/list", h.ListSKUs)
	api.Get("/scale-templates/list", h.ListScaleTemplates)
	api.Get("/price-periods/list", h.ListPricePeriods)
	api.Get("/exceptions", h.ListExceptions)
	api.Get("/evidence", h.ListEvidence)

	api.Post("/imports/preview", h.PreviewImport)
	api.Post("/imports/commit", h.CommitImport)

	api.Get("/metrics/summary", h.GetMetricsSummary)
	api.Get("/audit-logs", h.ListAuditLogs)
	api.Post("/calculate/risk-score", h.CalculateRiskScore)

	api.Get("/loss-records/list", h.ListLossRecords)
	api.Get("/rescale-results/list", h.ListRescaleResults)
	api.Get("/rules", h.ListRules)
}

func (h *RouteHandler) ListBarcodes(c *fiber.Ctx) error {
	req := dto.ListRequest{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
		SortBy:   c.Query("sort_by"),
		SortDir:  c.Query("sort_dir"),
	}
	result, err := h.barcodeService.ListBarcodes(req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) GetBarcodeDetail(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	result, err := h.barcodeService.GetBarcodeDetail(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) TransitionBarcodeStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	var req dto.StatusTransitionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	if err := h.barcodeService.TransitionStatus(id, req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "status updated"})
}

func (h *RouteHandler) BatchReview(c *fiber.Ctx) error {
	var req dto.BatchReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	result, err := h.barcodeService.BatchReview(req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListSKUs(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	status := c.Query("status")
	skuType := c.Query("type")
	keyword := c.Query("keyword")

	items, total, err := h.skuRepo.List(status, skuType, keyword, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.SKUListResponse{Total: total, Page: page, Size: pageSize}
	for _, item := range items {
		result.Items = append(result.Items, dto.SKUItem{
			ID: item.ID, BarcodeID: item.BarcodeID, Code: item.Code,
			Type: item.Type, Batch: item.Batch, Priority: item.Priority,
			Remark: item.Remark, Status: item.Status,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListScaleTemplates(c *fiber.Ctx) error {
	keyword := c.Query("keyword")
	items, err := h.templateRepo.List(keyword)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.ScaleTemplateListResponse{Total: len(items)}
	for _, item := range items {
		result.Items = append(result.Items, dto.ScaleTemplateItem{
			ID: item.ID, RuleCode: item.RuleCode, Threshold: item.Threshold,
			Weight: item.Weight, EffectiveAt: item.EffectiveAt,
			ExpiredAt: item.ExpiredAt, Description: item.Description,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListPricePeriods(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	status := c.Query("status")
	severity := c.Query("severity")
	barcodeID := c.QueryInt("barcode_id", 0)

	items, total, err := h.priceRepo.List(status, severity, barcodeID, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.PricePeriodListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.PricePeriodItem{
			ID: item.ID, BarcodeID: item.BarcodeID, AnomalyType: item.AnomalyType,
			Severity: item.Severity, HitReason: item.HitReason, Handler: item.Handler,
			Deadline: item.Deadline, ClosedAt: item.ClosedAt, Status: item.Status,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListExceptions(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	status := c.Query("status")
	keyword := c.Query("keyword")

	items, total, err := h.anomalyRepo.List(status, "", keyword, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.ExceptionListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.AnomalyRecordItem{
			ID: item.ID, Code: item.Code, Name: item.Name,
			ResponsiblePerson: item.ResponsiblePerson, Status: item.Status,
			CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListEvidence(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	source := c.Query("source")
	keyword := c.Query("keyword")

	items, total, err := h.evidenceRepo.List(source, keyword, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.EvidenceListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.AnomalyReceiptItem{
			ID: item.ID, EvidenceCode: item.EvidenceCode, Source: item.Source,
			Summary: item.Summary, Attachment: item.Attachment,
			CollectedAt: item.CollectedAt, Confirmer: item.Confirmer,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) PreviewImport(c *fiber.Ctx) error {
	var req dto.ImportPreviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	result, err := h.importService.PreviewImport(req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) CommitImport(c *fiber.Ctx) error {
	var req dto.ImportCommitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	result, err := h.importService.CommitImport(req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) GetMetricsSummary(c *fiber.Ctx) error {
	result, err := h.metricsService.GetSummary()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListAuditLogs(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	entityType := c.Query("entity_type")
	entityID := c.QueryInt("entity_id", 0)

	items, total, err := h.auditRepo.List(entityType, entityID, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.AuditLogListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.AuditLogItem{
			ID: item.ID, EntityType: item.EntityType, EntityID: item.EntityID,
			Action: item.Action, PrevStatus: item.PrevStatus, NextStatus: item.NextStatus,
			Operator: item.Operator, Reason: item.Reason, CreatedAt: item.CreatedAt,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) CalculateRiskScore(c *fiber.Ctx) error {
	var req dto.RiskScoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	result, err := h.calcService.CalculateRiskScore(req, "")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListLossRecords(c *fiber.Ctx) error {
	period := c.Query("period")
	items, err := h.lossRepo.List(period)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	var result []dto.LossRecordItem
	for _, item := range items {
		result = append(result, dto.LossRecordItem{
			ID: item.ID, MetricName: item.MetricName, Period: item.Period,
			CurrentValue: item.CurrentValue, TargetValue: item.TargetValue,
			Trend: item.Trend, Explanation: item.Explanation,
		})
	}
	return c.JSON(fiber.Map{"items": result, "total": len(result)})
}

func (h *RouteHandler) ListRescaleResults(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	barcodeID := c.QueryInt("barcode_id", 0)

	items, total, err := h.rescaleRepo.List(barcodeID, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.RescaleListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.RescaleResultItem{
			ID: item.ID, BarcodeID: item.BarcodeID, Operator: item.Operator,
			Action: item.Action, PrevStatus: item.PrevStatus, NextStatus: item.NextStatus,
			Reason: item.Reason, CreatedAt: item.CreatedAt,
		})
	}
	return c.JSON(result)
}

func (h *RouteHandler) ListRules(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	checkResult := c.Query("check_result")

	items, total, err := h.ruleRepo.List(checkResult, page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	result := &dto.RuleListResponse{Total: total}
	for _, item := range items {
		result.Items = append(result.Items, dto.RuleConfigItem{
			ID: item.ID, BatchNo: item.BatchNo, ImportSource: item.ImportSource,
			CheckResult: item.CheckResult, ErrorCount: item.ErrorCount,
			SuccessCount: item.SuccessCount, SnapshotVersion: item.SnapshotVersion,
			WeightsConfig: item.WeightsConfig, CreatedAt: item.CreatedAt,
		})
	}
	return c.JSON(result)
}

func parseIntOrDefault(s string, defaultVal int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

func toBarcodeItem(m models.WeighingBarcode) dto.BarcodeItem {
	return dto.BarcodeItem{
		ID:               m.ID,
		Code:             m.Code,
		Name:             m.Name,
		ResponsiblePerson: m.ResponsiblePerson,
		Status:           m.Status,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}
