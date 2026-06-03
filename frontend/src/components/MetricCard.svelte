<script lang="ts">
  export let title: string = '';
  export let value: string | number = '';
  export let subtitle: string = '';
  export let trend: 'up' | 'down' | 'stable' | '' = '';
  export let variant: 'default' | 'success' | 'warning' | 'danger' = 'default';

  function trendIcon(t: string): string {
    if (t === 'up') return '↑';
    if (t === 'down') return '↓';
    return '→';
  }

  function trendClass(t: string): string {
    if (t === 'up') return 'trend-up';
    if (t === 'down') return 'trend-down';
    return 'trend-stable';
  }
</script>

<div class="metric-card card-{variant}">
  <div class="metric-title">{title}</div>
  <div class="metric-value">{value}</div>
  {#if subtitle}
    <div class="metric-subtitle">{subtitle}</div>
  {/if}
  {#if trend}
    <span class="trend {trendClass(trend)}">{trendIcon(trend)}</span>
  {/if}
</div>

<style>
  .metric-card { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px 20px; position: relative; min-width: 160px; }
  .card-success { border-left: 3px solid var(--success); }
  .card-warning { border-left: 3px solid var(--warning); }
  .card-danger { border-left: 3px solid var(--danger); }
  .card-default { border-left: 3px solid var(--primary); }
  .metric-title { font-size: 13px; color: var(--text-secondary); margin-bottom: 4px; }
  .metric-value { font-size: 28px; font-weight: 700; color: var(--text); }
  .metric-subtitle { font-size: 12px; color: var(--text-secondary); margin-top: 4px; }
  .trend { position: absolute; top: 16px; right: 16px; font-size: 18px; font-weight: 700; }
  .trend-up { color: var(--danger); }
  .trend-down { color: var(--success); }
  .trend-stable { color: var(--text-secondary); }
</style>
