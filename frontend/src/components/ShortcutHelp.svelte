<script lang="ts">
  const shortcuts = [
    { key: 'Ctrl+K', desc: '打开命令面板' },
    { key: 'Escape', desc: '关闭弹窗/抽屉' },
    { key: 'Enter', desc: '确认搜索/提交' },
    { key: 'Space', desc: '选中/取消选中' },
    { key: 'Ctrl+A', desc: '全选当前页' },
    { key: 'Ctrl+Shift+A', desc: '取消全选' },
    { key: '↑ / ↓', desc: '上下移动选中项' },
    { key: 'Ctrl+Enter', desc: '批量复核' },
  ];

  export let visible: boolean = false;
</script>

{#if visible}
  <div class="shortcut-overlay" on:click={() => { visible = false; }}>
    <div class="shortcut-panel" on:click|stopPropagation>
      <h3>快捷键</h3>
      <div class="shortcut-list">
        {#each shortcuts as s}
          <div class="shortcut-item">
            <kbd>{s.key}</kbd>
            <span>{s.desc}</span>
          </div>
        {/each}
      </div>
    </div>
  </div>
{/if}

<style>
  .shortcut-overlay { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.3); z-index: 1500; display: flex; align-items: center; justify-content: center; }
  .shortcut-panel { background: var(--surface); border-radius: 12px; padding: 24px; width: 400px; box-shadow: 0 8px 32px rgba(0,0,0,0.15); }
  .shortcut-panel h3 { margin: 0 0 16px; font-size: 18px; }
  .shortcut-list { display: flex; flex-direction: column; gap: 8px; }
  .shortcut-item { display: flex; justify-content: space-between; align-items: center; font-size: 14px; }
  kbd { background: var(--bg); border: 1px solid var(--border); border-radius: 4px; padding: 2px 8px; font-size: 12px; font-family: monospace; }
</style>
