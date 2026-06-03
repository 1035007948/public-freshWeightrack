import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
  weighingBarcodeSchema,
  freshSkuSchema,
  scaleTemplateSchema,
  pricePeriodSchema,
  anomalyReceiptSchema,
  lossRecordSchema,
  rescaleResultSchema,
  ruleConfigSchema,
  riskScoreRequestSchema,
  statusTransitionSchema,
  importPreviewSchema,
} from '../src/schemas';

describe('weighingBarcodeSchema', () => {
  it('validates a correct barcode', () => {
    const result = weighingBarcodeSchema.safeParse({
      code: 'BCD-VEG-0001',
      name: '有机蓝莓',
      responsible_person: '张三',
      status: 'active',
    });
    expect(result.success).toBe(true);
  });

  it('rejects empty code', () => {
    const result = weighingBarcodeSchema.safeParse({
      code: '',
      name: '有机蓝莓',
      responsible_person: '张三',
      status: 'active',
    });
    expect(result.success).toBe(false);
  });

  it('rejects invalid status', () => {
    const result = weighingBarcodeSchema.safeParse({
      code: 'BCD-VEG-0001',
      name: '有机蓝莓',
      responsible_person: '张三',
      status: 'invalid_status',
    });
    expect(result.success).toBe(false);
  });

  it('rejects empty name', () => {
    const result = weighingBarcodeSchema.safeParse({
      code: 'BCD-VEG-0001',
      name: '',
      responsible_person: '张三',
      status: 'active',
    });
    expect(result.success).toBe(false);
  });
});

describe('freshSkuSchema', () => {
  it('validates a correct SKU', () => {
    const result = freshSkuSchema.safeParse({
      barcode_id: 1,
      code: 'SKU-FRU-0001',
      type: '水果',
      batch: 'BATCH-2026-001',
      priority: 5,
      remark: '应季水果',
      status: 'active',
    });
    expect(result.success).toBe(true);
  });

  it('rejects invalid type', () => {
    const result = freshSkuSchema.safeParse({
      barcode_id: 1,
      code: 'SKU-FRU-0001',
      type: '未知类型',
      batch: 'BATCH-2026-001',
      priority: 5,
      status: 'active',
    });
    expect(result.success).toBe(false);
  });

  it('rejects priority out of range', () => {
    const result = freshSkuSchema.safeParse({
      barcode_id: 1,
      code: 'SKU-FRU-0001',
      type: '水果',
      batch: 'BATCH-2026-001',
      priority: 15,
      status: 'active',
    });
    expect(result.success).toBe(false);
  });

  it('rejects zero barcode_id', () => {
    const result = freshSkuSchema.safeParse({
      barcode_id: 0,
      code: 'SKU-FRU-0001',
      type: '水果',
      batch: 'BATCH-2026-001',
      priority: 5,
      status: 'active',
    });
    expect(result.success).toBe(false);
  });
});

describe('scaleTemplateSchema', () => {
  it('validates a correct template', () => {
    const result = scaleTemplateSchema.safeParse({
      rule_code: 'TPL-WEIGHT-001',
      threshold: 0.5,
      weight: 0.8,
      effective_at: '2026-01-01T00:00:00Z',
      expired_at: null,
      description: '称重偏差阈值模板',
    });
    expect(result.success).toBe(true);
  });

  it('rejects negative threshold', () => {
    const result = scaleTemplateSchema.safeParse({
      rule_code: 'TPL-WEIGHT-001',
      threshold: -0.5,
      weight: 0.8,
      effective_at: '2026-01-01T00:00:00Z',
    });
    expect(result.success).toBe(false);
  });

  it('rejects weight over 1', () => {
    const result = scaleTemplateSchema.safeParse({
      rule_code: 'TPL-WEIGHT-001',
      threshold: 0.5,
      weight: 1.5,
      effective_at: '2026-01-01T00:00:00Z',
    });
    expect(result.success).toBe(false);
  });
});

