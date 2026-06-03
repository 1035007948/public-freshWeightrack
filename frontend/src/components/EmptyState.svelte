<script lang="ts">
  export let title: string = '暂无数据';
  export let description: string = '';
  export let icon: string = '📋';
</script>

<div class="empty-state">
  <div class="empty-icon">{icon}</div>
  <div class="empty-title">{title}</div>
  {#if description}
    <div class="empty-desc">{description}</div>
  {/if}
</div>

<style>
  .empty-state { display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 48px 24px; text-align: center; }
  .empty-icon { font-size: 48px; margin-bottom: 12px; }
  .empty-title { font-size: 16px; font-weight: 500; color: var(--text-secondary); margin-bottom: 4px; }
  .empty-desc { font-size: 14px; color: var(--text-secondary); }
</style>
