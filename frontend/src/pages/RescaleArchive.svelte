<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import StatusBadge from '../components/StatusBadge.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import type { RescaleResult, RuleConfig } from '../types';

  let rescaleResults: RescaleResult[] = [];
  let rules: RuleConfig[] = [];
  let loading = false;
  let activeTab: 'results' | 'rules' = 'results';

  onMount(async () => {
    await loadData();
  });

  async function loadData() {
    loading = true;
    try {
      const [r, ru] = await Promise.all([
        api.rescaleResults.list({ page: 1, page_size: 50 }),
        api.rules.list({ page: 1, page_size: 50 }),
      ]);
      rescaleResults = r.items;
      rules = ru.items;
    } catch (e) {}
    loading = false;
  }

  function exportData() {
    const dataStr = JSON.stringify(rescaleResults, null, 2);
    const blob = new Blob([dataStr], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `rescale_results_${new Date().toISOString().slice(0, 10)}.json`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function importData() {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json,.csv';
    input.onchange = async (e: any) => {
      const file = e.target.files?.[0];
      if (!file) return;
      const text = await file.text();
      try {
        const data = JSON.parse(text);
        console.log('Imported data:', data);
      } catch (err) {
        console.error('Import failed:', err);
      }
    };
    input.click();
  }
</script>

<div class="page">
  <h2>复秤结果归档和导入导出</h2>

  <div class="toolbar">
    <div class="tabs">
      <button class:active={activeTab === 'results'} on:click={() => { activeTab = 'results'; }}>复秤结果</button>
      <button class:active={activeTab === 'rules'} on:click={() => { activeTab = 'rules'; }}>规则配置</button>
    </div>
    <div class="actions">
      <button class="btn-secondary" on:click={importData}>导入</button>
      <button class="btn-primary" on:click={exportData}>导出</button>
    </div>
  </div>

  {#if activeTab === 'results'}
    {#if loading}
      <div class="loading">加载中...</div>
    {:else if rescaleResults.length === 0}
      <EmptyState title="暂无复秤结果" icon="⚖️" />
    {:else}
      <table class="data-table">
        <thead>
          <tr><th>称重条码ID</th><th>操作人</th><th>动作</th><th>前状态</th><th>后状态</th><th>原因</th><th>时间</th></tr>
        </thead>
        <tbody>
          {#each rescaleResults as rs}
            <tr>
              <td>{rs.barcode_id}</td>
              <td>{rs.operator}</td>
              <td>{rs.action}</td>
              <td><StatusBadge status={rs.prev_status} /></td>
              <td><StatusBadge status={rs.next_status} /></td>
              <td class="reason">{rs.reason}</td>
              <td>{new Date(rs.created_at).toLocaleString('zh-CN')}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  {:else}
    {#if loading}
      <div class="loading">加载中...</div>
    {:else if rules.length === 0}
      <EmptyState title="暂无规则配置" icon="📋" />
    {:else}
      <table class="data-table">
        <thead>
          <tr><th>批次号</th><th>导入来源</th><th>校验结果</th><th>错误数</th><th>成功数</th><th>快照版本</th><th>创建时间</th></tr>
        </thead>
        <tbody>
          {#each rules as rule}
            <tr>
              <td class="code">{rule.batch_no}</td>
              <td>{rule.import_source}</td>
              <td><StatusBadge status={rule.check_result === 'passed' ? 'active' : rule.check_result === 'failed' ? 'escalated' : 'pending_review'} /></td>
              <td>{rule.error_count}</td>
              <td>{rule.success_count}</td>
              <td>{rule.snapshot_version}</td>
              <td>{new Date(rule.created_at).toLocaleString('zh-CN')}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
  .tabs { display: flex; gap: 0; border-bottom: 2px solid var(--border); }
  .tabs button { padding: 8px 16px; border: none; background: none; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; margin-bottom: -2px; }
  .tabs button.active { color: var(--primary); border-bottom-color: var(--primary); font-weight: 500; }
  .actions { display: flex; gap: 8px; }
  .btn-primary { padding: 6px 16px; background: var(--primary); color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; }
  .btn-secondary { padding: 6px 16px; background: var(--surface); border: 1px solid var(--border); border-radius: 4px; cursor: pointer; font-size: 14px; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .code { font-family: monospace; color: var(--primary); }
  .reason { max-width: 200px; }
  .loading { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
