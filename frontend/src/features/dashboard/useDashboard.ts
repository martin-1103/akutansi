import { useQuery, useInfiniteQuery } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

// --- Types (mirror backend JSON response) ---

export interface ReconBadge {
  total_sessions: number
  completed_sessions: number
  draft_sessions: number
  color: "green" | "yellow" | "red" | "gray"
}

export interface BankBalanceCard {
  bank_account_id: number
  name: string
  bank_name: string
  purpose: string
  saldo: string | null // pgtype.Numeric serializes as string; null = campuran with no CoA
  recon_status: ReconBadge
}

export interface IncomeExpenseCard {
  total_pendapatan: string // pgtype.Numeric as string
  total_pengeluaran: string
  net: string
  prev_total_pendapatan: string
  prev_total_pengeluaran: string
  prev_net: string
}

// ReconSummary is the aggregate reconciliation status across all bank accounts.
// total_unreconciled = sum of (total_sessions - completed_sessions) across all banks.
export interface ReconSummary {
  total_unreconciled: number
  total_accounts: number
  fully_reconciled: number
}

export interface DateRange {
  start_date: string // YYYY-MM-DD
  end_date: string
}

export interface KPIsResponse {
  banks: BankBalanceCard[]
  income_expense: IncomeExpenseCard
  recon_summary: ReconSummary
  date_range: DateRange
}

export interface AuditLogEntry {
  id: number
  table_name: string
  operation: "INSERT" | "UPDATE" | "DELETE"
  record_id: number | null
  changed_data: Record<string, unknown> | null
  created_at: string // ISO timestamp
  user_email: string | null
  summary: string // one-liner for collapsed view
  narrative: string // human-readable expanded text (never raw JSON)
}

export interface AuditLogResponse {
  entries: AuditLogEntry[]
  has_more: boolean
  next_before_id: number | null
}

export interface AuditLogFilters {
  operation?: string
  start_date?: string
  end_date?: string
}

// --- Hooks ---

export function useDashboardKPIs(startDate: string, endDate: string) {
  return useQuery({
    queryKey: ["dashboard-kpis", startDate, endDate],
    queryFn: () =>
      apiClient.get<KPIsResponse>(
        `/dashboard/kpis?start_date=${startDate}&end_date=${endDate}`,
      ),
    staleTime: 0, // always re-fetch on mount since dashboard data changes
  })
}

export function useAuditLog(filters: AuditLogFilters) {
  const params = new URLSearchParams({ limit: "25" })
  if (filters.operation) params.set("operation", filters.operation)
  if (filters.start_date) params.set("start_date", filters.start_date)
  if (filters.end_date) params.set("end_date", filters.end_date)

  return useInfiniteQuery({
    queryKey: ["audit-log", filters],
    queryFn: ({ pageParam }) => {
      const p = new URLSearchParams(params)
      if (pageParam) p.set("before_id", String(pageParam))
      return apiClient.get<AuditLogResponse>(
        `/dashboard/audit-log?${p.toString()}`,
      )
    },
    initialPageParam: null as number | null,
    getNextPageParam: (lastPage) =>
      lastPage.has_more ? (lastPage.next_before_id ?? null) : null,
  })
}

// --- Helpers ---

const idFormatter = new Intl.NumberFormat("id-ID", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

/** Format pgtype.Numeric string to IDR display. Negative shown in parentheses. */
export function formatIDR(value: string | null | undefined): string {
  if (value === null || value === undefined) return "\u2014"
  const num = parseFloat(value)
  if (isNaN(num)) return "\u2014"
  const abs = Math.abs(num)
  const formatted = idFormatter.format(abs)
  return num < 0 ? `(${formatted})` : formatted
}

export function isNegative(value: string | null | undefined): boolean {
  if (!value) return false
  return parseFloat(value) < 0
}

/** Default date range: current month in local time (server uses Asia/Jakarta) */
export function currentMonthRange(): { startDate: string; endDate: string } {
  const now = new Date()
  const start = new Date(now.getFullYear(), now.getMonth(), 1)
  const end = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  const fmt = (d: Date) => d.toISOString().split("T")[0]
  return { startDate: fmt(start), endDate: fmt(end) }
}
