const API_BASE = '/api';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const url = `${API_BASE}${path}`;
  const response = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: response.statusText }));
    throw new Error(error.error || `HTTP ${response.status}`);
  }
  return response.json();
}

function buildQuery(params: Record<string, string | number | boolean | undefined>): string {
  const parts: string[] = [];
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`);
    }
  }
  return parts.length > 0 ? '?' + parts.join('&') : '';
}

import type {
  PaginatedResponse,
  WeighingBarcode,
  BarcodeDetail,
  FreshSKU,
  ScaleTemplate,
  PricePeriod,
  AnomalyReceipt,
  LossRecord,
  RescaleResult,
  RuleConfig,
  AnomalyRecord,
  AuditLog,
  RiskScoreRequest,
  RiskScoreResponse,
  MetricsSummary,
  ImportPreviewRequest,
  ImportPreviewResponse,
  ImportCommitRequest,
  ImportCommitResponse,
  BatchReviewRequest,
  BatchReviewResponse,
  StatusTransitionRequest,
  SeedResponse,
  ListQueryParams,
} from '../types';

export const api = {
  barcodes: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<WeighingBarcode>> {
      return request(`/barcodes/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
    get(id: number): Promise<BarcodeDetail> {
      return request(`/barcodes/${id}`);
    },
    transitionStatus(id: number, data: StatusTransitionRequest): Promise<{ message: string }> {
      return request(`/barcodes/${id}/status`, {
        method: 'PUT',
        body: JSON.stringify(data),
      });
    },
    batchReview(data: BatchReviewRequest): Promise<BatchReviewResponse> {
      return request('/barcodes/batch-review', {
        method: 'POST',
        body: JSON.stringify(data),
      });
    },
  },

  skus: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<FreshSKU>> {
      return request(`/skus/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  scaleTemplates: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<ScaleTemplate>> {
      return request(`/scale-templates/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  pricePeriods: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<PricePeriod>> {
      return request(`/price-periods/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  exceptions: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<AnomalyRecord>> {
      return request(`/exceptions${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  evidence: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<AnomalyReceipt>> {
      return request(`/evidence${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  imports: {
    preview(data: ImportPreviewRequest): Promise<ImportPreviewResponse> {
      return request('/imports/preview', {
        method: 'POST',
        body: JSON.stringify(data),
      });
    },
    commit(data: ImportCommitRequest): Promise<ImportCommitResponse> {
      return request('/imports/commit', {
        method: 'POST',
        body: JSON.stringify(data),
      });
    },
  },

  metrics: {
    summary(): Promise<MetricsSummary> {
      return request('/metrics/summary');
    },
  },

  auditLogs: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<AuditLog>> {
      return request(`/audit-logs${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  calculate: {
    riskScore(data: RiskScoreRequest): Promise<RiskScoreResponse> {
      return request('/calculate/risk-score', {
        method: 'POST',
        body: JSON.stringify(data),
      });
    },
  },

  lossRecords: {
    list(params?: ListQueryParams): Promise<{ items: LossRecord[]; total: number }> {
      return request(`/loss-records/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  rescaleResults: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<RescaleResult>> {
      return request(`/rescale-results/list${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  rules: {
    list(params?: ListQueryParams): Promise<PaginatedResponse<RuleConfig>> {
      return request(`/rules${buildQuery(params as Record<string, string | number | undefined>)}`);
    },
  },

  seed: {
    init(): Promise<SeedResponse> {
      return request('/seed', { method: 'POST' });
    },
  },
};
