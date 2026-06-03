<script lang="ts">
  import type { AuditLog } from '../types';

  export let logs: AuditLog[] = [];
  export let loading: boolean = false;

  function formatTime(t: string): string {
    return new Date(t).toLocaleString('zh-CN');
  }

  function actionLabel(action: string): string {
    const labels: Record<string, string> = {
      'state_transition': '状态流转',
      'status_transition': '状态变更',
      'batch_review': '批量复核',
      'import_commit': '导入提交',
      'import_preview': '导入预检',
    };
    return labels[action] || action;
  }
</script>

<div class="timeline">
  {#if loading}
    <div class="timeline-loading">加载中...</div>
  {:else if logs.length === 0}
    <div class="timeline-empty">暂无审计记录</div>
  {:else}
    {#each logs as log}
      <div class="timeline-item">
        <div class="timeline-dot"></div>
        <div class="timeline-content">
          <div class="timeline-header">
            <span class="action">{actionLabel(log.action)}</span>
            <span class="time">{formatTime(log.created_at)}</span>
          </div>
          <div class="timeline-body">
            <span class="entity">{log.entity_type}#{log.entity_id}</span>
            {#if log.prev_status && log.next_status}
              <span class="transition">{log.prev_status} → {log.next_status}</span>
            {/if}
            {#if log.operator}
              <span class="operator">操作人: {log.operator}</span>
            {/if}
            {#if log.reason}
              <span class="reason">原因: {log.reason}</span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  {/if}
</div>

<style>
  .timeline { position: relative; padding-left: 24px; }
  .timeline-item { position: relative; padding-bottom: 16px; border-left: 2px solid var(--border); margin-left: 8px; padding-left: 20px; }
  .timeline-dot { position: absolute; left: -7px; top: 4px; width: 12px; height: 12px; border-radius: 50%; background: var(--primary); border: 2px solid white; }
  .timeline-content { background: var(--surface); border: 1px solid var(--border); border-radius: 6px; padding: 10px 14px; }
  .timeline-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px; }
  .action { font-weight: 500; font-size: 14px; }
  .time { font-size: 12px; color: var(--text-secondary); }
  .timeline-body { display: flex; flex-wrap: wrap; gap: 8px; font-size: 13px; color: var(--text-secondary); }
  .entity { color: var(--primary); }
  .transition { background: #fef7e0; padding: 1px 6px; border-radius: 3px; font-size: 12px; }
  .operator, .reason { font-size: 12px; }
  .timeline-loading, .timeline-empty { text-align: center; padding: 20px; color: var(--text-secondary); }
</style>
