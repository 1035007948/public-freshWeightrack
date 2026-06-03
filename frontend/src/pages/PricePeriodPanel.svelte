<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import StatusBadge from '../components/StatusBadge.svelte';
  import ChartWidget from '../components/ChartWidget.svelte';
  import type { PricePeriod } from '../types';

  let periods: PricePeriod[] = [];
  let loading = false;
  let severityFilter = '';
  let statusFilter = '';

  onMount(async () => {
    await loadPeriods();
  });

  async function loadPeriods() {
    loading = true;
    try {
      const result = await api.pricePeriods.list({ severity: severityFilter, status: statusFilter, page_size: 50 });
      periods = result.items;
    } catch (e) {}
    loading = false;
  }

  $: severityData = Object.entries(
    periods.reduce((acc, p) => { acc[p.severity] = (acc[p.severity] || 0) + 1; return acc; }, {} as Record<string, number>)
  ).map(([label, value]) => ({ label, value }));

  $: typeData = Object.entries(
    periods.reduce((acc, p) => { acc[p.anomaly_type] = (acc[p.anomaly_type] || 0) + 1; return acc; }, {} as Record<string, number>)
  ).map(([label, value]) => ({ label, value }));
</script>

<div class="page">
  <h2>比对价格档期复核面板</h2>

  <div class="charts-row">
    <ChartWidget title="异常严重度分布" data={severityData} type="bar" />
    <ChartWidget title="异常类型分布" data={typeData} type="pie" />
  </div>

  <div class="filters">
    <select bind:value={severityFilter} on:change={loadPeriods}>
      <option value="">全部严重度</option>
      <option value="low">低</option>
      <option value="medium">中</option>
      <option value="high">高</option>
      <option value="critical">严重</option>
    </select>
    <select bind:value={statusFilter} on:change={loadPeriods}>
      <option value="">全部状态</option>
      <option value="open">待处理</option>
      <option value="pending_review">待复核</option>
      <option value="under_review">复核中</option>
      <option value="closed">已关闭</option>
      <option value="escalated">已升级</option>
    </select>
  </div>

  {#if loading}
    <div class="loading">加载中...</div>
  {:else}
    <table class="data-table">
      <thead>
        <tr><th>异常类型</th><th>严重度</th><th>命中原因</th><th>处理人</th><th>处理时限</th><th>状态</th></tr>
      </thead>
      <tbody>
        {#each periods as pp}
          <tr>
            <td>{pp.anomaly_type}</td>
            <td><StatusBadge status={pp.severity} type="severity" /></td>
            <td class="reason">{pp.hit_reason}</td>
            <td>{pp.handler}</td>
            <td>{pp.deadline ? new Date(pp.deadline).toLocaleString('zh-CN') : '-'}</td>
            <td><StatusBadge status={pp.status} /></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .charts-row { display: flex; gap: 16px; margin-bottom: 16px; }
  .charts-row > * { flex: 1; }
  .filters { display: flex; gap: 8px; margin-bottom: 12px; }
  .filters select { padding: 6px 12px; border: 1px solid var(--border); border-radius: 4px; font-size: 14px; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .reason { max-width: 300px; }
  .loading { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
