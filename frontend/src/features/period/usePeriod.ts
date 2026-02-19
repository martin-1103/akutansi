import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

// --- Types matching backend response structs ---

export interface FiscalPeriod {
  id: number
  year: number
  month: number
  start_date: string
  end_date: string
  status: string
  closed_by?: number
  closed_at?: string
}

export interface PeriodCloseChecklist {
  period_id: number
  year: number
  month: number
  status: string
  pending_transactions: number
  unresolved_rekon_items: number
  has_closing_entries: boolean
  warnings: string[]
}

// --- Hooks ---

export function useListPeriods() {
  return useQuery({
    queryKey: ["periods"],
    queryFn: () => apiClient.get<FiscalPeriod[]>("/periods"),
  })
}

export function useGetChecklist(periodId: number) {
  return useQuery({
    queryKey: ["period-checklist", periodId],
    queryFn: () =>
      apiClient.get<PeriodCloseChecklist>(`/periods/${periodId}/checklist`),
    enabled: !!periodId,
  })
}

export function useClosePeriod() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (periodId: number) =>
      apiClient.post<{ message: string }>(`/periods/${periodId}/close`),
    onSuccess: (_data, periodId) => {
      queryClient.invalidateQueries({ queryKey: ["periods"] })
      queryClient.invalidateQueries({ queryKey: ["period-checklist", periodId] })
    },
  })
}

export function useReopenPeriod() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (periodId: number) =>
      apiClient.post<{ message: string }>(`/periods/${periodId}/reopen`),
    onSuccess: (_data, periodId) => {
      queryClient.invalidateQueries({ queryKey: ["periods"] })
      queryClient.invalidateQueries({ queryKey: ["period-checklist", periodId] })
    },
  })
}
