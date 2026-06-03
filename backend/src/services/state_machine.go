package services

import (
	"fmt"

	"fresh-weightrack/backend/src/dto"
	"fresh-weightrack/backend/src/models"
	"fresh-weightrack/backend/src/repositories"
)

type StateMachine struct {
	auditRepo   *repositories.AuditRepo
	rescaleRepo *repositories.RescaleRepo
}

func NewStateMachine(auditRepo *repositories.AuditRepo, rescaleRepo *repositories.RescaleRepo) *StateMachine {
	return &StateMachine{auditRepo: auditRepo, rescaleRepo: rescaleRepo}
}

func (sm *StateMachine) CanTransition(current, next string) error {
	return dto.ValidateStatusTransition(current, next)
}

func (sm *StateMachine) ExecuteTransition(entityType string, entityID int, current, next, operator, reason string) error {
	if err := sm.CanTransition(current, next); err != nil {
		return fmt.Errorf("state transition rejected: %w", err)
	}

	auditLog := &models.AuditLog{
		EntityType: entityType,
		EntityID:   entityID,
		Action:     "state_transition",
		PrevStatus: current,
		NextStatus: next,
		Operator:   operator,
		Reason:     reason,
	}
	if err := sm.auditRepo.Create(auditLog); err != nil {
		return fmt.Errorf("failed to log transition: %w", err)
	}

	rescaleResult := &models.RescaleResult{
		BarcodeID:  entityID,
		Operator:   operator,
		Action:     "state_transition",
		PrevStatus: current,
		NextStatus: next,
		Reason:     reason,
	}
	if err := sm.rescaleRepo.Create(rescaleResult); err != nil {
		return fmt.Errorf("failed to record rescale: %w", err)
	}

	return nil
}

func (sm *StateMachine) ValidatePricePeriodBeforeLossTracking(pricePeriodStatus string) error {
	if pricePeriodStatus != "closed" && pricePeriodStatus != "resolved" {
		return fmt.Errorf("比对价格档期未完成(当前状态: %s)，不能触发追踪损耗原因", pricePeriodStatus)
	}
	return nil
}

func (sm *StateMachine) ValidateEvidenceBeforeClose(barcodeID int, skuRepo *repositories.SKURepo, templateRepo *repositories.TemplateRepo) error {
	skus, err := skuRepo.GetByBarcodeID(barcodeID)
	if err != nil {
		return fmt.Errorf("检查生鲜SKU失败: %w", err)
	}
	if len(skus) == 0 {
		return fmt.Errorf("缺少生鲜SKU证据，不能直接关闭，只能进入待复核状态")
	}

	templates, err := templateRepo.List("")
	if err != nil {
		return fmt.Errorf("检查电子秤模板失败: %w", err)
	}
	if len(templates) == 0 {
		return fmt.Errorf("缺少电子秤模板证据，不能直接关闭，只能进入待复核状态")
	}

	return nil
}