describe('riskScoreRequestSchema', () => {
  it('validates a correct request', () => {
    const result = riskScoreRequestSchema.safeParse({
      barcode_id: 1,
      receipt_anomaly_rate: 0.15,
      rescale_diff: 5.0,
      loss_amount: 1000,
      anomaly_severity: 'high',
      historical_freq: 8,
      processing_deadline: '2026-06-01T00:00:00Z',
      evidence_completeness: 0.7,
    });
    expect(result.success).toBe(true);
  });

  it('rejects anomaly rate over 1', () => {
    const result = riskScoreRequestSchema.safeParse({
      barcode_id: 1,
      receipt_anomaly_rate: 1.5,
      rescale_diff: 5.0,
      loss_amount: 1000,
      anomaly_severity: 'high',
      historical_freq: 8,
      processing_deadline: '2026-06-01T00:00:00Z',
      evidence_completeness: 0.7,
    });
    expect(result.success).toBe(false);
  });

  it('rejects invalid severity', () => {
    const result = riskScoreRequestSchema.safeParse({
      barcode_id: 1,
      receipt_anomaly_rate: 0.15,
      rescale_diff: 5.0,
      loss_amount: 1000,
      anomaly_severity: 'extreme',
      historical_freq: 8,
      processing_deadline: '2026-06-01T00:00:00Z',
      evidence_completeness: 0.7,
    });
    expect(result.success).toBe(false);
  });

  it('rejects negative loss amount', () => {
    const result = riskScoreRequestSchema.safeParse({
      barcode_id: 1,
      receipt_anomaly_rate: 0.15,
      rescale_diff: 5.0,
      loss_amount: -500,
      anomaly_severity: 'high',
      historical_freq: 8,
      processing_deadline: '2026-06-01T00:00:00Z',
      evidence_completeness: 0.7,
    });
    expect(result.success).toBe(false);
  });
});

describe('statusTransitionSchema', () => {
  it('validates a correct transition', () => {
    const result = statusTransitionSchema.safeParse({
      next_status: 'pending_review',
      operator: '李四',
      reason: '发现价签不一致',
    });
    expect(result.success).toBe(true);
  });

  it('rejects empty reason', () => {
    const result = statusTransitionSchema.safeParse({
      next_status: 'pending_review',
      operator: '李四',
      reason: '',
    });
    expect(result.success).toBe(false);
  });
});

describe('importPreviewSchema', () => {
  it('validates a correct import', () => {
    const result = importPreviewSchema.safeParse({
      batch_no: 'BATCH-001',
      import_source: '手动导入',
      rows: [
        { line_number: 1, code: 'BCD-001', name: '有机蓝莓', type: '水果', threshold: 0.3 },
      ],
    });
    expect(result.success).toBe(true);
  });

  it('rejects empty rows', () => {
    const result = importPreviewSchema.safeParse({
      batch_no: 'BATCH-001',
      import_source: '手动导入',
      rows: [],
    });
    expect(result.success).toBe(false);
  });

  it('rejects empty batch number', () => {
    const result = importPreviewSchema.safeParse({
      batch_no: '',
      import_source: '手动导入',
      rows: [
        { line_number: 1, code: 'BCD-001', name: '有机蓝莓', type: '水果', threshold: 0.3 },
      ],
    });
    expect(result.success).toBe(false);
  });
});

describe('pricePeriodSchema', () => {
  it('validates a correct price period', () => {
    const result = pricePeriodSchema.safeParse({
      barcode_id: 1,
      anomaly_type: '价签不一致',
      severity: 'high',
      hit_reason: '称重条码价格与系统价格不符',
      handler: '王五',
      deadline: '2026-06-01T00:00:00Z',
    });
    expect(result.success).toBe(true);
  });

  it('rejects invalid severity', () => {
    const result = pricePeriodSchema.safeParse({
      barcode_id: 1,
      anomaly_type: '价签不一致',
      severity: 'super_high',
      hit_reason: '称重条码价格与系统价格不符',
      handler: '王五',
    });
    expect(result.success).toBe(false);
  });
});

describe('lossRecordSchema', () => {
  it('validates a correct loss record', () => {
    const result = lossRecordSchema.safeParse({
      metric_name: '水果类损耗率',
      period: '2026-05',
      current_value: 3.5,
      target_value: 2.0,
      trend: 'up',
      explanation: '气温升高导致水果损耗增加',
    });
    expect(result.success).toBe(true);
  });

  it('rejects negative current value', () => {
    const result = lossRecordSchema.safeParse({
      metric_name: '水果类损耗率',
      period: '2026-05',
      current_value: -1,
      target_value: 2.0,
      trend: 'up',
    });
    expect(result.success).toBe(false);
  });
});
