import { writable } from 'svelte/store';
import type { BarcodeDetail, AnomalyRecord } from '../types';

function createDrawerStore() {
  const { subscribe, set, update } = writable<{
    open: boolean;
    entityType: 'barcode' | 'anomaly' | 'evidence' | null;
    entityId: number | null;
    data: BarcodeDetail | AnomalyRecord | null;
    loading: boolean;
  }>({
    open: false,
    entityType: null,
    entityId: null,
    data: null,
    loading: false,
  });

  return {
    subscribe,
    openBarcode(id: number) {
      update(s => ({ ...s, open: true, entityType: 'barcode', entityId: id, data: null, loading: true }));
    },
    openAnomaly(id: number) {
      update(s => ({ ...s, open: true, entityType: 'anomaly', entityId: id, data: null, loading: true }));
    },
    setData(data: any) {
      update(s => ({ ...s, data, loading: false }));
    },
    close() {
      set({ open: false, entityType: null, entityId: null, data: null, loading: false });
    },
  };
}

export const detailDrawer = createDrawerStore();
