export interface WeighingBarcode {
  id: number;
  code: string;
  name: string;
  responsible_person: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface BarcodeDetail extends WeighingBarcode {
  skus: FreshSKU[];
  price_periods: PricePeriod[];
  rescale_results: RescaleResult[];
}

export interface FreshSKU {
  id: number;
  barcode_id: number;
  code: string;
  type: string;
  batch: string;
  priority: number;
  remark: string;
  status: string;
}

export interface ScaleTemplate {
  id: number;
  rule_code: string;
  threshold: number;
  weight: number;
  effective_at: string;
  expired_at: string | null;
  description: string;
}

export interface PricePeriod {
  id: number;
  barcode_id: number;
  anomaly_type: string;
  severity: string;
  hit_reason: string;
  handler: string;
  deadline: string | null;
  closed_at: string | null;
  status: string;
}

export interface AnomalyReceipt {
  id: number;
  evidence_code: string;
  source: string;
  summary: string;
  attachment: string;
  collected_at: string;
  confirmer: string;
}

export interface LossRecord {
  id: number;
  metric_name: string;
  period: string;
  current_value: number;
  target_value: number;
  trend: string;
  explanation: string;
}

export interface RescaleResult {
  id: number;
  barcode_id: number;
  operator: string;
  action: string;
  prev_status: string;
  next_status: string;
  reason: string;
  created_at: string;
}

export interface RuleConfig {
  id: number;
  batch_no: string;
  import_source: string;
  check_result: string;
  error_count: number;
  success_count: number;
  snapshot_version: string;
  weights_config: string;
  created_at: string;
}

export interface AnomalyRecord {
  id: number;
  code: string;
  name: string;
  responsible_person: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface AuditLog {
  id: number;
  entity_type: string;
  entity_id: number;
  action: string;
  prev_status: string;
  next_status: string;
  operator: string;
  reason: string;
  created_at: string;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page?: number;
  size?: number;
}

export interface RiskScoreRequest {
  barcode_id: number;
  receipt_anomaly_rate: number;
  rescale_diff: number;
  loss_amount: number;
  anomaly_severity: string;
  historical_freq: number;
  processing_deadline: string;
  evidence_completeness: number;
}

export interface ScoreComponent {
  factor: string;
  weight: number;
  raw_value: number;
  normalized: number;
  contribution: number;
}

export interface RiskScoreResponse {
  barcode_id: number;
  total_score: number;
  priority: string;
  score_breakdown: ScoreComponent[];
  recommendation: string;
}

export interface MetricsSummary {
  total_barcodes: number;
  active_anomalies: number;
  pending_review: number;
  resolved_today: number;
  anomaly_rate: number;
  avg_rescale_diff: number;
  total_loss: number;
  severity_breakdown: Record<string, number>;
  trend_data: TrendPoint[];
}

export interface TrendPoint {
  date: string;
  value: number;
}

export interface ImportPreviewRequest {
  batch_no: string;
  import_source: string;
  rows: ImportRow[];
}

export interface ImportRow {
  line_number: number;
  code: string;
  name: string;
  type: string;
  threshold: number;
}

export interface ImportPreviewResponse {
  batch_no: string;
  total_rows: number;
  valid_rows: number;
  invalid_rows: number;
  errors: ImportRowError[];
}

export interface ImportRowError {
  line_number: number;
  code: string;
  field: string;
  message: string;
}

export interface ImportCommitRequest {
  batch_no: string;
}

export interface ImportCommitResponse {
  batch_no: string;
  success_count: number;
  error_count: number;
}

export interface BatchReviewRequest {
  ids: number[];
  action: string;
  operator: string;
  reason: string;
}

export interface BatchReviewResponse {
  success_count: number;
  failed_ids: number[];
  errors: string[];
}

export interface StatusTransitionRequest {
  next_status: string;
  operator: string;
  reason: string;
}

export interface SeedResponse {
  message: string;
  counts: Record<string, number>;
}

export interface ListQueryParams {
  page?: number;
  page_size?: number;
  status?: string;
  keyword?: string;
  sort_by?: string;
  sort_dir?: string;
  type?: string;
  severity?: string;
  barcode_id?: number;
  source?: string;
  entity_type?: string;
  entity_id?: number;
  check_result?: string;
  period?: string;
}

export type StatusType = 'active' | 'inactive' | 'pending_review' | 'under_review' | 'closed' | 'archived' | 'open' | 'resolved' | 'escalated';
export type SeverityType = 'low' | 'medium' | 'high' | 'critical';
export type TrendType = 'up' | 'down' | 'stable';

export const STATUS_LABELS: Record<string, string> = {
  active: '正常',
  inactive: '停用',
  pending_review: '待复核',
  under_review: '复核中',
  closed: '已关闭',
  archived: '已归档',
  open: '待处理',
  resolved: '已解决',
  escalated: '已升级',
};

export const SEVERITY_LABELS: Record<string, string> = {
  low: '低',
  medium: '中',
  high: '高',
  critical: '严重',
};

export const TREND_LABELS: Record<string, string> = {
  up: '上升',
  down: '下降',
  stable: '平稳',
};

export const SKU_TYPE_LABELS: Record<string, string> = {
  '水果': '水果',
  '蔬菜': '蔬菜',
  '肉禽': '肉禽',
  '水产': '水产',
  '蛋奶': '蛋奶',
  '熟食': '熟食',
  '粮油': '粮油',
};
