import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"
import { toast } from "sonner"

export interface Transaction {
  id: number
  bank_account_id: number
  bank_account_name: string
  bank_name: string
  transaction_date: string
  description: string
  amount: string
  direction: "debit" | "credit"
  balance_after: string
  status:
    | "pending"
    | "categorized"
    | "suggested"
    | "approved"
    | "rejected"
    | "posted"
    | "skipped"
  coa_id: number | null
  coa_code: string | null
  coa_name: string | null
  categorization_source: "manual" | "rule" | "dedicated_account" | null
  rule_id: number | null
  categorized_by: number | null
  categorized_at: string | null
  approved_by: number | null
  approved_at: string | null
  rejected_by: number | null
  rejected_at: string | null
  rejection_note: string | null
  journal_entry_id: number | null
}

export interface StatusCount {
  status: string
  count: number
}

export function useTransactions(status?: string) {
  const params = status ? `?status=${status}` : ""
  return useQuery({
    queryKey: ["transactions", status ?? "all"],
    queryFn: () => apiClient.get<Transaction[]>(`/transactions${params}`),
  })
}

export function useTransaction(id: number) {
  return useQuery({
    queryKey: ["transactions", id],
    queryFn: () => apiClient.get<Transaction>(`/transactions/${id}`),
    enabled: id > 0,
  })
}

export function useTransactionCounts() {
  return useQuery({
    queryKey: ["transactions", "counts"],
    queryFn: () => apiClient.get<StatusCount[]>("/transactions/counts"),
  })
}

export function useCategorize() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      coa_id,
    }: {
      id: number
      coa_id: number
    }) => apiClient.patch<void>(`/transactions/${id}/categorize`, { coa_id }),
    onSuccess: () => {
      toast.success("Transaksi dikategorikan")
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal mengkategorikan transaksi")
    },
  })
}

export function useBulkCategorize() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ ids, coa_id }: { ids: number[]; coa_id: number }) =>
      apiClient.post<void>("/transactions/bulk-categorize", { ids, coa_id }),
    onSuccess: (_data, variables) => {
      toast.success(`${variables.ids.length} transaksi dikategorikan`)
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal mengkategorikan transaksi")
    },
  })
}

export function useApprove() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<void>(`/transactions/${id}/approve`),
    onSuccess: () => {
      toast.success("Transaksi disetujui")
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menyetujui transaksi")
    },
  })
}

export function useBulkApprove() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (ids: number[]) =>
      apiClient.post<void>("/transactions/bulk-approve", { ids }),
    onSuccess: (_data, ids) => {
      toast.success(`${ids.length} transaksi disetujui`)
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menyetujui transaksi")
    },
  })
}

export function useReject() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, note }: { id: number; note: string }) =>
      apiClient.patch<void>(`/transactions/${id}/reject`, { note }),
    onSuccess: () => {
      toast.success("Transaksi ditolak")
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menolak transaksi")
    },
  })
}

export function useBulkReject() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ ids, note }: { ids: number[]; note: string }) =>
      apiClient.post<void>("/transactions/bulk-reject", { ids, note }),
    onSuccess: (_data, variables) => {
      toast.success(`${variables.ids.length} transaksi ditolak`)
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menolak transaksi")
    },
  })
}
