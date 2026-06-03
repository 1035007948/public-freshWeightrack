<script lang="ts">
  import { DEFAULT_WEIGHTS } from '../stores/rules';

  export let conditions: { field: string; operator: string; value: string }[] = [];
  export let weights: Record<string, number> = { ...DEFAULT_WEIGHTS };
  export let onConditionsChange: (conditions: { field: string; operator: string; value: string }[]) => void = () => {};
  export let onWeightsChange: (weights: Record<string, number>) => void = () => {};

  const fieldOptions = [
    { value: 'receipt_anomaly_rate', label: '异常小票率' },
    { value: 'rescale_diff', label: '复秤差异' },
    { value: 'loss_amount', label: '损耗金额' },
    { value: 'anomaly_severity', label: '异常严重度' },
    { value: 'historical_freq', label: '历史频次' },
    { value: 'processing_deadline', label: '处理时限' },
    { value: 'evidence_completeness', label: '证据完整度' },
  ];

  const operatorOptions = [
    { value: 'gt', label: '大于' },
    { value: 'lt', label: '小于' },
    { value: 'gte', label: '大于等于' },
    { value: 'lte', label: '小于等于' },
    { value: 'eq', label: '等于' },
  ];

  function addCondition() {
    conditions = [...conditions, { field: '', operator: 'gt', value: '' }];
    onConditionsChange(conditions);
  }

  function removeCondition(index: number) {
    conditions = conditions.filter((_, i) => i !== index);
    onConditionsChange(conditions);
  }

  function updateCondition(index: number, key: string, val: string) {
    conditions = conditions.map((c, i) => i === index ? { ...c, [key]: val } : c);
    onConditionsChange(conditions);
  }

  function updateWeight(key: string, val: string) {
    weights = { ...weights, [key]: parseFloat(val) || 0 };
    onWeightsChange(weights);
  }
</script>

<div class="rule-builder">
  <div class="section">
    <h4>条件规则</h4>
    {#each conditions as cond, i}
      <div class="condition-row">
        <select value={cond.field} on:change={(e) => updateCondition(i, 'field', e.target.value)}>
          <option value="">选择字段</option>
          {#each fieldOptions as fo}
            <option value={fo.value}>{fo.label}</option>
          {/each}
        </select>
        <select value={cond.operator} on:change={(e) => updateCondition(i, 'operator', e.target.value)}>
          {#each operatorOptions as oo}
            <option value={oo.value}>{oo.label}</option>
          {/each}
        </select>
        <input type="text" value={cond.value} on:input={(e) => updateCondition(i, 'value', e.target.value)} placeholder="阈值" />
        <button class="remove-btn" on:click={() => removeCondition(i)}>✕</button>
      </div>
    {/each}
    <button class="add-btn" on:click={addCondition}>+ 添加条件</button>
  </div>
  <div class="section">
    <h4>权重配置</h4>
    {#each Object.entries(weights) as [key, val]}
      <div class="weight-row">
        <label>{fieldOptions.find(f => f.value === key)?.label || key}</label>
        <input type="number" step="0.01" min="0" max="1" value={val} on:change={(e) => updateWeight(key, e.target.value)} />
      </div>
    {/each}
  </div>
</div>

<style>
  .rule-builder { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .section { margin-bottom: 16px; }
  .section h4 { margin: 0 0 8px; font-size: 14px; }
  .condition-row { display: flex; gap: 6px; align-items: center; margin-bottom: 6px; }
  .condition-row select, .condition-row input { padding: 4px 8px; border: 1px solid var(--border); border-radius: 4px; font-size: 13px; }
  .remove-btn { background: none; border: none; color: var(--danger); cursor: pointer; font-size: 14px; }
  .add-btn { background: none; border: 1px dashed var(--border); padding: 4px 12px; border-radius: 4px; cursor: pointer; font-size: 13px; color: var(--primary); }
  .weight-row { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
  .weight-row label { width: 120px; font-size: 13px; color: var(--text-secondary); }
  .weight-row input { width: 80px; padding: 4px 8px; border: 1px solid var(--border); border-radius: 4px; font-size: 13px; }
</style>
