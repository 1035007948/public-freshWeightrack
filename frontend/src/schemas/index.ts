import { z } from 'zod';

export const weighingBarcodeSchema = z.object({
  code: z.string().min(1, '编号不能为空').max(50, '编号最长50字符'),
  name: z.string().min(1, '名称不能为空').max(200, '名称最长200字符'),
  responsible_person: z.string().min(1, '负责人不能为空').max(50, '负责人最长50字符'),
  status: z.enum(['active', 'inactive', 'pending_review', 'under_review', 'closed', 'escalated'], { errorMap: () => ({ message: '无效的状态值' }) }),
});

export const freshSkuSchema = z.object({
  barcode_id: z.number().int().positive('必须关联有效的称重条码'),
  code: z.string().min(1, '编号不能为空').max(50, '编号最长50字符'),
  type: z.enum(['水果', '蔬菜', '肉禽', '水产', '蛋奶', '粮油'], { errorMap: () => ({ message: '无效的SKU类型' }) }),
  batch: z.string().min(1, '批次不能为空').max(50, '批次最长50字符'),
  priority: z.number().int().min(1, '优先级最小为1').max(10, '优先级最大为10'),
  remark: z.string().max(500, '备注最长500字符').optional(),
  status: z.enum(['active', 'inactive', 'pending_review', 'under_review', 'closed'], { errorMap: () => ({ message: '无效的状态值' }) }),
});

export const scaleTemplateSchema = z.object({
  rule_code: z.string().min(1, '规则编码不能为空').max(50, '规则编码最长50字符'),
  threshold: z.number().min(0, '阈值不能为负数'),
  weight: z.number().min(0, '权重不能为负数').max(1, '权重最大为1'),
  effective_at: z.string().min(1, '生效时间不能为空'),
  expired_at: z.string().nullable().optional(),
  description: z.string().max(500, '说明最长500字符').optional(),
});

export const pricePeriodSchema = z.object({
  barcode_id: z.number().int().positive('必须关联有效的称重条码'),
  anomaly_type: z.string().min(1, '异常类型不能为空').max(100, '异常类型最长100字符'),
  severity: z.enum(['low', 'medium', 'high', 'critical'], { errorMap: () => ({ message: '无效的严重度' }) }),
  hit_reason: z.string().min(1, '命中原因不能为空').max(500, '命中原因最长500字符'),
  handler: z.string().min(1, '处理人不能为空').max(50, '处理人最长50字符'),
  deadline: z.string().nullable().optional(),
});

export const anomalyReceiptSchema = z.object({
  barcode_id: z.number().int().positive('必须关联有效的称重条码'),
  evidence_code: z.string().min(1, '证据编号不能为空').max(50, '证据编号最长50字符'),
  source: z.string().min(1, '来源不能为空').max(100, '来源最长100字符'),
  summary: z.string().min(1, '摘要不能为空').max(500, '摘要最长500字符'),
  attachment_name: z.string().max(200, '附件名最长200字符').optional(),
  collector: z.string().min(1, '确认人不能为空').max(50, '确认人最长50字符'),
});

export const lossRecordSchema = z.object({
  metric_name: z.string().min(1, '指标名称不能为空').max(100, '指标名称最长100字符'),
  period: z.string().min(1, '统计周期不能为空').max(50, '统计周期最长50字符'),
  current_value: z.number().min(0, '当前值不能为负数'),
  target_value: z.number().min(0, '目标值不能为负数'),
  trend: z.enum(['up', 'down', 'stable'], { errorMap: () => ({ message: '无效的趋势值' }) }),
  explanation: z.string().max(500, '解释最长500字符').optional(),
});

export const rescaleResultSchema = z.object({
  barcode_id: z.number().int().positive('必须关联有效的称重条码'),
  operator: z.string().min(1, '操作人不能为空').max(50, '操作人最长50字符'),
  action: z.string().min(1, '动作不能为空').max(50, '动作最长50字符'),
  prev_status: z.string().min(1, '前状态不能为空'),
  next_status: z.string().min(1, '后状态不能为空'),
  reason: z.string().min(1, '原因不能为空').max(500, '原因最长500字符'),
});

export const ruleConfigSchema = z.object({
  batch_no: z.string().min(1, '批次号不能为空').max(50, '批次号最长50字符'),
  import_source: z.string().min(1, '导入来源不能为空').max(100, '导入来源最长100字符'),
  check_result: z.enum(['passed', 'failed', 'partial'], { errorMap: () => ({ message: '无效的校验结果' }) }),
  error_count: z.number().int().min(0, '错误数不能为负数'),
  success_count: z.number().int().min(0, '成功数不能为负数'),
  snapshot_version: z.string().min(1, '快照版本不能为空').max(50, '快照版本最长50字符'),
});

export const riskScoreRequestSchema = z.object({
  barcode_id: z.number().int().positive('称重条码ID必须为正整数'),
  receipt_anomaly_rate: z.number().min(0, '异常小票率不能为负数').max(1, '异常小票率最大为1'),
  rescale_diff: z.number().min(0, '复秤差异不能为负数'),
  loss_amount: z.number().min(0, '损耗金额不能为负数'),
  anomaly_severity: z.enum(['low', 'medium', 'high', 'critical'], { errorMap: () => ({ message: '无效的严重度' }) }),
  historical_freq: z.number().int().min(0, '历史频次不能为负数'),
  processing_deadline: z.string().min(1, '处理时限不能为空'),
  evidence_completeness: z.number().min(0, '证据完整度不能为负数').max(1, '证据完整度最大为1'),
});

export const statusTransitionSchema = z.object({
  next_status: z.string().min(1, '目标状态不能为空'),
  operator: z.string().min(1, '操作人不能为空').max(50, '操作人最长50字符'),
  reason: z.string().min(1, '原因不能为空').max(500, '原因最长500字符'),
});

export const importPreviewSchema = z.object({
  batch_no: z.string().min(1, '批次号不能为空'),
  import_source: z.string().min(1, '导入来源不能为空'),
  rows: z.array(z.object({
    line_number: z.number().int().min(1),
    code: z.string(),
    name: z.string(),
    type: z.string(),
    threshold: z.number(),
  })).min(1, '至少需要1行数据'),
});

export type WeighingBarcodeForm = z.infer<typeof weighingBarcodeSchema>;
export type FreshSkuForm = z.infer<typeof freshSkuSchema>;
export type ScaleTemplateForm = z.infer<typeof scaleTemplateSchema>;
export type PricePeriodForm = z.infer<typeof pricePeriodSchema>;
export type AnomalyReceiptForm = z.infer<typeof anomalyReceiptSchema>;
export type LossRecordForm = z.infer<typeof lossRecordSchema>;
export type RescaleResultForm = z.infer<typeof rescaleResultSchema>;
export type RuleConfigForm = z.infer<typeof ruleConfigSchema>;
export type RiskScoreRequestForm = z.infer<typeof riskScoreRequestSchema>;
export type StatusTransitionForm = z.infer<typeof statusTransitionSchema>;
export type ImportPreviewForm = z.infer<typeof importPreviewSchema>;
