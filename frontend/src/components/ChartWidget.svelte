<script lang="ts">
  export let title: string = '';
  export let data: { label: string; value: number; color?: string }[] = [];
  export let type: 'bar' | 'line' | 'pie' = 'bar';
  export let onDrillDown: (label: string) => void = () => {};

  const defaultColors = ['#1a73e8', '#d93025', '#f9ab00', '#1e8e3e', '#7b1fa2', '#00838f'];

  $: maxVal = Math.max(...data.map(d => d.value), 1);
  $: totalVal = data.reduce((s, d) => s + d.value, 0);
</script>

<div class="chart-widget">
  {#if title}
    <div class="chart-title">{title}</div>
  {/if}
  <div class="chart-body">
    {#if type === 'bar'}
      <div class="bar-chart">
        {#each data as item, i}
          <div class="bar-item" on:click={() => onDrillDown(item.label)}>
            <div class="bar-track">
              <div class="bar-fill" style="width: {(item.value / maxVal) * 100}%; background: {item.color || defaultColors[i % defaultColors.length]}"></div>
            </div>
            <span class="bar-label">{item.label}</span>
            <span class="bar-value">{item.value}</span>
          </div>
        {/each}
      </div>
    {:else if type === 'line'}
      <svg class="line-chart" viewBox="0 0 300 150" preserveAspectRatio="none">
        <polyline
          fill="none"
          stroke="#1a73e8"
          stroke-width="2"
          points={data.map((d, i) => `${(i / Math.max(data.length - 1, 1)) * 280 + 10},${150 - (d.value / maxVal) * 130 - 10}`).join(' ')}
        />
        {#each data as d, i}
          <circle cx={(i / Math.max(data.length - 1, 1)) * 280 + 10} cy={150 - (d.value / maxVal) * 130 - 10} r="3" fill="#1a73e8" on:click={() => onDrillDown(d.label)} />
        {/each}
      </svg>
      <div class="line-labels">
        {#each data as d}
          <span class="line-label">{d.label}</span>
        {/each}
      </div>
    {:else if type === 'pie'}
      <div class="pie-chart">
        {#each data as item, i}
          <div class="pie-legend-item" on:click={() => onDrillDown(item.label)}>
            <span class="pie-color" style="background: {item.color || defaultColors[i % defaultColors.length]}"></span>
            <span>{item.label}: {item.value} ({totalVal > 0 ? ((item.value / totalVal) * 100).toFixed(1) : 0}%)</span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .chart-widget { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .chart-title { font-size: 15px; font-weight: 600; margin-bottom: 12px; }
  .bar-chart { display: flex; flex-direction: column; gap: 6px; }
  .bar-item { display: flex; align-items: center; gap: 8px; cursor: pointer; }
  .bar-item:hover { opacity: 0.8; }
  .bar-track { flex: 1; height: 20px; background: var(--bg); border-radius: 4px; overflow: hidden; }
  .bar-fill { height: 100%; border-radius: 4px; transition: width 0.3s; }
  .bar-label { width: 80px; font-size: 12px; text-align: right; color: var(--text-secondary); }
  .bar-value { width: 50px; font-size: 13px; font-weight: 500; }
  .line-chart { width: 100%; height: 120px; }
  .line-labels { display: flex; justify-content: space-around; margin-top: 4px; }
  .line-label { font-size: 11px; color: var(--text-secondary); }
  .pie-chart { display: flex; flex-direction: column; gap: 6px; }
  .pie-legend-item { display: flex; align-items: center; gap: 8px; cursor: pointer; font-size: 13px; }
  .pie-legend-item:hover { opacity: 0.8; }
  .pie-color { width: 12px; height: 12px; border-radius: 2px; }
</style>
