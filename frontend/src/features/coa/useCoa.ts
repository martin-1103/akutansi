import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

export interface Account {
  id: number
  code: string
  name: string
  type: "asset" | "liability" | "equity" | "revenue" | "expense"
  normal_balance: "debit" | "credit"
  parent_id: number | null
  depth: number
  is_leaf: boolean
  is_active: boolean
  description: string | null
}

export interface CreateAccountInput {
  code: string
  name: string
  type: Account["type"]
  parent_id?: number | null
  description?: string | null
}

export interface UpdateAccountInput {
  name: string
  description?: string | null
}

export function useCoaTree() {
  return useQuery({
    queryKey: ["coa", "tree"],
    queryFn: () => apiClient.get<Account[]>("/coa"),
  })
}

export function useCreateAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateAccountInput) =>
      apiClient.post<Account>("/coa", data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["coa"] }),
  })
}

export function useUpdateAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateAccountInput }) =>
      apiClient.put<Account>(`/coa/${id}`, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["coa"] }),
  })
}

export function useDeactivateAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiClient.delete<void>(`/coa/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["coa"] }),
  })
}
