import { writable } from 'svelte/store';

export interface RuleDraft {
  id?: string;
  name: string;
  conditions: RuleCondition[];
  actions: RuleAction[];
  weights: Record<string, number>;
  snapshotVersion: string;
}

export interface RuleCondition {
  field: string;
  operator: string;
  value: string | number;
}

export interface RuleAction {
  type: string;
  target: string;
  params: Record<string, any>;
}

function createRulesStore() {
  const { subscribe, set, update } = writable<{
    drafts: Map<string, RuleDraft>;
    activeDraftId: string | null;
  }>({
    drafts: new Map(),
    activeDraftId: null,
  });

  return {
    subscribe,
    createDraft(id: string, draft: RuleDraft) {
      update(s => {
        const newMap = new Map(s.drafts);
        newMap.set(id, draft);
        return { ...s, drafts: newMap, activeDraftId: id };
      });
    },
    updateDraft(id: string, changes: Partial<RuleDraft>) {
      update(s => {
        const newMap = new Map(s.drafts);
        const existing = newMap.get(id);
        if (existing) {
          newMap.set(id, { ...existing, ...changes });
        }
        return { ...s, drafts: newMap };
      });
    },
    removeDraft(id: string) {
      update(s => {
        const newMap = new Map(s.drafts);
        newMap.delete(id);
        return { ...s, drafts: newMap, activeDraftId: s.activeDraftId === id ? null : s.activeDraftId };
      });
    },
    setActive(id: string | null) {
      update(s => ({ ...s, activeDraftId: id }));
    },
    clearAll() {
      set({ drafts: new Map(), activeDraftId: null });
    },
  };
}

export const rulesStore = createRulesStore();

export const DEFAULT_WEIGHTS: Record<string, number> = {
  receipt_anomaly_rate: 0.20,
  rescale_diff: 0.15,
  loss_amount: 0.20,
  anomaly_severity: 0.15,
  historical_freq: 0.10,
  processing_deadline: 0.10,
  evidence_completeness: 0.10,
};
