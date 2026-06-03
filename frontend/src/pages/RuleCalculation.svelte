<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import RuleBuilder from '../components/RuleBuilder.svelte';
  import ImportPreviewTable from '../components/ImportPreviewTable.svelte';
  import type { RiskScoreRequest, RiskScoreResponse, ImportPreviewResponse, ImportRowError } from '../types';

  let riskResult: RiskScoreResponse | null = null;
  let riskLoading = false;
  let importResult: ImportPreviewResponse | null = null;
  let importLoading = false;
  let activeTab: 'calculate' | 'import' | 'rules' = 'calculate';

  let riskForm: RiskScoreRequest = {
    barcode_id: 1,
    receipt_anomaly_rate: 0.15,
    rescale_diff: 5.2,
    loss_amount: 1200,
    anomaly_severity: 'high',
    historical_freq: 8,
    processing_deadline: new Date(Date.now() + 48 * 3600000).toISOString(),
    evidence_completeness: 0.67,
  };

  let importRows = [
    { line_number: 1, code: 'BCD-NEW-0001', name: '有机蓝莓', type: '水果', threshold: 0.3 },
    { line_number: 2, code: 'BCD-NEW-0002', name: '冰鲜三文鱼', type: '水产', threshold: 1.0 },
    { line_number: 3, code: '', name: '测试品', type: '未知类型', threshold: -1 },
  ];

  let conditions: { field: string; operator: string; value: string }[] = [];
  let weights: Record<string, number> = {
    receipt_anomaly_rate: 0.20,
    rescale_diff: 0.15,
    loss_amount: 0.20,
    anomaly_severity: 0.15,
    historical_freq: 0.10,
    processing_deadline: 0.10,
    evidence_completeness: 0.10,
  };

  async function calculateRisk() {
    riskLoading = true;
    try {
      riskResult = await api.calculate.riskScore(riskForm);
    } catch (e: any) {
      alert('计算失败: ' + e.message);
    }
    riskLoading = false;
  }

  async function previewImport() {
    importLoading = true;
    try {
      importResult = await api.imports.preview({
        batch_no: `BATCH-${Date.now()}`,
        import_source: '手动导入',
        rows: importRows,
      });
    } catch (e: any) {
      alert('预检失败: ' + e.message);
    }
    importLoading = false;
  }

  async function commitImport() {
    if (!importResult) return;
    try {
      const result = await api.imports.commit({ batch_no: importResult.batch_no });
      alert(`导入完成: 成功${result.success_count}条, 失败${result.error_count}条`);
      importResult = null;
    } catch (e: any) {
      alert('提交失败: ' + e.message);
    }
  }

  function factorLabel(f: string): string {
    const labels: Record<string, string> = {
      receipt_anomaly_rate: '异常小票率',
      rescale_diff: '复秤差异',
      loss_amount: '损耗金额',
      anomaly_severity: '异常严重度',
      historical_freq: '历史频次',
      processing_deadline: '处理时限',
      evidence_completeness: '证据完整度',
    };
    return labels[f] || f;
  }
</script>

