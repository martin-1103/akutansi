import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"
import { toast } from "sonner"

export interface JournalEntry {
  id: number
  entry_number: string
  entry_date: string
  description: string
  source: "bank_upload" | "manual" | "opening_balance" | "closing" | "void"
  source_ref_id: number | null
  is_void: boolean
  void_reason: string | null
  void_entry_id: number | null
  year: number
  month: number
  created_at: string
  lines?: JournalLine[]
}

export interface JournalLine {
  id: number
  account_id: number
  account_code: string
  account_name: string
  amount: string
  side: "debit" | "credit"
  description: string | null
}

export interface LedgerEntry {
  journal_entry_id: number
  entry_number: string
  entry_date: string
  entry_description: string
  line_description: string | null
  amount: string
  side: "debit" | "credit"
  source: string
  is_void: boolean
}

export function useJournalEntries(startDate?: string, endDate?: string) {
  const params = new URLSearchParams()
  if (startDate) params.set("start_date", startDate)
  if (endDate) params.set("end_date", endDate)
  const qs = params.toString()
  return useQuery({
    queryKey: ["journals", startDate ?? "", endDate ?? ""],
    queryFn: () =>
      apiClient.get<JournalEntry[]>(`/journals${qs ? `?${qs}` : ""}`),
  })
}

export function useJournalEntry(id: number) {
  return useQuery({
    queryKey: ["journals", id],
    queryFn: () => apiClient.get<JournalEntry>(`/journals/${id}`),
    enabled: id > 0,
  })
}

export function useAccountLedger(
  accountId: number,
  startDate?: string,
  endDate?: string,
) {
  const params = new URLSearchParams()
  if (startDate) params.set("start_date", startDate)
  if (endDate) params.set("end_date", endDate)
  const qs = params.toString()
  return useQuery({
    queryKey: ["ledger", accountId, startDate ?? "", endDate ?? ""],
    queryFn: () =>
      apiClient.get<LedgerEntry[]>(
        `/journals/ledger/${accountId}${qs ? `?${qs}` : ""}`,
      ),
    enabled: accountId > 0 && !!startDate && !!endDate,
  })
}

export function useGenerateJournal() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (transactionId: number) =>
      apiClient.post<JournalEntry>(
        `/journals/generate/${transactionId}`,
      ),
    onSuccess: (data) => {
      toast.success(`Journal ${data.entry_number} created`)
      queryClient.invalidateQueries({ queryKey: ["journals"] })
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal membuat jurnal")
    },
  })
}

export interface CreateManualJournalRequest {
  entry_date: string
  description: string
  debit_account_id: number
  credit_account_id: number
  amount: string
}

export function useCreateManualJournal() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateManualJournalRequest) =>
      apiClient.post<JournalEntry>("/journals/manual", data),
    onSuccess: (data) => {
      toast.success(`Manual journal ${data.entry_number} created`)
      queryClient.invalidateQueries({ queryKey: ["journals"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal membuat jurnal manual")
    },
  })
}

export function useVoidJournal() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, reason }: { id: number; reason: string }) =>
      apiClient.post<JournalEntry>(`/journals/${id}/void`, { reason }),
    onSuccess: (data) => {
      toast.success(`Journal ${data.entry_number} voided - reversal entry created`)
      queryClient.invalidateQueries({ queryKey: ["journals"] })
      queryClient.invalidateQueries({ queryKey: ["transactions"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal void jurnal")
    },
  })
}
