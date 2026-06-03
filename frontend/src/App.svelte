<script lang="ts">
  import { onMount } from 'svelte';
  import CommandPalette from './components/CommandPalette.svelte';
  import ShortcutHelp from './components/ShortcutHelp.svelte';
  import DetailDrawer from './components/DetailDrawer.svelte';

  import BarcodeOverview from './pages/BarcodeOverview.svelte';
  import ReviewWorkspace from './pages/ReviewWorkspace.svelte';
  import SkuTemplateDetail from './pages/SkuTemplateDetail.svelte';
  import PricePeriodPanel from './pages/PricePeriodPanel.svelte';
  import AnomalyTriageQueue from './pages/AnomalyTriageQueue.svelte';
  import AnomalyMetrics from './pages/AnomalyMetrics.svelte';
  import LossTracking from './pages/LossTracking.svelte';
  import RescaleArchive from './pages/RescaleArchive.svelte';
  import RuleCalculation from './pages/RuleCalculation.svelte';

  let currentRoute = 'overview';
  let paletteOpen = false;
  let shortcutVisible = false;

  const navItems = [
    { key: 'overview', label: '称重条码总览', icon: '🏷️' },
    { key: 'review', label: '复核工作区', icon: '🔍' },
    { key: 'sku-template', label: 'SKU与秤模板', icon: '📦' },
    { key: 'price-period', label: '价格档期复核', icon: '💰' },
    { key: 'anomaly-triage', label: '异常分诊队列', icon: '🚨' },
    { key: 'anomaly-metrics', label: '异常指标分析', icon: '📊' },
    { key: 'loss-tracking', label: '损耗原因追踪', icon: '📉' },
    { key: 'rescale-archive', label: '复秤归档', icon: '⚖️' },
    { key: 'rule-calculation', label: '整改规则计算', icon: '⚙️' },
  ];

  const commands = [
    { key: 'overview', label: '跳转到称重条码总览', shortcut: '1', action: () => { currentRoute = 'overview'; } },
    { key: 'review', label: '跳转到复核工作区', shortcut: '2', action: () => { currentRoute = 'review'; } },
    { key: 'anomaly', label: '跳转到异常分诊队列', shortcut: '5', action: () => { currentRoute = 'anomaly-triage'; } },
    { key: 'metrics', label: '跳转到异常指标分析', shortcut: '6', action: () => { currentRoute = 'anomaly-metrics'; } },
    { key: 'rules', label: '跳转到整改规则计算', shortcut: '9', action: () => { currentRoute = 'rule-calculation'; } },
    { key: 'help', label: '显示快捷键帮助', shortcut: '?', action: () => { shortcutVisible = true; } },
  ];

  function handleNavKey(e: KeyboardEvent) {
    if (e.key === '?' && !paletteOpen) {
      shortcutVisible = !shortcutVisible;
    }
  }
</script>

<svelte:window on:keydown={handleNavKey} />

<div class="app-layout">
  <nav class="sidebar">
    <div class="sidebar-header">
      <h1 class="app-title">生鲜称重看板</h1>
    </div>
    <ul class="nav-list">
      {#each navItems as item}
        <li>
          <button class="nav-item" class:active={currentRoute === item.key} on:click={() => { currentRoute = item.key; }}>
            <span class="nav-icon">{item.icon}</span>
            <span class="nav-label">{item.label}</span>
          </button>
        </li>
      {/each}
    </ul>
    <div class="sidebar-footer">
      <button class="nav-item" on:click={() => { shortcutVisible = true; }}>
        <span class="nav-icon">⌨️</span>
        <span class="nav-label">快捷键</span>
      </button>
      <button class="nav-item" on:click={() => { paletteOpen = true; }}>
        <span class="nav-icon">🔎</span>
        <span class="nav-label">命令面板</span>
      </button>
    </div>
  </nav>

  <main class="main-content">
    {#if currentRoute === 'overview'}
      <BarcodeOverview />
    {:else if currentRoute === 'review'}
      <ReviewWorkspace />
    {:else if currentRoute === 'sku-template'}
      <SkuTemplateDetail />
    {:else if currentRoute === 'price-period'}
      <PricePeriodPanel />
    {:else if currentRoute === 'anomaly-triage'}
      <AnomalyTriageQueue />
    {:else if currentRoute === 'anomaly-metrics'}
      <AnomalyMetrics />
    {:else if currentRoute === 'loss-tracking'}
      <LossTracking />
    {:else if currentRoute === 'rescale-archive'}
      <RescaleArchive />
    {:else if currentRoute === 'rule-calculation'}
      <RuleCalculation />
    {/if}
  </main>
</div>

<CommandPalette bind:open={paletteOpen} {commands} />
<ShortcutHelp bind:visible={shortcutVisible} />
<DetailDrawer />

<style>
  :global(body) { margin: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: var(--bg); color: var(--text); }
  :global(:root) { --primary: #1a73e8; --danger: #d93025; --warning: #f9ab00; --success: #1e8e3e; --bg: #f8f9fa; --surface: #ffffff; --text: #202124; --text-secondary: #5f6368; --border: #dadce0; }

  .app-layout { display: flex; min-height: 100vh; }
  .sidebar { width: 220px; background: var(--surface); border-right: 1px solid var(--border); display: flex; flex-direction: column; position: fixed; top: 0; left: 0; bottom: 0; z-index: 100; }
  .sidebar-header { padding: 16px; border-bottom: 1px solid var(--border); }
  .app-title { margin: 0; font-size: 16px; font-weight: 700; color: var(--primary); }
  .nav-list { list-style: none; padding: 8px; margin: 0; flex: 1; overflow-y: auto; }
  .nav-item { display: flex; align-items: center; gap: 10px; width: 100%; padding: 10px 12px; border: none; background: none; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-radius: 6px; text-align: left; transition: all 0.15s; }
  .nav-item:hover { background: var(--bg); color: var(--text); }
  .nav-item.active { background: #e8f0fe; color: var(--primary); font-weight: 500; }
  .nav-icon { font-size: 16px; width: 20px; text-align: center; }
  .nav-label { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sidebar-footer { padding: 8px; border-top: 1px solid var(--border); }
  .main-content { flex: 1; margin-left: 220px; min-height: 100vh; }
</style>
