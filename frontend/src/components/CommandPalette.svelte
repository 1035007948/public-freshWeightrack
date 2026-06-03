<script lang="ts">
  import { onMount } from 'svelte';

  export let open = false;
  export let commands: { key: string; label: string; shortcut?: string; action: () => void }[] = [];

  let query = '';
  let filteredCommands: typeof commands = [];

  $: filteredCommands = query
    ? commands.filter(c => c.label.toLowerCase().includes(query.toLowerCase()) || c.key.toLowerCase().includes(query.toLowerCase()))
    : commands;

  function handleKeydown(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
      e.preventDefault();
      open = !open;
      query = '';
    }
    if (e.key === 'Escape') {
      open = false;
    }
  }

  function executeCommand(cmd: typeof commands[0]) {
    cmd.action();
    open = false;
    query = '';
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if open}
  <div class="palette-overlay" on:click={() => { open = false; }}>
    <div class="palette" on:click|stopPropagation>
      <input type="text" placeholder="输入命令或搜索..." bind:value={query} autofocus />
      <div class="command-list">
        {#each filteredCommands as cmd}
          <button class="command-item" on:click={() => executeCommand(cmd)}>
            <span class="cmd-label">{cmd.label}</span>
            {#if cmd.shortcut}
              <span class="cmd-shortcut">{cmd.shortcut}</span>
            {/if}
          </button>
        {/each}
        {#if filteredCommands.length === 0}
          <div class="no-results">无匹配命令</div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .palette-overlay { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.4); z-index: 2000; display: flex; justify-content: center; padding-top: 20vh; }
  .palette { background: var(--surface); border-radius: 12px; width: 520px; max-width: 90vw; box-shadow: 0 8px 32px rgba(0,0,0,0.2); overflow: hidden; }
  .palette input { width: 100%; padding: 14px 16px; border: none; border-bottom: 1px solid var(--border); font-size: 16px; outline: none; background: var(--surface); }
  .command-list { max-height: 300px; overflow-y: auto; }
  .command-item { display: flex; justify-content: space-between; align-items: center; width: 100%; padding: 10px 16px; border: none; background: none; cursor: pointer; font-size: 14px; text-align: left; }
  .command-item:hover { background: var(--bg); }
  .cmd-label { color: var(--text); }
  .cmd-shortcut { font-size: 12px; color: var(--text-secondary); background: var(--bg); padding: 2px 6px; border-radius: 3px; }
  .no-results { padding: 16px; text-align: center; color: var(--text-secondary); }
</style>
