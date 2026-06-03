<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import { anomalySelection, selectedAnomalyIds } from '../stores/selection';
  import StatusBadge from '../components/StatusBadge.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import type { AnomalyRecord } from '../types';

  let anomalies: AnomalyRecord[] = [];
  let total = 0;
  let loading = false;
  let statusFilter = '';
  let keywordFilter = '';

  onMount(async () => {
    await loadAnomalies();
  });

  async function loadAnomalies() {
    loading = true;
    try {
      const result = await api.exceptions.list({ status: statusFilter, keyword: keywordFilter, page_size: 50 });
      anomalies = result.items;
      total = result.total;
    } catch (e) {}
    loading = false;
  }

  function toggleSelect(item: AnomalyRecord) {
    anomalySelection.toggle(item);
  }

  function getTriageGroup(item: AnomalyRecord): string {
    if (item.status === 'escalated') return '紧急';
    if (item.status === 'under_review') return '处理中';
    if (item.status === 'pending_review') return '待分诊';
    if (item.status === 'open') return '新上报';
    return '已处理';
  }

  $: triagedAnomalies = anomalies.reduce((acc, item) => {
    const group = getTriageGroup(item);
    if (!acc[group]) acc[group] = [];
    acc[group].push(item);
    return acc;
  }, {} as Record<string, AnomalyRecord[]>);

  const groupOrder = ['紧急', '新上报', '待分诊', '处理中', '已处理'];
  const groupColors: Record<string, string> = {
    '紧急': '#d93025',
    '新上报': '#f9ab00',
    '待分诊': '#1a73e8',
    '处理中': '#7b1fa2',
    '已处理': '#1e8e3e',
  };
</script>

<div class="page">
  <h2>条码价签不一致异常分诊队列</h2>

  <div class="filters">
    <input type="text" placeholder="搜索编号/名称..." bind:value={keywordFilter} on:keyup={() => loadAnomalies()} />
    <select bind:value={statusFilter} on:change={loadAnomalies}>
      <option value="">全部状态</option>
      <option value="open">待处理</option>
      <option value="pending_review">待复核</option>
      <option value="under_review">复核中</option>
      <option value="escalated">已升级</option>
      <option value="closed">已关闭</option>
    </select>
  </div>

  {#if loading}
    <div class="loading">加载中...</div>
  {:else if anomalies.length === 0}
    <EmptyState title="暂无异常记录" description="当前无条码价签不一致异常" icon="🔍" />
  {:else}
    <div class="triage-board">
      {#each groupOrder as group}
        {@const items = triagedAnomalies[group] || []}
        <div class="triage-column">
          <div class="column-header" style="border-top: 3px solid {groupColors[group]}">
            <span class="column-title">{group}</span>
            <span class="column-count">{items.length}</span>
          </div>
          <div class="column-body">
            {#each items as item}
              <div class="triage-card" class:selected={$selectedAnomalyIds.includes(item.id)} on:click={() => toggleSelect(item)}>
                <div class="card-header">
                  <span class="card-code">{item.code}</span>
                  <StatusBadge status={item.status} />
                </div>
                <div class="card-name">{item.name}</div>
                <div class="card-footer">
                  <span>{item.responsible_person}</span>
                  <span>{new Date(item.updated_at).toLocaleDateString('zh-CN')}</span>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .filters { display: flex; gap: 8px; margin-bottom: 16px; }
  .filters input { padding: 6px 12px; border: 1px solid var(--border); border-radius: 4px; min-width: 200px; }
  .filters select { padding: 6px 12px; border: 1px solid var(--border); border-radius: 4px; }
  .triage-board { display: flex; gap: 12px; overflow-x: auto; min-height: 500px; }
  .triage-column { min-width: 240px; flex: 1; background: var(--bg); border-radius: 8px; overflow: hidden; }
  .column-header { padding: 10px 12px; background: var(--surface); display: flex; justify-content: space-between; align-items: center; }
  .column-title { font-weight: 600; font-size: 14px; }
  .column-count { background: var(--border); padding: 1px 8px; border-radius: 10px; font-size: 12px; }
  .column-body { padding: 8px; display: flex; flex-direction: column; gap: 6px; }
  .triage-card { background: var(--surface); border: 1px solid var(--border); border-radius: 6px; padding: 10px; cursor: pointer; transition: all 0.2s; }
  .triage-card:hover { box-shadow: 0 2px 6px rgba(0,0,0,0.08); }
  .triage-card.selected { border-color: var(--primary); background: #e8f0fe; }
  .card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px; }
  .card-code { font-family: monospace; font-size: 12px; color: var(--primary); }
  .card-name { font-size: 13px; font-weight: 500; margin-bottom: 6px; }
  .card-footer { display: flex; justify-content: space-between; font-size: 11px; color: var(--text-secondary); }
  .loading { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
