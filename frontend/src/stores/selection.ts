import { writable, derived } from 'svelte/store';

function createSelectionStore<T extends { id: number }>() {
  const { subscribe, set, update } = writable<{
    selected: Map<number, T>;
    mode: 'single' | 'multi';
  }>({
    selected: new Map(),
    mode: 'single',
  });

  return {
    subscribe,
    setMode(mode: 'single' | 'multi') {
      update(s => ({ ...s, mode }));
    },
    toggle(item: T) {
      update(s => {
        const newMap = new Map(s.selected);
        if (newMap.has(item.id)) {
          newMap.delete(item.id);
        } else {
          if (s.mode === 'single') {
            newMap.clear();
          }
          newMap.set(item.id, item);
        }
        return { ...s, selected: newMap };
      });
    },
    selectAll(items: T[]) {
      update(s => {
        const newMap = new Map(s.selected);
        for (const item of items) {
          newMap.set(item.id, item);
        }
        return { ...s, selected: newMap };
      });
    },
    clearAll() {
      update(s => ({ ...s, selected: new Map() }));
    },
    isSelected(id: number): boolean {
      let result = false;
      subscribe(s => { result = s.selected.has(id); })();
      return result;
    },
  };
}

export const barcodeSelection = createSelectionStore();
export const anomalySelection = createSelectionStore();

export const selectedBarcodeIds = derived(barcodeSelection, ($s) => Array.from($s.selected.keys()));
export const selectedAnomalyIds = derived(anomalySelection, ($s) => Array.from($s.selected.keys()));
