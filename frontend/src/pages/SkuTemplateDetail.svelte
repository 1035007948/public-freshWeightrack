<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import AdvancedFilterBar from '../components/AdvancedFilterBar.svelte';
  import StatusBadge from '../components/StatusBadge.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import type { FreshSKU, ScaleTemplate } from '../types';

  let skus: FreshSKU[] = [];
  let templates: ScaleTemplate[] = [];
  let skuTotal = 0;
  let templateTotal = 0;
  let loading = false;
  let activeTab: 'skus' | 'templates' = 'skus';

  const skuTypeOptions = [
    { value: '水果', label: '水果' },
    { value: '蔬菜', label: '蔬菜' },
    { value: '肉禽', label: '肉禽' },
    { value: '水产', label: '水产' },
    { value: '蛋奶', label: '蛋奶' },
    { value: '粮油', label: '粮油' },
  ];

  onMount(async () => {
    await loadData();
  });

  async function loadData() {
    loading = true;
    try {
      const [skuResult, tmplResult] = await Promise.all([
        api.skus.list({ page: 1, page_size: 50 }),
        api.scaleTemplates.list({}),
      ]);
      skus = skuResult.items;
      skuTotal = skuResult.total;
      templates = tmplResult.items;
      templateTotal = tmplResult.total;
    } catch (e) {}
    loading = false;
  }

  function isExpired(expiredAt: string | null): boolean {
    if (!expiredAt) return false;
    return new Date(expiredAt) < new Date();
  }
</script>

<div class="page">
  <h2>生鲜SKU与电子秤模板明细</h2>

  <div class="tabs">
    <button class:active={activeTab === 'skus'} on:click={() => { activeTab = 'skus'; }}>生鲜SKU ({skuTotal})</button>
    <button class:active={activeTab === 'templates'} on:click={() => { activeTab = 'templates'; }}>电子秤模板 ({templateTotal})</button>
  </div>

  {#if activeTab === 'skus'}
    <div class="tab-content">
      {#if loading}
        <div class="loading">加载中...</div>
      {:else if skus.length === 0}
        <EmptyState title="暂无SKU数据" icon="📦" />
      {:else}
        <table class="data-table">
          <thead>
            <tr><th>编号</th><th>类型</th><th>批次</th><th>优先级</th><th>备注</th><th>状态</th></tr>
          </thead>
          <tbody>
            {#each skus as sku}
              <tr>
                <td class="code">{sku.code}</td>
                <td>{sku.type}</td>
                <td>{sku.batch}</td>
                <td>{sku.priority}</td>
                <td class="remark">{sku.remark}</td>
                <td><StatusBadge status={sku.status} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    </div>
  {:else}
    <div class="tab-content">
      {#if loading}
        <div class="loading">加载中...</div>
      {:else if templates.length === 0}
        <EmptyState title="暂无模板数据" icon="⚖️" />
      {:else}
        <table class="data-table">
          <thead>
            <tr><th>规则编码</th><th>阈值</th><th>权重</th><th>生效时间</th><th>失效时间</th><th>说明</th><th>状态</th></tr>
          </thead>
          <tbody>
            {#each templates as tmpl}
              <tr class:expired-row={isExpired(tmpl.expired_at)}>
                <td class="code">{tmpl.rule_code}</td>
                <td>{tmpl.threshold}</td>
                <td>{tmpl.weight}</td>
                <td>{new Date(tmpl.effective_at).toLocaleDateString('zh-CN')}</td>
                <td>{tmpl.expired_at ? new Date(tmpl.expired_at).toLocaleDateString('zh-CN') : '永久'}</td>
                <td class="remark">{tmpl.description}</td>
                <td>{isExpired(tmpl.expired_at) ? '⚠️ 已过期' : '✅ 有效'}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    </div>
  {/if}
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .tabs { display: flex; gap: 0; margin-bottom: 16px; border-bottom: 2px solid var(--border); }
  .tabs button { padding: 8px 20px; border: none; background: none; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; margin-bottom: -2px; }
  .tabs button.active { color: var(--primary); border-bottom-color: var(--primary); font-weight: 500; }
  .data-table { width: 100%; border-collapse: collapse; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .data-table th, .data-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border); font-size: 14px; }
  .data-table th { background: var(--bg); font-weight: 500; font-size: 13px; color: var(--text-secondary); }
  .data-table tr:hover { background: var(--bg); }
  .code { font-family: monospace; color: var(--primary); }
  .remark { max-width: 300px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .expired-row { background: #fef7e0; }
  .loading { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
