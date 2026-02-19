import { useState } from "react"
import { useDashboardKPIs, currentMonthRange } from "./useDashboard"
import { DateRangePicker } from "./DateRangePicker"
import { BankCard } from "./BankBalanceCard"
import { IncomeExpenseCard } from "./IncomeExpenseCard"
import { ReconSummaryCard } from "./ReconSummaryCard"
import { AuditLogPanel } from "./AuditLogPanel"
import { Skeleton } from "@/components/ui/skeleton"

export default function DashboardPage() {
  const defaultRange = currentMonthRange()
  const [startDate, setStartDate] = useState(defaultRange.startDate)
  const [endDate, setEndDate] = useState(defaultRange.endDate)

  const { data, isLoading, error } = useDashboardKPIs(startDate, endDate)

  function handleDateChange(start: string, end: string) {
    // Only update if both dates are valid and start <= end
    if (start && end && start <= end) {
      setStartDate(start)
      setEndDate(end)
    }
  }

  return (
    <div className="flex h-full gap-4 -m-6 p-6 overflow-hidden">
      {/* Left: KPI section */}
      <div className="flex-1 overflow-y-auto min-w-0">
        <div className="space-y-4">
          {/* Header with date picker */}
          <div className="flex items-center justify-between">
            <h1 className="text-2xl font-semibold text-gray-900">Dashboard</h1>
            <DateRangePicker
              startDate={startDate}
              endDate={endDate}
              onChange={handleDateChange}
            />
          </div>

          {/* Income/Expense summary card */}
          {isLoading ? (
            <Skeleton className="h-24 w-full rounded-lg" />
          ) : error ? (
            <div className="h-24 flex items-center justify-center text-sm text-red-500 border rounded-lg">
              Gagal memuat data KPI.
            </div>
          ) : data ? (
            <IncomeExpenseCard data={data.income_expense} />
          ) : null}

          {/* Reconciliation aggregate summary -- separate section per CONTEXT.md locked decision */}
          {isLoading ? (
            <Skeleton className="h-20 w-full rounded-lg" />
          ) : data ? (
            <ReconSummaryCard summary={data.recon_summary} />
          ) : null}

          {/* Bank balance cards grid */}
          <div>
            <h2 className="text-sm font-medium text-gray-500 uppercase tracking-wide mb-2">
              Saldo Rekening Bank
            </h2>
            {isLoading ? (
              <div className="grid grid-cols-2 lg:grid-cols-3 gap-3">
                {Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-28 rounded-lg" />
                ))}
              </div>
            ) : data && data.banks.length > 0 ? (
              <div className="grid grid-cols-2 lg:grid-cols-3 gap-3">
                {data.banks.map((card) => (
                  <BankCard key={card.bank_account_id} card={card} />
                ))}
              </div>
            ) : (
              <div className="h-20 flex items-center justify-center text-sm text-gray-400 border rounded-lg">
                Belum ada rekening bank terdaftar.
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Right: Audit log panel */}
      <div className="w-80 flex-shrink-0 border rounded-lg bg-white overflow-hidden flex flex-col">
        <div className="px-3 py-2 border-b">
          <h2 className="text-sm font-semibold text-gray-700">
            Log Aktivitas
          </h2>
          <p className="text-xs text-gray-400">Semua operasi tulis</p>
        </div>
        <AuditLogPanel />
      </div>
    </div>
  )
}
