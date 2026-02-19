import { create } from "zustand"

export interface SessionUIState {
  notes: string
  expandedSections: Record<string, boolean>
}

interface SessionStoreState {
  uiState: SessionUIState
  setNotes: (notes: string) => void
  toggleSection: (key: string) => void
  hydrate: (state: Partial<SessionUIState>) => void
  serialize: () => string
}

const defaultState: SessionUIState = {
  notes: "",
  expandedSections: {},
}

export const useSessionStore = create<SessionStoreState>((set, get) => ({
  uiState: { ...defaultState },
  setNotes: (notes) =>
    set((s) => ({ uiState: { ...s.uiState, notes } })),
  toggleSection: (key) =>
    set((s) => ({
      uiState: {
        ...s.uiState,
        expandedSections: {
          ...s.uiState.expandedSections,
          [key]: !s.uiState.expandedSections[key],
        },
      },
    })),
  hydrate: (state) =>
    set((s) => ({ uiState: { ...s.uiState, ...state } })),
  serialize: () => JSON.stringify(get().uiState),
}))
