<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import EvidenceTimeline from '../components/EvidenceTimeline.svelte';
  import ChartWidget from '../components/ChartWidget.svelte';
  import type { LossRecord, AuditLog } from '../types';

  let lossRecords: LossRecord[] = [];
  let auditLogs: AuditLog[] = [];
  let loading = false;

  onMount(async () => {
    loading = true;
    try {
      const [l, a] = await Promise.all([
        api.lossRecords.list({}),
        api.auditLogs.list({ page: 1, page_size: 30 }),
      ]);
      lossRecords = l.items;
      auditLogs = a.items;
    } catch (e) {}
    loading = false;
  });

  $: trendData = lossRecords.map(lr => ({
    label: lr.metric_name.replace('损耗率', '').replace('类', ''),
    value: lr.current_value - lr.target_value,
  }));
</script>

<div class="page">
  <h2>追踪损耗原因历史与证据时间线</h2>

  <div class="layout">
    <div class="main-panel">
      <h3>损耗偏差分析 (当前值 - 目标值)</h3>
      <ChartWidget data={trendData} type="bar" onDrillDown={(label) => console.log('drill:', label)} />

      <h3>损耗记录明细</h3>
      {#if lossRecords.length > 0}
        <table class="data-table">
          <thead>
            <tr><th>指标</th><th>周期</th><th>当前值</th><th>目标值</th><th>偏差</th><th>趋势</th><th>说明</th></tr>
          </thead>
          <tbody>
            {#each lossRecords as lr}
              <tr>
                <td>{lr.metric_name}</td>
                <td>{lr.period}</td>
                <td>{lr.current_value}%</td>
                <td>{lr.target_value}%</td>
                <td class:positive={lr.current_value <= lr.target_value} class:negative={lr.current_value > lr.target_value}>
                  {(lr.current_value - lr.target_value > 0 ? '+' : '') + (lr.current_value - lr.target_value).toFixed(1)}%
                </td>
                <td>{lr.trend === 'up' ? '↑ 上升' : lr.trend === 'down' ? '↓ 下降' : '→ 平稳'}</td>
                <td class="explanation">{lr.explanation}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {:else}
        <div class="empty">暂无损耗记录</div>
      {/if}
    </div>

    <div class="side-panel">
      <h3>证据时间线</h3>
      <EvidenceTimeline logs={auditLogs} loading={loading} />
    </div>
  </div>
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  h3 { margin: 0 0 12px; font-size: 16px; }
  .layout { display: flex; gap: 16px; }
  .main-panel { flex: 1; }
  .side-panel { width: 360px; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; margin-top: 12px; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .positive { color: var(--success); font-weight: 500; }
  .negative { color: var(--danger); font-weight: 500; }
  .explanation { max-width: 300px; color: var(--text-secondary); font-size: 13px; }
  .empty { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
