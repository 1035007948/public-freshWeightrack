<script lang="ts">
  import { detailDrawer } from '../stores/drawer';
  import { api } from '../api/client';

  let open = false;
  let loading = false;
  let data: any = null;
  let entityType: string | null = null;

  detailDrawer.subscribe(s => {
    open = s.open;
    loading = s.loading;
    data = s.data;
    entityType = s.entityType;
    if (s.open && s.loading && s.entityId && s.entityType) {
      loadData(s.entityType, s.entityId);
    }
  });

  async function loadData(type: string, id: number) {
    try {
      if (type === 'barcode') {
        const result = await api.barcodes.get(id);
        detailDrawer.setData(result);
      }
    } catch (e) {
      detailDrawer.setData(null);
    }
  }

  function close() {
    detailDrawer.close();
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') close();
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if open}
  <div class="drawer-overlay" on:click={close} on:keydown={handleKeydown}>
    <div class="drawer" on:click|stopPropagation>
      <div class="drawer-header">
        <h3>{entityType === 'barcode' ? '称重条码详情' : entityType === 'anomaly' ? '异常记录详情' : '详情'}</h3>
        <button class="close-btn" on:click={close}>✕</button>
      </div>
      <div class="drawer-body">
        {#if loading}
          <div class="loading">加载中...</div>
        {:else if data}
          {#if entityType === 'barcode'}
            <div class="detail-section">
              <div class="detail-row"><span class="label">编号</span><span class="value">{data.code}</span></div>
              <div class="detail-row"><span class="label">名称</span><span class="value">{data.name}</span></div>
              <div class="detail-row"><span class="label">负责人</span><span class="value">{data.responsible_person}</span></div>
              <div class="detail-row"><span class="label">状态</span><span class="value">{data.status}</span></div>
              <div class="detail-row"><span class="label">创建时间</span><span class="value">{new Date(data.created_at).toLocaleString('zh-CN')}</span></div>
            </div>
            {#if data.skus && data.skus.length > 0}
              <h4>关联SKU</h4>
              <table class="detail-table">
                <thead><tr><th>编号</th><th>类型</th><th>批次</th><th>优先级</th><th>状态</th></tr></thead>
                <tbody>
                  {#each data.skus as sku}
                    <tr><td>{sku.code}</td><td>{sku.type}</td><td>{sku.batch}</td><td>{sku.priority}</td><td>{sku.status}</td></tr>
                  {/each}
                </tbody>
              </table>
            {/if}
            {#if data.price_periods && data.price_periods.length > 0}
              <h4>价格档期</h4>
              <table class="detail-table">
                <thead><tr><th>异常类型</th><th>严重度</th><th>处理人</th><th>状态</th></tr></thead>
                <tbody>
                  {#each data.price_periods as pp}
                    <tr><td>{pp.anomaly_type}</td><td>{pp.severity}</td><td>{pp.handler}</td><td>{pp.status}</td></tr>
                  {/each}
                </tbody>
              </table>
            {/if}
            {#if data.rescale_results && data.rescale_results.length > 0}
              <h4>复秤记录</h4>
              <table class="detail-table">
                <thead><tr><th>操作人</th><th>动作</th><th>前状态</th><th>后状态</th><th>原因</th></tr></thead>
                <tbody>
                  {#each data.rescale_results as rs}
                    <tr><td>{rs.operator}</td><td>{rs.action}</td><td>{rs.prev_status}</td><td>{rs.next_status}</td><td>{rs.reason}</td></tr>
                  {/each}
                </tbody>
              </table>
            {/if}
          {:else}
            <div class="detail-section">
              {#each Object.entries(data) as [key, value]}
                <div class="detail-row"><span class="label">{key}</span><span class="value">{String(value)}</span></div>
              {/each}
            </div>
          {/if}
        {:else}
          <div class="no-data">暂无数据</div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .drawer-overlay { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.3); z-index: 1000; display: flex; justify-content: flex-end; }
  .drawer { width: 560px; max-width: 90vw; background: var(--surface); height: 100vh; overflow-y: auto; box-shadow: -2px 0 8px rgba(0,0,0,0.1); }
  .drawer-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border); }
  .drawer-header h3 { margin: 0; font-size: 18px; }
  .close-btn { background: none; border: none; font-size: 18px; cursor: pointer; color: var(--text-secondary); }
  .drawer-body { padding: 20px; }
  .detail-section { margin-bottom: 20px; }
  .detail-row { display: flex; padding: 8px 0; border-bottom: 1px solid var(--border); }
  .detail-row .label { width: 100px; color: var(--text-secondary); font-size: 14px; }
  .detail-row .value { flex: 1; font-size: 14px; }
  .detail-table { width: 100%; border-collapse: collapse; margin: 8px 0; font-size: 13px; }
  .detail-table th, .detail-table td { padding: 6px 8px; border: 1px solid var(--border); text-align: left; }
  .detail-table th { background: var(--bg); font-weight: 500; }
  .loading, .no-data { text-align: center; padding: 40px; color: var(--text-secondary); }
  h4 { margin: 16px 0 8px; font-size: 15px; color: var(--text); }
</style>
