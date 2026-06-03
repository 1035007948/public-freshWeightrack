<script lang="ts">
  import { STATUS_LABELS, SEVERITY_LABELS } from '../types';

  export let status: string = '';
  export let type: 'status' | 'severity' = 'status';

  $: label = type === 'status' ? (STATUS_LABELS[status] || status) : (SEVERITY_LABELS[status] || status);
  $: cssClass = type === 'status' ? `status-${status}` : `severity-${status}`;
</script>

<span class="status-badge {cssClass}">{label}</span>

<style>
  .status-badge { display: inline-block; padding: 2px 8px; border-radius: 10px; font-size: 12px; font-weight: 500; white-space: nowrap; }
  .status-active { background: #e6f4ea; color: #1e8e3e; }
  .status-inactive { background: #f1f3f4; color: #5f6368; }
  .status-pending_review { background: #fef7e0; color: #b06000; }
  .status-under_review { background: #e8f0fe; color: #1a73e8; }
  .status-closed { background: #f1f3f4; color: #5f6368; }
  .status-archived { background: #f1f3f4; color: #80868b; }
  .status-open { background: #fce8e6; color: #d93025; }
  .status-resolved { background: #e6f4ea; color: #1e8e3e; }
  .status-escalated { background: #fce8e6; color: #d93025; }
  .severity-low { background: #e6f4ea; color: #1e8e3e; }
  .severity-medium { background: #fef7e0; color: #b06000; }
  .severity-high { background: #fce8e6; color: #d93025; }
  .severity-critical { background: #d93025; color: white; }
</style>
