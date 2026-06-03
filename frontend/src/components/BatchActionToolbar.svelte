<script lang="ts">
  export let selectedCount: number = 0;
  export let totalCount: number = 0;
  export let actions: { key: string; label: string; icon?: string; variant?: string }[] = [];
  export let onAction: (actionKey: string) => void = () => {};
</script>

{#if selectedCount > 0}
  <div class="batch-toolbar">
    <span class="selection-info">已选择 {selectedCount} / {totalCount} 项</span>
    <div class="actions">
      {#each actions as action}
        <button class="btn-{action.variant || 'default'}" on:click={() => onAction(action.key)}>
          {action.label}
        </button>
      {/each}
    </div>
  </div>
{/if}

<style>
  .batch-toolbar { display: flex; align-items: center; justify-content: space-between; background: #e8f0fe; border: 1px solid var(--primary); border-radius: 8px; padding: 8px 16px; margin-bottom: 12px; }
  .selection-info { font-size: 14px; color: var(--primary); font-weight: 500; }
  .actions { display: flex; gap: 8px; }
  .btn-default { padding: 4px 12px; border: 1px solid var(--border); border-radius: 4px; background: white; cursor: pointer; font-size: 13px; }
  .btn-danger { padding: 4px 12px; border: none; border-radius: 4px; background: var(--danger); color: white; cursor: pointer; font-size: 13px; }
  .btn-primary { padding: 4px 12px; border: none; border-radius: 4px; background: var(--primary); color: white; cursor: pointer; font-size: 13px; }
</style>
