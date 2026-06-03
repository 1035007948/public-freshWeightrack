<script lang="ts">
  export let data: { row: number; col: number; value: number; label?: string }[] = [];
  export let rows: string[] = [];
  export let cols: string[] = [];
  export let maxValue: number = 100;
  export let onCellClick: (row: number, col: number) => void = () => {};

  function getColor(value: number): string {
    const ratio = Math.min(value / maxValue, 1);
    if (ratio >= 0.8) return '#d93025';
    if (ratio >= 0.6) return '#f9ab00';
    if (ratio >= 0.4) return '#fdd663';
    if (ratio >= 0.2) return '#aecbfa';
    return '#e8f0fe';
  }

  function getTextColor(value: number): string {
    const ratio = value / maxValue;
    return ratio >= 0.6 ? 'white' : 'var(--text)';
  }

  $: cellMap = new Map(data.map(d => `${d.row}-${d.col}`));
</script>

<div class="heatmap-grid">
  <div class="heatmap-header">
    <div class="heatmap-corner"></div>
    {#each cols as col}
      <div class="heatmap-col-label">{col}</div>
    {/each}
  </div>
  {#each rows as rowLabel, ri}
    <div class="heatmap-row">
      <div class="heatmap-row-label">{rowLabel}</div>
      {#each cols as _, ci}
        {@const key = `${ri}-${ci}`}
        {@const cell = data.find(d => d.row === ri && d.col === ci)}
        <div
          class="heatmap-cell"
          style="background: {cell ? getColor(cell.value) : 'var(--bg)'}; color: {cell ? getTextColor(cell.value) : 'var(--text-secondary)'}"
          on:click={() => onCellClick(ri, ci)}
          title={cell ? `${cell.label || ''}: ${cell.value}` : ''}
        >
          {cell ? cell.value : '-'}
        </div>
      {/each}
    </div>
  {/each}
</div>

<style>
  .heatmap-grid { display: flex; flex-direction: column; background: var(--surface); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .heatmap-header { display: flex; }
  .heatmap-corner { width: 80px; min-width: 80px; }
  .heatmap-col-label { flex: 1; padding: 8px 4px; text-align: center; font-size: 12px; font-weight: 500; background: var(--bg); border-bottom: 1px solid var(--border); }
  .heatmap-row { display: flex; }
  .heatmap-row-label { width: 80px; min-width: 80px; padding: 8px; font-size: 12px; display: flex; align-items: center; border-right: 1px solid var(--border); }
  .heatmap-cell { flex: 1; padding: 10px 4px; text-align: center; font-size: 13px; font-weight: 500; cursor: pointer; transition: opacity 0.2s; min-height: 40px; display: flex; align-items: center; justify-content: center; }
  .heatmap-cell:hover { opacity: 0.8; }
</style>
