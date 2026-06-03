<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import { barcodeFilters, barcodeStore } from '../stores/filter';
  import { barcodeSelection, selectedBarcodeIds } from '../stores/selection';
  import { detailDrawer } from '../stores/drawer';
  import AdvancedFilterBar from '../components/AdvancedFilterBar.svelte';
  import BatchActionToolbar from '../components/BatchActionToolbar.svelte';
  import StatusBadge from '../components/StatusBadge.svelte';
  import MetricCard from '../components/MetricCard.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import DetailDrawer from '../components/DetailDrawer.svelte';
  import type { WeighingBarcode, MetricsSummary, ListQueryParams } from '../types';

  let metrics: MetricsSummary | null = null;
  let barcodes: WeighingBarcode[] = [];
  let total = 0;
  let page = 1;
  let pageSize = 20;
  let loading = false;

  const statusOptions = [
    { value: 'active', label: '正常' },
    { value: 'pending_review', label: '待复核' },
    { value: 'under_review', label: '复核中' },
    { value: 'closed', label: '已关闭' },
    { value: 'escalated', label: '已升级' },
    { value: 'inactive', label: '停用' },
  ];

  onMount(async () => {
    await loadMetrics();
    await loadBarcodes();
  });

  async function loadMetrics() {
    try {
      metrics = await api.metrics.summary();
    } catch (e) {}
  }

  async function loadBarcodes(params?: ListQueryParams) {
    loading = true;
    try {
      const result = await api.barcodes.list(params || { page, page_size: pageSize });
      barcodes = result.items;
      total = result.total;
      page = result.page || page;
    } catch (e) {}
    loading = false;
  }

  function handleFilter(filters: ListQueryParams) {
    page = filters.page || 1;
    pageSize = filters.page_size || 20;
    loadBarcodes(filters);
  }

  function toggleSelect(bc: WeighingBarcode) {
    barcodeSelection.toggle(bc);
  }

  function openDetail(id: number) {
    detailDrawer.openBarcode(id);
  }

  async function batchReview() {
    try {
      const result = await api.barcodes.batchReview({
        ids: $selectedBarcodeIds,
        action: 'review',
        operator: '当前用户',
        reason: '批量复核',
      });
      barcodeSelection.clearAll();
      await loadBarcodes();
    } catch (e) {}
  }


</script>

<div class="page">
  <h2>称重条码总览</h2>

  {#if metrics}
    <div class="metrics-row">
      <MetricCard title="称重条码总数" value={metrics.total_barcodes} variant="default" />
      <MetricCard title="活跃异常" value={metrics.active_anomalies} variant="danger" trend="up" />
      <MetricCard title="待复核" value={metrics.pending_review} variant="warning" />
      <MetricCard title="今日已解决" value={metrics.resolved_today} variant="success" />
      <MetricCard title="异常率" value={`${(metrics.anomaly_rate * 100).toFixed(1)}%`} variant={metrics.anomaly_rate > 0.3 ? 'danger' : 'warning'} />
      <MetricCard title="总损耗金额" value={`¥${metrics.total_loss.toFixed(0)}`} variant="danger" />
    </div>
  {/if}

  <AdvancedFilterBar {statusOptions} onFilter={handleFilter} />

  <BatchActionToolbar
    selectedCount={$selectedBarcodeIds.length}
    totalCount={barcodes.length}
    actions={[
      { key: 'review', label: '批量复核', variant: 'primary' },
      { key: 'export', label: '导出' },
    ]}
    onAction={(key) => { if (key === 'review') batchReview(); }}
  />

  {#if loading}
    <div class="loading">加载中...</div>
  {:else if barcodes.length === 0}
    <EmptyState title="暂无称重条码" description="请先初始化seed数据" icon="🏷️" />
  {:else}
    <table class="data-table">
      <thead>
        <tr>
          <th><input type="checkbox" on:change={(e) => e.target.checked ? barcodeSelection.selectAll(barcodes) : barcodeSelection.clearAll()} /></th>
          <th>编号</th>
          <th>名称</th>
          <th>负责人</th>
          <th>状态</th>
          <th>更新时间</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {#each barcodes as bc}
          <tr class:selected={$selectedBarcodeIds.includes(bc.id)}>
            <td><input type="checkbox" checked={$selectedBarcodeIds.includes(bc.id)} on:change={() => toggleSelect(bc)} /></td>
            <td class="code">{bc.code}</td>
            <td>{bc.name}</td>
            <td>{bc.responsible_person}</td>
            <td><StatusBadge status={bc.status} /></td>
            <td>{new Date(bc.updated_at).toLocaleString('zh-CN')}</td>
            <td><button class="link-btn" on:click={() => openDetail(bc.id)}>详情</button></td>
          </tr>
        {/each}
      </tbody>
    </table>
    <div class="pagination">
      <span>共 {total} 条</span>
      <button disabled={page <= 1} on:click={() => { page--; loadBarcodes({ page, page_size: pageSize }); }}>上一页</button>
      <span>第 {page} 页</span>
      <button disabled={page * pageSize >= total} on:click={() => { page++; loadBarcodes({ page, page_size: pageSize }); }}>下一页</button>
    </div>
  {/if}
</div>

<DetailDrawer />

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .metrics-row { display: flex; gap: 12px; margin-bottom: 20px; flex-wrap: wrap; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .data-table tr.selected { background: #e8f0fe; }
  .data-table tr:hover { background: var(--bg); }
  .code { font-family: monospace; color: var(--primary); }
  .link-btn { background: none; border: none; color: var(--primary); cursor: pointer; font-size: 13px; }
  .link-btn:hover { text-decoration: underline; }
  .pagination { display: flex; align-items: center; gap: 12px; margin-top: 12px; font-size: 14px; }
  .pagination button { padding: 4px 12px; border: 1px solid var(--border); border-radius: 4px; background: var(--surface); cursor: pointer; }
  .pagination button:disabled { opacity: 0.5; cursor: not-allowed; }
  .loading { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