<div class="page">
  <h2>生成门店整改规则计算</h2>

  <div class="tabs">
    <button class:active={activeTab === 'calculate'} on:click={() => { activeTab = 'calculate'; }}>风险分计算</button>
    <button class:active={activeTab === 'import'} on:click={() => { activeTab = 'import'; }}>批量导入预检</button>
    <button class:active={activeTab === 'rules'} on:click={() => { activeTab = 'rules'; }}>规则配置</button>
  </div>

  {#if activeTab === 'calculate'}
    <div class="calc-layout">
      <div class="calc-form">
        <h3>输入参数</h3>
        <div class="form-row">
          <label>称重条码ID</label>
          <input type="number" bind:value={riskForm.barcode_id} />
        </div>
        <div class="form-row">
          <label>异常小票率 (0-1)</label>
          <input type="number" step="0.01" min="0" max="1" bind:value={riskForm.receipt_anomaly_rate} />
        </div>
        <div class="form-row">
          <label>复秤差异</label>
          <input type="number" step="0.1" bind:value={riskForm.rescale_diff} />
        </div>
        <div class="form-row">
          <label>损耗金额(元)</label>
          <input type="number" step="100" bind:value={riskForm.loss_amount} />
        </div>
        <div class="form-row">
          <label>异常严重度</label>
          <select bind:value={riskForm.anomaly_severity}>
            <option value="low">低</option>
            <option value="medium">中</option>
            <option value="high">高</option>
            <option value="critical">严重</option>
          </select>
        </div>
        <div class="form-row">
          <label>历史频次(30天)</label>
          <input type="number" bind:value={riskForm.historical_freq} />
        </div>
        <div class="form-row">
          <label>证据完整度 (0-1)</label>
          <input type="number" step="0.01" min="0" max="1" bind:value={riskForm.evidence_completeness} />
        </div>
        <button class="btn-primary" on:click={calculateRisk} disabled={riskLoading}>
          {riskLoading ? '计算中...' : '计算风险分'}
        </button>
      </div>

      <div class="calc-result">
        {#if riskResult}
          <h3>计算结果</h3>
          <div class="result-summary">
            <div class="score-display">
              <span class="score-label">风险总分</span>
              <span class="score-value" class:critical={riskResult.priority === 'critical'} class:high={riskResult.priority === 'high'} class:medium={riskResult.priority === 'medium'} class:low={riskResult.priority === 'low'}>
                {riskResult.total_score.toFixed(2)}
              </span>
              <span class="priority-badge priority-{riskResult.priority}">
                {riskResult.priority === 'critical' ? '严重' : riskResult.priority === 'high' ? '高' : riskResult.priority === 'medium' ? '中' : '低'}
              </span>
            </div>
            <div class="recommendation">{riskResult.recommendation}</div>
          </div>

          <h4>得分来源明细</h4>
          <table class="breakdown-table">
            <thead>
              <tr><th>因子</th><th>权重</th><th>原始值</th><th>标准化</th><th>贡献</th></tr>
            </thead>
            <tbody>
              {#each riskResult.score_breakdown as comp}
                <tr>
                  <td>{factorLabel(comp.factor)}</td>
                  <td>{(comp.weight * 100).toFixed(1)}%</td>
                  <td>{comp.raw_value.toFixed(2)}</td>
                  <td>{comp.normalized.toFixed(3)}</td>
                  <td class="contribution">{comp.contribution.toFixed(4)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        {:else}
          <div class="no-result">请输入参数并点击计算</div>
        {/if}
      </div>
    </div>
  {:else if activeTab === 'import'}
    <div class="import-section">
      <h3>批量导入预检</h3>
      <p class="hint">导入数据将校验称重条码、电子秤模板和复秤差异的一致性，失败行进入导入预检表，不允许静默丢弃。</p>
      <button class="btn-primary" on:click={previewImport} disabled={importLoading}>
        {importLoading ? '预检中...' : '执行预检'}
      </button>

      {#if importResult}
        <ImportPreviewTable
          errors={importResult.errors}
          validRows={importResult.valid_rows}
          invalidRows={importResult.invalid_rows}
          totalRows={importResult.total_rows}
          onCommit={commitImport}
          onCancel={() => { importResult = null; }}
        />
      {/if}
    </div>
  {:else}
    <RuleBuilder
      {conditions}
      {weights}
      onConditionsChange={(c) => { conditions = c; }}
      onWeightsChange={(w) => { weights = w; }}
    />
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  h3 { margin: 0 0 12px; font-size: 16px; }
  h4 { margin: 16px 0 8px; font-size: 15px; }
  .tabs { display: flex; gap: 0; margin-bottom: 16px; border-bottom: 2px solid var(--border); }
  .tabs button { padding: 8px 20px; border: none; background: none; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; margin-bottom: -2px; }
  .tabs button.active { color: var(--primary); border-bottom-color: var(--primary); font-weight: 500; }
  .calc-layout { display: flex; gap: 24px; }
  .calc-form { width: 360px; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .calc-result { flex: 1; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .form-row { margin-bottom: 10px; }
  .form-row label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 4px; }
  .form-row input, .form-row select { width: 100%; padding: 6px 10px; border: 1px solid var(--border); border-radius: 4px; font-size: 14px; }
  .btn-primary { padding: 8px 20px; background: var(--primary); color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; margin-top: 8px; }
  .btn-primary:disabled { opacity: 0.5; }
  .result-summary { margin-bottom: 16px; }
  .score-display { display: flex; align-items: center; gap: 12px; margin-bottom: 8px; }
  .score-label { font-size: 14px; color: var(--text-secondary); }
  .score-value { font-size: 36px; font-weight: 700; }
  .score-value.critical { color: #d93025; }
  .score-value.high { color: #e8710a; }
  .score-value.medium { color: #f9ab00; }
  .score-value.low { color: #1e8e3e; }
  .priority-badge { padding: 4px 12px; border-radius: 12px; font-size: 13px; font-weight: 500; }
  .priority-critical { background: #d93025; color: white; }
  .priority-high { background: #e8710a; color: white; }
  .priority-medium { background: #f9ab00; color: #333; }
  .priority-low { background: #1e8e3e; color: white; }
  .recommendation { font-size: 14px; color: var(--text); padding: 8px 12px; background: var(--bg); border-radius: 6px; line-height: 1.5; }
  .breakdown-table { width: 100%; border-collapse: collapse; }
  .breakdown-table th, .breakdown-table td { padding: 8px 10px; text-align: left; border-bottom: 1px solid var(--border); font-size: 13px; }
  .breakdown-table th { background: var(--bg); font-weight: 500; }
  .contribution { font-weight: 500; color: var(--primary); }
  .no-result { text-align: center; padding: 40px; color: var(--text-secondary); }
  .import-section { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .hint { font-size: 13px; color: var(--text-secondary); margin-bottom: 12px; }
</style>
