import { describe, it, expect } from 'vitest';
import { DEFAULT_WEIGHTS } from '../src/stores/rules';

describe('DEFAULT_WEIGHTS', () => {
  it('contains all 7 required factors', () => {
    const requiredFactors = [
      'receipt_anomaly_rate',
      'rescale_diff',
      'loss_amount',
      'anomaly_severity',
      'historical_freq',
      'processing_deadline',
      'evidence_completeness',
    ];

    for (const factor of requiredFactors) {
      expect(DEFAULT_WEIGHTS).toHaveProperty(factor);
    }
  });

  it('weights sum to approximately 1.0', () => {
    const sum = Object.values(DEFAULT_WEIGHTS).reduce((a, b) => a + b, 0);
    expect(sum).toBeCloseTo(1.0, 1);
  });

  it('all weights are between 0 and 1', () => {
    for (const [key, value] of Object.entries(DEFAULT_WEIGHTS)) {
      expect(value).toBeGreaterThanOrEqual(0);
      expect(value).toBeLessThanOrEqual(1);
    }
  });
});

describe('Type definitions', () => {
  it('STATUS_LABELS covers expected statuses', async () => {
    const { STATUS_LABELS, SEVERITY_LABELS } = await import('../src/types');

    expect(STATUS_LABELS).toHaveProperty('active');
    expect(STATUS_LABELS).toHaveProperty('pending_review');
    expect(STATUS_LABELS).toHaveProperty('under_review');
    expect(STATUS_LABELS).toHaveProperty('closed');
    expect(STATUS_LABELS).toHaveProperty('escalated');

    expect(SEVERITY_LABELS).toHaveProperty('low');
    expect(SEVERITY_LABELS).toHaveProperty('medium');
    expect(SEVERITY_LABELS).toHaveProperty('high');
    expect(SEVERITY_LABELS).toHaveProperty('critical');
  });
});
