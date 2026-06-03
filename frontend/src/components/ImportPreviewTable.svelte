<script lang="ts">
  import type { ImportRowError } from '../types';

  export let errors: ImportRowError[] = [];
  export let validRows: number = 0;
  export let invalidRows: number = 0;
  export let totalRows: number = 0;
  export let onCommit: () => void = () => {};
  export let onCancel: () => void = () => {};

  $: canCommit = invalidRows === 0 && totalRows > 0;
</script>

<div class="import-preview">
  <div class="summary">
    <span class="total">总行数: {totalRows}</span>
    <span class="valid">有效: {validRows}</span>
    <span class="invalid">无效: {invalidRows}</span>
  </div>
  {#if errors.length > 0}
    <table class="error-table">
      <thead>
        <tr><th>行号</th><th>编号</th><th>字段</th><th>错误信息</th></tr>
      </thead>
      <tbody>
        {#each errors as err}
          <tr class="error-row">
            <td>{err.line_number}</td>
            <td>{err.code}</td>
            <td>{err.field}</td>
            <td>{err.message}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {:else}
    <div class="no-errors">所有行校验通过，可以提交</div>
  {/if}
  <div class="actions">
    <button class="btn-secondary" on:click={onCancel}>取消</button>
    <button class="btn-primary" disabled={!canCommit} on:click={onCommit}>
      {canCommit ? '确认导入' : `仍有 ${invalidRows} 行错误`}
    </button>
  </div>
</div>

<style>
  .import-preview { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 16px; }
  .summary { display: flex; gap: 16px; margin-bottom: 12px; font-size: 14px; }
  .valid { color: var(--success); }
  .invalid { color: var(--danger); }
  .error-table { width: 100%; border-collapse: collapse; margin-bottom: 12px; font-size: 13px; }
  .error-table th, .error-table td { padding: 6px 8px; border: 1px solid var(--border); text-align: left; }
  .error-table th { background: var(--bg); }
  .error-row { background: #fef7e0; }
  .no-errors { padding: 16px; text-align: center; color: var(--success); font-size: 14px; }
  .actions { display: flex; gap: 8px; justify-content: flex-end; }
  .btn-primary { padding: 6px 16px; background: var(--primary); color: white; border: none; border-radius: 4px; cursor: pointer; }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
  .btn-secondary { padding: 6px 16px; background: var(--bg); border: 1px solid var(--border); border-radius: 4px; cursor: pointer; }
</style>
