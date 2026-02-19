import { useState, useMemo } from "react"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { CoaPicker } from "@/features/transactions/CoaPicker"
import { useCoaTree } from "@/features/coa/useCoa"
import { useAccountLedger, type LedgerEntry } from "./useJournals"

const amountFormatter = new Intl.NumberFormat("id-ID")

function formatAmount(amount: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  return amountFormatter.format(num)
}

function getDefaultDateRange() {
  const now = new Date()
  const year = now.getFullYear()
  const month = now.getMonth()
  const start = new Date(year, month, 1)
  const startStr = start.toISOString().split("T")[0]
  const endStr = now.toISOString().split("T")[0]
  return { startStr, endStr }
}

export default function JournalLedgerPage() {
  const defaults = useMemo(() => getDefaultDateRange(), [])
  const [startDate, setStartDate] = useState(defaults.startStr)
  const [endDate, setEndDate] = useState(defaults.endStr)
  const [accountId, setAccountId] = useState<number | null>(null)
  const [accountName, setAccountName] = useState<string>("")

  const { data: accounts = [] } = useCoaTree()
  const { data: ledger = [], isLoading } = useAccountLedger(
    accountId ?? 0,
    startDate,
    endDate,
  )

  // Determine normal_balance for running balance computation
  const selectedAccount = useMemo(
    () => accounts.find((a) => a.id === accountId),
    [accounts, accountId],
  )
  const isDebitNormal = selectedAccount?.normal_balance === "debit"

  // Compute running balance (reversed because data is DESC)
  const ledgerWithBalance = useMemo(() => {
    if (!ledger.length) return []
    // Data is ordered DESC by date. Compute balance from bottom (oldest) to top (newest).
    const reversed = [...ledger].reverse()
    let running = 0
    const withBalance = reversed.map((entry) => {
      const amount = parseFloat(entry.amount) || 0
      if (isDebitNormal) {
        // Asset/expense: balance increases with debit
        running += entry.side === "debit" ? amount : -amount
      } else {
        // Liability/equity/revenue: balance increases with credit
        running += entry.side === "credit" ? amount : -amount
      }
      return { ...entry, runningBalance: running }
    })
    // Reverse back to DESC order for display
    return withBalance.reverse()
  }, [ledger, isDebitNormal])

  const handleAccountSelect = (id: number, _code: string, name: string) => {
    setAccountId(id)
    setAccountName(name)
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold text-gray-900">Buku Besar</h1>
        <div className="flex items-center gap-2">
          <Input
            type="date"
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
            className="w-[160px]"
          />
          <span className="text-sm text-muted-foreground">s/d</span>
          <Input
            type="date"
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
            className="w-[160px]"
          />
        </div>
      </div>

      <div className="max-w-md">
        <label className="text-sm font-medium mb-1 block">Pilih Akun</label>
        <CoaPicker
          value={accountId}
          onSelect={handleAccountSelect}
          placeholder="Pilih akun untuk melihat buku besar..."
        />
      </div>

      {!accountId ? (
        <div className="py-8 text-center text-muted-foreground">
          Pilih akun untuk melihat buku besarnya.
        </div>
      ) : isLoading ? (
        <div className="py-8 text-center text-muted-foreground">
          Memuat buku besar...
        </div>
      ) : ledgerWithBalance.length === 0 ? (
        <div className="py-8 text-center text-muted-foreground">
          Tidak ada entri jurnal untuk akun ini dalam periode yang dipilih.
        </div>
      ) : (
        <>
          {accountName && (
            <div className="flex items-center gap-2">
              <Badge variant="outline" className="text-sm">
                {accountName}
              </Badge>
              <span className="text-sm text-muted-foreground">
                {ledgerWithBalance.length} entri
              </span>
            </div>
          )}
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Tanggal</TableHead>
                <TableHead>No. Jurnal</TableHead>
                <TableHead>Deskripsi</TableHead>
                <TableHead className="text-right">Debit</TableHead>
                <TableHead className="text-right">Kredit</TableHead>
                <TableHead className="text-right">Saldo</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {ledgerWithBalance.map((entry, idx) => (
                <LedgerRow key={`${entry.journal_entry_id}-${idx}`} entry={entry} />
              ))}
            </TableBody>
          </Table>
        </>
      )}
    </div>
  )
}

function LedgerRow({
  entry,
}: {
  entry: LedgerEntry & { runningBalance: number }
}) {
  const desc = entry.line_description || entry.entry_description
  return (
    <TableRow className={entry.is_void ? "opacity-60" : ""}>
      <TableCell className={`text-sm ${entry.is_void ? "line-through" : ""}`}>
        {entry.entry_date}
      </TableCell>
      <TableCell
        className={`font-mono text-sm ${entry.is_void ? "line-through" : ""}`}
      >
        {entry.entry_number}
        {entry.is_void && (
          <Badge variant="destructive" className="ml-2 text-xs">
            VOID
          </Badge>
        )}
      </TableCell>
      <TableCell
        className={`text-sm max-w-[300px] ${entry.is_void ? "line-through" : ""}`}
      >
        {desc && desc.length > 50 ? desc.slice(0, 50) + "..." : desc}
      </TableCell>
      <TableCell className="text-right font-mono text-sm">
        {entry.side === "debit" ? formatAmount(entry.amount) : ""}
      </TableCell>
      <TableCell className="text-right font-mono text-sm">
        {entry.side === "credit" ? formatAmount(entry.amount) : ""}
      </TableCell>
      <TableCell className="text-right font-mono text-sm font-medium">
        {amountFormatter.format(Math.abs(entry.runningBalance))}
        {entry.runningBalance < 0 && (
          <span className="text-red-500 ml-1">CR</span>
        )}
      </TableCell>
    </TableRow>
  )
}
