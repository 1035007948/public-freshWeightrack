<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/client';
  import StatusBadge from '../components/StatusBadge.svelte';
  import DiffViewer from '../components/DiffViewer.svelte';
  import AuditLogStream from '../components/AuditLogStream.svelte';
  import type { WeighingBarcode, BarcodeDetail } from '../types';

  let barcodes: WeighingBarcode[] = [];
  let selectedBarcode: BarcodeDetail | null = null;
  let loading = false;
  let reviewReason = '';
  let reviewOperator = '当前用户';

  onMount(async () => {
    await loadPending();
  });

  async function loadPending() {
    loading = true;
    try {
      const result = await api.barcodes.list({ status: 'pending_review', page_size: 50 });
      barcodes = result.items;
    } catch (e) {}
    loading = false;
  }

  async function selectForReview(id: number) {
    try {
      selectedBarcode = await api.barcodes.get(id);
    } catch (e) {}
  }

  async function approveReview() {
    if (!selectedBarcode || !reviewReason) return;
    try {
      await api.barcodes.transitionStatus(selectedBarcode.id, {
        next_status: 'under_review',
        operator: reviewOperator,
        reason: reviewReason,
      });
      selectedBarcode = null;
      reviewReason = '';
      await loadPending();
    } catch (e) {}
  }

  async function rejectReview() {
    if (!selectedBarcode || !reviewReason) return;
    try {
      await api.barcodes.transitionStatus(selectedBarcode.id, {
        next_status: 'active',
        operator: reviewOperator,
        reason: reviewReason,
      });
      selectedBarcode = null;
      reviewReason = '';
      await loadPending();
    } catch (e) {}
  }
</script>

<div class="page">
  <h2>复核称重条码工作区</h2>

  <div class="workspace">
    <div class="queue-panel">
      <h3>待复核队列 ({barcodes.length})</h3>
      {#if loading}
        <div class="loading">加载中...</div>
      {:else if barcodes.length === 0}
        <div class="empty">暂无待复核条码</div>
      {:else}
        <div class="queue-list">
          {#each barcodes as bc}
            <div class="queue-item" class:active={selectedBarcode?.id === bc.id} on:click={() => selectForReview(bc.id)}>
              <div class="queue-item-header">
                <span class="code">{bc.code}</span>
                <StatusBadge status={bc.status} />
              </div>
              <div class="queue-item-name">{bc.name}</div>
              <div class="queue-item-person">负责人: {bc.responsible_person}</div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <div class="review-panel">
      {#if selectedBarcode}
        <h3>{selectedBarcode.code} - {selectedBarcode.name}</h3>
        <div class="review-detail">
          <div class="detail-row"><span>负责人</span><span>{selectedBarcode.responsible_person}</span></div>
          <div class="detail-row"><span>状态</span><StatusBadge status={selectedBarcode.status} /></div>
          <div class="detail-row"><span>创建时间</span><span>{new Date(selectedBarcode.created_at).toLocaleString('zh-CN')}</span></div>
        </div>

        {#if selectedBarcode.skus && selectedBarcode.skus.length > 0}
          <h4>关联SKU</h4>
          {#each selectedBarcode.skus as sku}
            <div class="sku-item">
              <span>{sku.code}</span><span>{sku.type}</span><span>优先级: {sku.priority}</span>
            </div>
          {/each}
        {/if}

        {#if selectedBarcode.rescale_results && selectedBarcode.rescale_results.length > 0}
          <h4>复秤记录</h4>
          <DiffViewer
            left={selectedBarcode.rescale_results.map(r => ({ label: '前状态', value: r.prev_status }))}
            right={selectedBarcode.rescale_results.map(r => ({ label: '后状态', value: r.next_status }))}
            leftTitle="变更前"
            rightTitle="变更后"
          />
        {/if}

        <div class="review-form">
          <h4>复核操作</h4>
          <div class="form-row">
            <label>操作人</label>
            <input type="text" bind:value={reviewOperator} />
          </div>
          <div class="form-row">
            <label>复核原因</label>
            <textarea bind:value={reviewReason} placeholder="请输入复核原因..."></textarea>
          </div>
          <div class="form-actions">
            <button class="btn-approve" on:click={approveReview} disabled={!reviewReason}>通过复核</button>
            <button class="btn-reject" on:click={rejectReview} disabled={!reviewReason}>退回</button>
          </div>
        </div>

        <AuditLogStream entityType="weighing_barcode" entityId={selectedBarcode.id} />
      {:else}
        <div class="no-selection">请从左侧队列选择待复核条码</div>
      {/if}
    </div>
  </div>
</div>

<style>
  .page { padding: 20px; }
  h2 { margin: 0 0 16px; font-size: 22px; }
  .workspace { display: flex; gap: 16px; min-height: 600px; }
  .queue-panel { width: 320px; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 12px; overflow-y: auto; }
  .queue-panel h3 { margin: 0 0 12px; font-size: 16px; }
  .queue-list { display: flex; flex-direction: column; gap: 8px; }
  .queue-item { padding: 10px; border: 1px solid var(--border); border-radius: 6px; cursor: pointer; transition: all 0.2s; }
  .queue-item:hover { border-color: var(--primary); }
  .queue-item.active { border-color: var(--primary); background: #e8f0fe; }
  .queue-item-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px; }
  .code { font-family: monospace; font-size: 13px; color: var(--primary); }
  .queue-item-name { font-size: 14px; font-weight: 500; }
  .queue-item-person { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }
  .review-panel { flex: 1; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; overflow-y: auto; }
  .review-panel h3 { margin: 0 0 12px; }
  .review-detail { margin-bottom: 16px; }
  .detail-row { display: flex; justify-content: space-between; padding: 6px 0; border-bottom: 1px solid var(--border); font-size: 14px; }
  h4 { margin: 12px 0 8px; font-size: 15px; }
  .sku-item { display: flex; gap: 12px; padding: 4px 0; font-size: 13px; }
  .review-form { margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--border); }
  .form-row { margin-bottom: 8px; }
  .form-row label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 4px; }
  .form-row input, .form-row textarea { width: 100%; padding: 6px 10px; border: 1px solid var(--border); border-radius: 4px; font-size: 14px; }
  .form-row textarea { min-height: 60px; resize: vertical; }
  .form-actions { display: flex; gap: 8px; margin-top: 8px; }
  .btn-approve { padding: 6px 16px; background: var(--success); color: white; border: none; border-radius: 4px; cursor: pointer; }
  .btn-approve:disabled { opacity: 0.5; }
  .btn-reject { padding: 6px 16px; background: var(--danger); color: white; border: none; border-radius: 4px; cursor: pointer; }
  .btn-reject:disabled { opacity: 0.5; }
  .loading, .empty, .no-selection { text-align: center; padding: 40px; color: var(--text-secondary); }
</style>
