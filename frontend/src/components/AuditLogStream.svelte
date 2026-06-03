<script lang="ts">
  import type { AuditLog } from '../types';
  import { onMount } from 'svelte';
  import { api } from '../api/client';

  export let entityType: string = '';
  export let entityId: number = 0;
  export let autoRefresh: boolean = false;

  let logs: AuditLog[] = [];
  let loading = false;

  async function loadLogs() {
    loading = true;
    try {
      const result = await api.auditLogs.list({ entity_type: entityType, entity_id: entityId, page: 1, page_size: 50 });
      logs = result.items;
    } catch (e) {
      logs = [];
    }
    loading = false;
  }

  onMount(() => {
    loadLogs();
  });

  function formatTime(t: string): string {
    return new Date(t).toLocaleString('zh-CN');
  }

  $: if (entityType && entityId) loadLogs();
</script>

<div class="audit-stream">
  <div class="stream-header">
    <span>操作日志</span>
    <button class="refresh-btn" on:click={loadLogs}>刷新</button>
  </div>
  <div class="stream-body">
    {#if loading}
      <div class="stream-loading">加载中...</div>
    {:else if logs.length === 0}
      <div class="stream-empty">暂无日志</div>
    {:else}
      {#each logs as log}
        <div class="stream-item">
          <span class="stream-time">{formatTime(log.created_at)}</span>
          <span class="stream-action">{log.action}</span>
          <span class="stream-detail">
            {log.prev_status} → {log.next_status}
            {#if log.operator} ({log.operator}){/if}
          </span>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .audit-stream { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .stream-header { display: flex; justify-content: space-between; align-items: center; padding: 8px 12px; background: var(--bg); border-bottom: 1px solid var(--border); font-size: 14px; font-weight: 500; }
  .refresh-btn { background: none; border: 1px solid var(--border); border-radius: 4px; padding: 2px 8px; font-size: 12px; cursor: pointer; }
  .stream-body { max-height: 300px; overflow-y: auto; }
  .stream-item { display: flex; gap: 8px; padding: 6px 12px; border-bottom: 1px solid var(--border); font-size: 12px; align-items: center; }
  .stream-item:hover { background: var(--bg); }
  .stream-time { color: var(--text-secondary); min-width: 140px; }
  .stream-action { color: var(--primary); font-weight: 500; min-width: 80px; }
  .stream-detail { color: var(--text-secondary); }
  .stream-loading, .stream-empty { padding: 20px; text-align: center; color: var(--text-secondary); font-size: 13px; }
</style>
