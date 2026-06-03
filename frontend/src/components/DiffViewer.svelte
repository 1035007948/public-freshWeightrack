<script lang="ts">
  export let left: { label: string; value: string }[] = [];
  export let right: { label: string; value: string }[] = [];
  export let leftTitle: string = '修改前';
  export let rightTitle: string = '修改后';

  $: allKeys = [...new Set([...left.map(l => l.label), ...right.map(r => r.label)])];

  function getDiffClass(key: string): string {
    const lv = left.find(l => l.label === key)?.value;
    const rv = right.find(r => r.label === key)?.value;
    if (lv !== rv) return 'diff-changed';
    return '';
  }
</script>

<div class="diff-viewer">
  <div class="diff-panel">
    <div class="diff-header">{leftTitle}</div>
    {#each allKeys as key}
      <div class="diff-row {getDiffClass(key)}">
        <span class="diff-label">{key}</span>
        <span class="diff-value">{left.find(l => l.label === key)?.value || '-'}</span>
      </div>
    {/each}
  </div>
  <div class="diff-panel">
    <div class="diff-header">{rightTitle}</div>
    {#each allKeys as key}
      <div class="diff-row {getDiffClass(key)}">
        <span class="diff-label">{key}</span>
        <span class="diff-value">{right.find(r => r.label === key)?.value || '-'}</span>
      </div>
    {/each}
  </div>
</div>

<style>
  .diff-viewer { display: flex; gap: 2px; background: var(--border); border-radius: 8px; overflow: hidden; }
  .diff-panel { flex: 1; background: var(--surface); }
  .diff-header { padding: 8px 12px; background: var(--bg); font-weight: 500; font-size: 13px; border-bottom: 1px solid var(--border); }
  .diff-row { display: flex; padding: 6px 12px; font-size: 13px; border-bottom: 1px solid var(--border); }
  .diff-changed { background: #fef7e0; }
  .diff-label { width: 100px; color: var(--text-secondary); }
  .diff-value { flex: 1; }
</style>
