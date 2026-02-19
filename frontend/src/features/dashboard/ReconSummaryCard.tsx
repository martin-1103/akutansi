import type { ReconSummary } from "./useDashboard"
import { cn } from "@/lib/utils"

export function ReconSummaryCard({ summary }: { summary: ReconSummary }) {
  const { total_unreconciled, total_accounts, fully_reconciled } = summary

  const statusColor =
    total_unreconciled === 0
      ? "text-green-700"
      : total_unreconciled > total_accounts
        ? "text-red-600"
        : "text-yellow-600"

  const statusLabel =
    total_unreconciled === 0
      ? "Semua rekonsiliasi selesai"
      : `${total_unreconciled} sesi belum selesai`

  return (
    <div className="bg-white border rounded-lg p-4">
      <p className="text-xs text-gray-400 uppercase tracking-wide mb-2">
        Status Rekonsiliasi
      </p>
      <div className="flex items-baseline gap-3">
        <p className={cn("text-3xl font-bold", statusColor)}>
          {total_unreconciled}
        </p>
        <p className="text-sm text-gray-500">{statusLabel}</p>
      </div>
      <p className="text-xs text-gray-400 mt-1">
        {fully_reconciled} dari {total_accounts} rekening sepenuhnya selesai
      </p>
    </div>
  )
}
