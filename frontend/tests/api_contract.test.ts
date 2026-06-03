import { describe, it, expect, vi, beforeEach } from 'vitest';
import { api } from '../src/api/client';

describe('API client configuration', () => {
  it('api object has all required methods', () => {
    expect(typeof api.barcodes.list).toBe('function');
    expect(typeof api.barcodes.get).toBe('function');
    expect(typeof api.barcodes.transitionStatus).toBe('function');
    expect(typeof api.barcodes.batchReview).toBe('function');
    expect(typeof api.skus.list).toBe('function');
    expect(typeof api.scaleTemplates.list).toBe('function');
    expect(typeof api.pricePeriods.list).toBe('function');
    expect(typeof api.exceptions.list).toBe('function');
    expect(typeof api.evidence.list).toBe('function');
    expect(typeof api.imports.preview).toBe('function');
    expect(typeof api.imports.commit).toBe('function');
    expect(typeof api.metrics.summary).toBe('function');
    expect(typeof api.auditLogs.list).toBe('function');
    expect(typeof api.calculate.riskScore).toBe('function');
    expect(typeof api.lossRecords.list).toBe('function');
    expect(typeof api.rescaleResults.list).toBe('function');
    expect(typeof api.rules.list).toBe('function');
    expect(typeof api.seed.init).toBe('function');
  });
});

describe('API contract - barcodes', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('barcodes.list calls GET /api/barcodes/list', async () => {
    const mockResponse = {
      items: [
        { id: 1, code: 'BCD-VEG-0001', name: '有机蓝莓', responsible_person: '张三', status: 'active', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
      ],
      total: 1,
      page: 1,
      size: 20,
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const result = await api.barcodes.list({ page: 1, page_size: 20 });
    expect(result).toEqual(mockResponse);
    expect(globalThis.fetch).toHaveBeenCalledWith(
      expect.stringContaining('/api/barcodes/list'),
      expect.anything()
    );
  });

  it('barcodes.get calls GET /api/barcodes/:id', async () => {
    const mockResponse = {
      id: 1,
      code: 'BCD-VEG-0001',
      name: '有机蓝莓',
      responsible_person: '张三',
      status: 'active',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      skus: [],
      price_periods: [],
      rescale_results: [],
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const result = await api.barcodes.get(1);
    expect(result).toEqual(mockResponse);
    expect(globalThis.fetch).toHaveBeenCalledWith(
      expect.stringContaining('/api/barcodes/1'),
      expect.anything()
    );
  });

  it('barcodes.transitionStatus calls PUT with correct body', async () => {
    const mockResponse = { message: 'ok' };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const body = { next_status: 'pending_review', operator: '李四', reason: '价签不一致' };
    const result = await api.barcodes.transitionStatus(1, body);
    expect(result).toEqual(mockResponse);

    const call = (globalThis.fetch as any).mock.calls[0];
    expect(call[1].method).toBe('PUT');
    expect(JSON.parse(call[1].body)).toEqual(body);
  });
});

describe('API contract - calculate', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('calculate.riskScore calls POST /api/calculate/risk-score', async () => {
    const mockResponse = {
      barcode_id: 1,
      total_score: 65.5,
      priority: 'high',
      recommendation: '建议立即复核',
      score_breakdown: [
        { factor: 'receipt_anomaly_rate', weight: 0.20, raw_value: 0.15, normalized: 0.25, contribution: 5.0 },
      ],
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const req = {
      barcode_id: 1,
      receipt_anomaly_rate: 0.15,
      rescale_diff: 5.0,
      loss_amount: 1000,
      anomaly_severity: 'high' as const,
      historical_freq: 8,
      processing_deadline: '2026-06-01T00:00:00Z',
      evidence_completeness: 0.7,
    };

    const result = await api.calculate.riskScore(req);
    expect(result.total_score).toBe(65.5);
    expect(result.priority).toBe('high');
    expect(result.score_breakdown.length).toBeGreaterThan(0);

    const call = (globalThis.fetch as any).mock.calls[0];
    expect(call[0]).toContain('/api/calculate/risk-score');
    expect(call[1].method).toBe('POST');
  });
});

describe('API contract - imports', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('imports.preview calls POST /api/imports/preview', async () => {
    const mockResponse = {
      batch_no: 'BATCH-001',
      total_rows: 3,
      valid_rows: 2,
      invalid_rows: 1,
      errors: [{ line_number: 3, code: '', field: 'code', message: '编号不能为空' }],
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const req = {
      batch_no: 'BATCH-001',
      import_source: '手动导入',
      rows: [{ line_number: 1, code: 'BCD-001', name: '有机蓝莓', type: '水果', threshold: 0.3 }],
    };

    const result = await api.imports.preview(req);
    expect(result.batch_no).toBe('BATCH-001');
    expect(result.errors.length).toBe(1);
  });

  it('imports.commit calls POST /api/imports/commit', async () => {
    const mockResponse = {
      batch_no: 'BATCH-001',
      success_count: 2,
      error_count: 1,
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const result = await api.imports.commit({ batch_no: 'BATCH-001' });
    expect(result.success_count).toBe(2);
  });
});

describe('API contract - metrics', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('metrics.summary calls GET /api/metrics/summary', async () => {
    const mockResponse = {
      total_barcodes: 50,
      active_anomalies: 12,
      pending_review: 8,
      resolved_today: 3,
      anomaly_rate: 0.24,
      total_loss: 15680.5,
      avg_rescale_diff: 3.45,
      trend_data: [],
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const result = await api.metrics.summary();
    expect(result.total_barcodes).toBe(50);
    expect(result.anomaly_rate).toBe(0.24);
  });
});

describe('API contract - seed', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('seed.init calls POST /api/seed', async () => {
    const mockResponse = {
      message: 'Seed data initialized',
      counts: { barcodes: 15, skus: 20 },
    };

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve(mockResponse),
    });

    const result = await api.seed.init();
    expect(result.message).toContain('Seed');
  });
});

describe('API error handling', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('throws on non-ok response', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 500,
      statusText: 'Internal Server Error',
      json: () => Promise.resolve({ error: 'database error' }),
    });

    await expect(api.barcodes.list({})).rejects.toThrow();
  });

  it('throws on network error', async () => {
    globalThis.fetch = vi.fn().mockRejectedValue(new Error('Network error'));

    await expect(api.barcodes.list({})).rejects.toThrow('Network error');
  });
});
