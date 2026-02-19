import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

// --- Types matching backend response structs ---

export interface SessionResponse {
  id: number
  bank_account_id: number
  bank_account_name: string
  bank_name: string
  period_start: string
  period_end: string
  book_balance: string
  bank_balance: string
  bank_balance_source: string
  difference: string
  status: string
  notes: string | null
  session_state: string | null
  unresolved_count: number
  created_by: number
  created_at: string
  updated_at: string
}

export interface ItemResponse {
  id: number
  session_id: number
  description: string
  amount: string
  item_type: string
  resolution: string | null
  resolution_ref_id: number | null
  resolved_by: number | null
  resolved_at: string | null
  created_at: string
}

export interface CreateSessionInput {
  bank_account_id: number
  period_start: string
  period_end: string
  bank_balance?: string
  bank_balance_source: string
  notes: string
}

export interface UpdateSessionInput {
  bank_balance?: string
  bank_balance_source: string
  status: string
  notes: string
  session_state?: string
  expected_updated_at: string
}

export interface CreateItemInput {
  description: string
  amount: string
  item_type: string
}

export interface ResolveItemInput {
  resolution: string
  resolution_ref_id?: number
}

// --- Hooks ---

export function useListSessions() {
  return useQuery({
    queryKey: ["recon-sessions"],
    queryFn: () => apiClient.get<SessionResponse[]>("/reconciliation/sessions"),
  })
}

export function useGetSession(id: number) {
  return useQuery({
    queryKey: ["recon-sessions", id],
    queryFn: () => apiClient.get<SessionResponse>(`/reconciliation/sessions/${id}`),
    enabled: !!id,
  })
}

export function useCreateSession() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateSessionInput) =>
      apiClient.post<SessionResponse>("/reconciliation/sessions", data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["recon-sessions"] }),
  })
}

export function useUpdateSession() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateSessionInput }) =>
      apiClient.put<SessionResponse>(`/reconciliation/sessions/${id}`, data),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({ queryKey: ["recon-sessions"] })
      queryClient.invalidateQueries({ queryKey: ["recon-sessions", variables.id] })
    },
  })
}

export function useListItems(sessionId: number) {
  return useQuery({
    queryKey: ["recon-items", sessionId],
    queryFn: () =>
      apiClient.get<ItemResponse[]>(`/reconciliation/sessions/${sessionId}/items`),
    enabled: !!sessionId,
  })
}

export function useCreateItem(sessionId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateItemInput) =>
      apiClient.post<ItemResponse>(`/reconciliation/sessions/${sessionId}/items`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["recon-items", sessionId] })
      queryClient.invalidateQueries({ queryKey: ["recon-sessions", sessionId] })
    },
  })
}

export function useResolveItem(sessionId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ itemId, data }: { itemId: number; data: ResolveItemInput }) =>
      apiClient.patch<ItemResponse>(
        `/reconciliation/sessions/${sessionId}/items/${itemId}/resolve`,
        data,
      ),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["recon-items", sessionId] })
      queryClient.invalidateQueries({ queryKey: ["recon-sessions", sessionId] })
    },
  })
}

export function useDeleteItem(sessionId: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (itemId: number) =>
      apiClient.delete<void>(
        `/reconciliation/sessions/${sessionId}/items/${itemId}`,
      ),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["recon-items", sessionId] })
      queryClient.invalidateQueries({ queryKey: ["recon-sessions", sessionId] })
    },
  })
}
