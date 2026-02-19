import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"
import { toast } from "sonner"

export interface FiscalPeriod {
  id: number
  year: number
  month: number
  start_date: string
  end_date: string
  status: "open" | "closed"
  closed_by: number | null
  closed_at: string | null
}

export function usePeriods() {
  return useQuery({
    queryKey: ["periods"],
    queryFn: () => apiClient.get<FiscalPeriod[]>("/periods"),
  })
}

export function useClosePeriod() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<void>(`/periods/${id}/close`),
    onSuccess: (_data, id) => {
      const periods =
        queryClient.getQueryData<FiscalPeriod[]>(["periods"]) ?? []
      const period = periods.find((p) => p.id === id)
      const label = period
        ? `${period.month}/${period.year}`
        : String(id)
      toast.success(`Period ${label} closed`)
      queryClient.invalidateQueries({ queryKey: ["periods"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal menutup periode")
    },
  })
}

export function useReopenPeriod() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) =>
      apiClient.patch<void>(`/periods/${id}/reopen`),
    onSuccess: (_data, id) => {
      const periods =
        queryClient.getQueryData<FiscalPeriod[]>(["periods"]) ?? []
      const period = periods.find((p) => p.id === id)
      const label = period
        ? `${period.month}/${period.year}`
        : String(id)
      toast.success(`Period ${label} reopened`)
      queryClient.invalidateQueries({ queryKey: ["periods"] })
    },
    onError: (err: Error) => {
      toast.error(err.message || "Gagal membuka kembali periode")
    },
  })
}
