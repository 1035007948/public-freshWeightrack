import { writable, derived } from 'svelte/store';
import type { ListQueryParams, WeighingBarcode, AnomalyRecord } from '../types';
import { api } from '../api/client';

function createFilterStore() {
  const { subscribe, set, update } = writable<ListQueryParams>({
    page: 1,
    page_size: 20,
    status: '',
    keyword: '',
    sort_by: '',
    sort_dir: '',
  });

  return {
    subscribe,
    set,
    reset() {
      set({ page: 1, page_size: 20, status: '', keyword: '', sort_by: '', sort_dir: '' });
    },
    setPage(page: number) {
      update(f => ({ ...f, page }));
    },
    setStatus(status: string) {
      update(f => ({ ...f, status, page: 1 }));
    },
    setKeyword(keyword: string) {
      update(f => ({ ...f, keyword, page: 1 }));
    },
    setSort(sortBy: string, sortDir: string) {
      update(f => ({ ...f, sort_by: sortBy, sort_dir: sortDir, page: 1 }));
    },
    setPageSize(pageSize: number) {
      update(f => ({ ...f, page_size: pageSize, page: 1 }));
    },
  };
}

export const barcodeFilters = createFilterStore();
export const anomalyFilters = createFilterStore();
export const evidenceFilters = createFilterStore();

function createBarcodeStore() {
  const { subscribe, set, update } = writable<{
    items: WeighingBarcode[];
    total: number;
    page: number;
    size: number;
    loading: boolean;
    error: string | null;
  }>({
    items: [],
    total: 0,
    page: 1,
    size: 20,
    loading: false,
    error: null,
  });

  return {
    subscribe,
    async load(params?: ListQueryParams) {
      update(s => ({ ...s, loading: true, error: null }));
      try {
        const result = await api.barcodes.list(params);
        set({ items: result.items, total: result.total, page: result.page || 1, size: result.size || 20, loading: false, error: null });
      } catch (e: any) {
        update(s => ({ ...s, loading: false, error: e.message }));
      }
    },
    clear() {
      set({ items: [], total: 0, page: 1, size: 20, loading: false, error: null });
    },
  };
}

export const barcodeStore = createBarcodeStore();

function createAnomalyStore() {
  const { subscribe, set, update } = writable<{
    items: AnomalyRecord[];
    total: number;
    loading: boolean;
    error: string | null;
  }>({
    items: [],
    total: 0,
    loading: false,
    error: null,
  });

  return {
    subscribe,
    async load(params?: ListQueryParams) {
      update(s => ({ ...s, loading: true, error: null }));
      try {
        const result = await api.exceptions.list(params);
        set({ items: result.items, total: result.total, loading: false, error: null });
      } catch (e: any) {
        update(s => ({ ...s, loading: false, error: e.message }));
      }
    },
  };
}

export const anomalyStore = createAnomalyStore();
