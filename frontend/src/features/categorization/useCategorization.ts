import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

// Types matching backend SuggestionResponse
export interface Suggestion {
  transaction_id: number
  description: string
  amount: string
  direction: string
  date: string
  bank_account_name: string
  status: string
  suggested_coa_id: number | null
  suggested_coa_code: string | null
  suggested_coa_name: string | null
  ai_confidence: number | null
  ai_reasoning: string | null
  suggestion_source: string | null // 'ai' | 'rule' | 'manual'
  assigned_coa_id: number | null
  assigned_coa_code: string | null
  assigned_coa_name: string | null
}

export interface CategorizationResult {
  total_processed: number
  total_suggested: number
  total_unsure: number
  total_failed: number
  batches_used: number
}

export interface RuleSuggestion {
  id: number
  bank_account_name: string
  direction: string | null
  keyword_pattern: string
  suggested_coa_code: string
  suggested_coa_name: string
  correction_count: number
  status: string
}

interface CorrectResponse {
  message: string
  rule_suggestion: RuleSuggestion | null
}

interface BatchAcceptResponse {
  accepted: number
}

// 1. Trigger AI categorization
export function useTriggerCategorization() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () =>
      apiClient.post<CategorizationResult>("/categorization/trigger"),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["suggestions"] })
    },
  })
}

// 2. List suggestions with optional threshold filter
export function useListSuggestions(threshold?: number) {
  const path = threshold != null
    ? `/categorization/suggestions?threshold=${threshold}`
    : "/categorization/suggestions"
  return useQuery({
    queryKey: ["suggestions", threshold],
    queryFn: () => apiClient.get<Suggestion[]>(path),
  })
}

// 3. Accept a single AI suggestion
export function useAcceptSuggestion() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<{ message: string }>(`/categorization/suggestions/${id}/accept`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["suggestions"] })
    },
  })
}

// 4. Correct a suggestion with a different CoA
export function useCorrectSuggestion() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, coa_id }: { id: number; coa_id: number }) =>
      apiClient.patch<CorrectResponse>(`/categorization/suggestions/${id}/correct`, { coa_id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["suggestions"] })
      queryClient.invalidateQueries({ queryKey: ["rule-suggestions"] })
    },
  })
}

// 5. Batch accept suggestions by IDs or confidence threshold
export function useBatchAcceptSuggestions() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (params: { ids?: number[]; confidence_threshold?: number }) =>
      apiClient.post<BatchAcceptResponse>("/categorization/suggestions/batch-accept", params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["suggestions"] })
    },
  })
}

// 6. List pending rule suggestions
export function useListRuleSuggestions() {
  return useQuery({
    queryKey: ["rule-suggestions"],
    queryFn: () => apiClient.get<RuleSuggestion[]>("/categorization/rule-suggestions"),
  })
}

// 7. Accept a rule suggestion (creates permanent mapping rule)
export function useAcceptRuleSuggestion() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<{ message: string }>(`/categorization/rule-suggestions/${id}/accept`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rule-suggestions"] })
    },
  })
}

// 8. Dismiss a rule suggestion
export function useDismissRuleSuggestion() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<{ message: string }>(`/categorization/rule-suggestions/${id}/dismiss`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rule-suggestions"] })
    },
  })
}
