<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import MetricCard from '../components/MetricCard.svelte';
  import ChartWidget from '../components/ChartWidget.svelte';
  import HeatmapGrid from '../components/HeatmapGrid.svelte';
  import type { MetricsSummary, LossRecord } from '../types';

  let metrics: MetricsSummary | null = null;
  let lossRecords: LossRecord[] = [];
  let loading = false;

  onMount(async () => {
    loading = true;
    try {
      const [m, l] = await Promise.all([
        api.metrics.summary(),
        api.lossRecords.list({}),
      ]);
      metrics = m;
      lossRecords = l.items;
    } catch (e) {}
    loading = false;
  });

  $: lossChartData = lossRecords.map(l => ({
    label: l.metric_name.replace('损耗率', ''),
    value: l.current_value,
  }));

  $: heatmapRows = ['水果', '蔬菜', '肉禽', '水产', '蛋奶', '粮油'];
  $: heatmapCols = ['1月', '2月', '3月', '4月', '5月', '6月'];
  $: heatmapData = [
    { row: 0, col: 0, value: 2.1 }, { row: 0, col: 1, value: 2.5 }, { row: 0, col: 2, value: 3.2 },
    { row: 0, col: 3, value: 3.8 }, { row: 0, col: 4, value: 3.5 }, { row: 0, col: 5, value: 3.1 },
    { row: 1, col: 0, value: 4.2 }, { row: 1, col: 1, value: 3.8 }, { row: 1, col: 2, value: 4.5 },
    { row: 1, col: 3, value: 5.0 }, { row: 1, col: 4, value: 4.8 }, { row: 1, col: 5, value: 4.1 },
    { row: 2, col: 0, value: 1.5 }, { row: 2, col: 1, value: 1.8 }, { row: 2, col: 2, value: 2.1 },
    { row: 2, col: 3, value: 2.3 }, { row: 2, col: 4, value: 2.0 }, { row: 2, col: 5, value: 1.9 },
    { row: 3, col: 0, value: 3.5 }, { row: 3, col: 1, value: 4.0 }, { row: 3, col: 2, value: 4.8 },
    { row: 3, col: 3, value: 5.2 }, { row: 3, col: 4, value: 4.9 }, { row: 3, col: 5, value: 4.3 },
    { row: 4, col: 0, value: 0.8 }, { row: 4, col: 1, value: 1.0 }, { row: 4, col: 2, value: 1.2 },
    { row: 4, col: 3, value: 1.1 }, { row: 4, col: 4, value: 1.0 }, { row: 4, col: 5, value: 0.9 },
    { row: 5, col: 0, value: 0.5 }, { row: 5, col: 1, value: 0.6 }, { row: 5, col: 2, value: 0.7 },
    { row: 5, col: 3, value: 0.8 }, { row: 5, col: 4, value: 0.7 }, { row: 5, col: 5, value: 0.6 },
  ];
</script>

<div class="page">
  <h2>异常小票率指标分析</h2>

  {#if metrics}
    <div class="metrics-row">
      <MetricCard title="异常率" value={`${(metrics.anomaly_rate * 100).toFixed(1)}%`} variant={metrics.anomaly_rate > 0.3 ? 'danger' : 'warning'} trend={metrics.anomaly_rate > 0.2 ? 'up' : 'down'} />
      <MetricCard title="平均复秤差异" value={metrics.avg_rescale_diff.toFixed(2)} variant="default" />
      <MetricCard title="总损耗金额" value={`¥${metrics.total_loss.toFixed(0)}`} variant="danger" trend="up" />
      <MetricCard title="活跃异常数" value={metrics.active_anomalies} variant="warning" />
    </div>
  {/if}

  <div class="charts-row">
    <ChartWidget title="各类别损耗率" data={lossChartData} type="bar" onDrillDown={(label) => console.log('drill:', label)} />
    <ChartWidget title="异常趋势" data={metrics?.trend_data.map(t => ({ label: t.date, value: t.value })) || []} type="line" />
  </div>

  <h3>容量热力格 - 各品类月度损耗率(%)</h3>
  <HeatmapGrid rows={heatmapRows} cols={heatmapCols} data={heatmapData} maxValue={6} onCellClick={(r, c) => console.log('cell:', r, c)} />

  {#if lossRecords.length > 0}
    <h3>损耗指标明细</h3>
    <table class="data-table">
      <thead>
        <tr><th>指标名称</th><th>统计周期</th><th>当前值</th><th>目标值</th><th>趋势</th><th>说明</th></tr>
      </thead>
      <tbody>
        {#each lossRecords as lr}
          <tr>
            <td>{lr.metric_name}</td>
            <td>{lr.period}</td>
            <td>{lr.current_value}%</td>
            <td>{lr.target_value}%</td>
            <td>{lr.trend === 'up' ? '↑' : lr.trend === 'down' ? '↓' : '→'}</td>
            <td class="explanation">{lr.explanation}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  h3 { margin: 16px 0 8px; font-size: 16px; }
  .metrics-row { display: flex; gap: 12px; margin-bottom: 20px; flex-wrap: wrap; }
  .charts-row { display: flex; gap: 16px; margin-bottom: 20px; }
  .charts-row > * { flex: 1; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .explanation { max-width: 400px; color: var(--text-secondary); font-size: 13px; }
</style>
