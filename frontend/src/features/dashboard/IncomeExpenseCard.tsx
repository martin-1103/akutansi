import type { IncomeExpenseCard as IEData } from "./useDashboard"
import { formatIDR, isNegative } from "./useDashboard"
import { cn } from "@/lib/utils"

function DeltaBadge({ current, prev }: { current: string; prev: string }) {
  const cur = parseFloat(current || "0")
  const prv = parseFloat(prev || "0")
  if (prv === 0) return null
  const pct = ((cur - prv) / Math.abs(prv)) * 100
  const up = pct >= 0
  return (
    <span
      className={cn(
        "text-xs font-medium",
        up ? "text-green-600" : "text-red-500",
      )}
    >
      {up ? "\u25B2" : "\u25BC"} {Math.abs(pct).toFixed(1)}%
    </span>
  )
}

export function IncomeExpenseCard({ data }: { data: IEData }) {
  const netNeg = isNegative(data.net)
  return (
    <div className="bg-white border rounded-lg p-4 flex flex-col gap-3">
      <p className="text-xs text-gray-400 uppercase tracking-wide">
        Pendapatan & Pengeluaran
      </p>
      <div className="grid grid-cols-3 gap-3">
        <div>
          <p className="text-xs text-gray-500 mb-0.5">Pendapatan</p>
          <p className="text-base font-semibold text-gray-900">
            Rp {formatIDR(data.total_pendapatan)}
          </p>
          <DeltaBadge
            current={data.total_pendapatan}
            prev={data.prev_total_pendapatan}
          />
        </div>
        <div>
          <p className="text-xs text-gray-500 mb-0.5">Pengeluaran</p>
          <p className="text-base font-semibold text-gray-900">
            Rp {formatIDR(data.total_pengeluaran)}
          </p>
          <DeltaBadge
            current={data.total_pengeluaran}
            prev={data.prev_total_pengeluaran}
          />
        </div>
        <div>
          <p className="text-xs text-gray-500 mb-0.5">Laba / Rugi</p>
          <p
            className={cn(
              "text-base font-semibold",
              netNeg ? "text-red-600" : "text-green-700",
            )}
          >
            Rp {formatIDR(data.net)}
          </p>
          <DeltaBadge current={data.net} prev={data.prev_net} />
        </div>
      </div>
    </div>
  )
}
