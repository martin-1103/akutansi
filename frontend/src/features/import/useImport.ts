import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"
import { getToken, clearToken } from "@/hooks/useToken"

export interface ImportItem {
  id: number
  bank_account_id: number
  bank_account_name: string
  bank_name: string
  filename: string
  status: "processing" | "parsed" | "failed" | "confirmed"
  error_message: string | null
  transaction_count: number
  created_at: string
}

export interface PreviewTransaction {
  index: number
  date: string
  description: string
  amount: string
  direction: "debit" | "credit"
  balance_after: string
  tag: string
  fingerprint: string
  is_duplicate: boolean
}

export interface StagingTransaction {
  id: number
  bank_account_id: number
  bank_account_name: string
  bank_name: string
  transaction_date: string
  description: string
  amount: string
  direction: "debit" | "credit"
  status: string
  fingerprint: string
  import_id: number | null
  created_at: string
}

interface UploadResponse {
  import_id: number
  status: string
}

async function uploadFile(formData: FormData): Promise<UploadResponse> {
  const token = getToken()
  const headers: Record<string, string> = {}
  if (token) {
    headers["Authorization"] = `Bearer ${token}`
  }

  const res = await fetch("/api/v1/imports/upload", {
    method: "POST",
    headers,
    body: formData,
  })

  if (res.status === 401) {
    clearToken()
    window.location.href = "/login"
    throw new Error("Unauthorized")
  }

  if (!res.ok) {
    const data = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(data.error ?? res.statusText)
  }

  return res.json()
}

export function useUploadImport() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (formData: FormData) => uploadFile(formData),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["imports"] })
    },
  })
}

export function useListImports() {
  return useQuery({
    queryKey: ["imports"],
    queryFn: () => apiClient.get<ImportItem[]>("/imports"),
  })
}

export function useImportStatus(importId: number, enabled: boolean) {
  return useQuery({
    queryKey: ["imports", importId],
    queryFn: () => apiClient.get<ImportItem>(`/imports/${importId}`),
    refetchInterval: enabled ? 3000 : false,
    enabled,
  })
}

export function useImportPreview(importId: number) {
  return useQuery({
    queryKey: ["imports", importId, "preview"],
    queryFn: () => apiClient.get<PreviewTransaction[]>(`/imports/${importId}/preview`),
  })
}

export function useConfirmImport() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ importId, selectedIndices }: { importId: number; selectedIndices: number[] }) =>
      apiClient.post<{ status: string; count: number }>(`/imports/${importId}/confirm`, {
        selected_indices: selectedIndices,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["imports"] })
      queryClient.invalidateQueries({ queryKey: ["staging"] })
    },
  })
}

export function useRetryImport() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (importId: number) =>
      apiClient.post<{ status: string }>(`/imports/${importId}/retry`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["imports"] })
    },
  })
}

export interface StagingParams {
  bank_account_id?: number
  date_from?: string
  date_to?: string
  search?: string
}

export function useListStaging(params: StagingParams) {
  const searchParams = new URLSearchParams()
  if (params.bank_account_id) searchParams.set("bank_account_id", String(params.bank_account_id))
  if (params.date_from) searchParams.set("date_from", params.date_from)
  if (params.date_to) searchParams.set("date_to", params.date_to)
  if (params.search) searchParams.set("search", params.search)
  const qs = searchParams.toString()

  return useQuery({
    queryKey: ["staging", params],
    queryFn: () => apiClient.get<StagingTransaction[]>(`/transactions/staging${qs ? `?${qs}` : ""}`),
  })
}
