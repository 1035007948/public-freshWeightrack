<script lang="ts">
  import type { ListQueryParams } from '../types';

  export let filters: ListQueryParams = {};
  export let statusOptions: { value: string; label: string }[] = [];
  export let onFilter: (filters: ListQueryParams) => void = () => {};

  let keyword = filters.keyword || '';
  let status = filters.status || '';
  let sortBy = filters.sort_by || '';
  let sortDir = filters.sort_dir || 'desc';

  function apply() {
    onFilter({
      ...filters,
      keyword,
      status,
      sort_by: sortBy,
      sort_dir: sortDir,
      page: 1,
    });
  }

  function reset() {
    keyword = '';
    status = '';
    sortBy = '';
    sortDir = 'desc';
    onFilter({ page: 1, page_size: filters.page_size || 20, keyword: '', status: '', sort_by: '', sort_dir: 'desc' });
  }
</script>

<div class="filter-bar">
  <div class="filter-row">
    <input type="text" placeholder="搜索编号/名称..." bind:value={keyword} on:keyup={(e) => e.key === 'Enter' && apply()} />
    {#if statusOptions.length > 0}
      <select bind:value={status}>
        <option value="">全部状态</option>
        {#each statusOptions as opt}
          <option value={opt.value}>{opt.label}</option>
        {/each}
      </select>
    {/if}
    <select bind:value={sortBy}>
      <option value="">默认排序</option>
      <option value="created_at">创建时间</option>
      <option value="updated_at">更新时间</option>
      <option value="code">编号</option>
      <option value="name">名称</option>
    </select>
    <select bind:value={sortDir}>
      <option value="desc">降序</option>
      <option value="asc">升序</option>
    </select>
    <button class="btn-primary" on:click={apply}>筛选</button>
    <button class="btn-secondary" on:click={reset}>重置</button>
  </div>
</div>

<style>
  .filter-bar { background: var(--surface); border: 1px solid var(--border); border-radius: 8px; padding: 12px 16px; margin-bottom: 16px; }
  .filter-row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  input, select { padding: 6px 12px; border: 1px solid var(--border); border-radius: 4px; font-size: 14px; background: var(--bg); color: var(--text); }
  input { min-width: 200px; }
  .btn-primary { padding: 6px 16px; background: var(--primary); color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; }
  .btn-primary:hover { opacity: 0.9; }
  .btn-secondary { padding: 6px 16px; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 4px; cursor: pointer; font-size: 14px; }
  .btn-secondary:hover { background: var(--border); }
</style>
