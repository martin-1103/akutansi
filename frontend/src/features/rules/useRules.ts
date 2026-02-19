import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"
import { toast } from "sonner"

export interface Rule {
  id: number
  bank_account_id: number
  bank_account_name: string
  bank_name: string
  direction: string | null
  keyword: string | null
  coa_id: number
  coa_code: string
  coa_name: string
  priority: number
  created_at: string
}

export interface CreateRuleInput {
  bank_account_id: number
  direction: string | null
  keyword: string | null
  coa_id: number
}

export interface UpdateRuleInput {
  bank_account_id: number
  direction: string | null
  keyword: string | null
  coa_id: number
}

interface ApplyRulesResult {
  categorized: number
  conflicts: number
}

export function useRules() {
  return useQuery({
    queryKey: ["rules"],
    queryFn: () => apiClient.get<Rule[]>("/rules"),
  })
}

export function useCreateRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateRuleInput) =>
      apiClient.post<Rule>("/rules", data),
    onSuccess: () => {
      toast.success("Rule berhasil dibuat")
      queryClient.invalidateQueries({ queryKey: ["rules"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal membuat rule")
    },
  })
}

export function useUpdateRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateRuleInput }) =>
      apiClient.put<Rule>(`/rules/${id}`, data),
    onSuccess: () => {
      toast.success("Rule berhasil diperbarui")
      queryClient.invalidateQueries({ queryKey: ["rules"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal memperbarui rule")
    },
  })
}

export function useDeleteRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiClient.delete<void>(`/rules/${id}`),
    onSuccess: () => {
      toast.success("Rule berhasil dihapus")
      queryClient.invalidateQueries({ queryKey: ["rules"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menghapus rule")
    },
  })
}

export function useApplyRules() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => apiClient.post<ApplyRulesResult>("/rules/apply"),
    onSuccess: (data) => {
      toast.success(
        `${data.categorized} transaksi dikategorikan otomatis, ${data.conflicts} konflik`,
      )
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
      queryClient.invalidateQueries({ queryKey: ["rules"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menerapkan rules")
    },
  })
}
