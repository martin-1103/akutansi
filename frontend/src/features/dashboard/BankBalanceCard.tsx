import type { BankBalanceCard as BankBalanceData, ReconBadge } from "./useDashboard"
import { formatIDR, isNegative } from "./useDashboard"
import { cn } from "@/lib/utils"

const BADGE_COLORS: Record<string, string> = {
  green: "bg-green-500",
  yellow: "bg-yellow-400",
  red: "bg-red-500",
  gray: "bg-gray-300",
}

const BADGE_LABELS: Record<string, string> = {
  green: "Lunas",
  yellow: "Sebagian",
  red: "Belum",
  gray: "\u2014",
}

function ReconDot({ badge }: { badge: ReconBadge }) {
  const color = BADGE_COLORS[badge.color] ?? BADGE_COLORS.gray
  const label = BADGE_LABELS[badge.color] ?? "\u2014"
  return (
    <span className="flex items-center gap-1 text-xs text-gray-500">
      <span className={cn("inline-block w-2 h-2 rounded-full", color)} />
      {label}
    </span>
  )
}

export function BankCard({ card }: { card: BankBalanceData }) {
  const saldo = card.saldo
  const neg = isNegative(saldo)
  return (
    <div className="bg-white border rounded-lg p-4 flex flex-col gap-2">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-xs text-gray-400 uppercase tracking-wide">
            {card.bank_name}
          </p>
          <p className="text-sm font-medium text-gray-800 mt-0.5">
            {card.name}
          </p>
        </div>
        <ReconDot badge={card.recon_status} />
      </div>
      <div>
        {saldo === null ? (
          <p className="text-sm text-gray-400 italic">Saldo tidak tersedia</p>
        ) : (
          <p
            className={cn(
              "text-xl font-semibold",
              neg ? "text-red-600" : "text-gray-900",
            )}
          >
            Rp {formatIDR(saldo)}
          </p>
        )}
      </div>
    </div>
  )
}
