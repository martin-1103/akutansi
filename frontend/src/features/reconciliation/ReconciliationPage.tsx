import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { Plus } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import {
  Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter,
} from "@/components/ui/dialog"
import { formatIDR } from "@/lib/formatNumber"
import { useListBankAccounts } from "@/features/bank/useBankAccounts"
import { useListSessions, useCreateSession, type SessionResponse } from "./useReconciliation"

function getDefaultPeriod() {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, "0")
  return {
    start: `${y}-${m}-01`,
    end: `${y}-${m}-${new Date(y, now.getMonth() + 1, 0).getDate()}`,
  }
}

export default function ReconciliationPage() {
  const navigate = useNavigate()
  const { data: sessions, isLoading, error } = useListSessions()
  const { data: bankAccounts } = useListBankAccounts()
  const createSession = useCreateSession()

  const [dialogOpen, setDialogOpen] = useState(false)
  const defaultPeriod = getDefaultPeriod()
  const [bankAccountId, setBankAccountId] = useState<number>(0)
  const [periodStart, setPeriodStart] = useState(defaultPeriod.start)
  const [periodEnd, setPeriodEnd] = useState(defaultPeriod.end)
  const [balanceSource, setBalanceSource] = useState<"auto" | "manual">("auto")
  const [manualBalance, setManualBalance] = useState("")
  const [notes, setNotes] = useState("")

  function handleOpenCreate() {
    const dp = getDefaultPeriod()
    setBankAccountId(0)
    setPeriodStart(dp.start)
    setPeriodEnd(dp.end)
    setBalanceSource("auto")
    setManualBalance("")
    setNotes("")
    setDialogOpen(true)
  }

  function handleSubmit() {
    if (!bankAccountId) {
      toast.error("Pilih rekening bank terlebih dahulu.")
      return
    }
    createSession.mutate(
      {
        bank_account_id: bankAccountId,
        period_start: periodStart,
        period_end: periodEnd,
        bank_balance: balanceSource === "manual" ? manualBalance : undefined,
        bank_balance_source: balanceSource,
        notes,
      },
      {
        onSuccess: () => {
          toast.success("Sesi rekonsiliasi berhasil dibuat.")
          setDialogOpen(false)
        },
        onError: (err) => {
          toast.error(err.message || "Gagal membuat sesi.")
        },
      },
    )
  }

  const sorted = sessions
    ? [...sessions].sort(
        (a, b) => new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime(),
      )
    : []

  if (error) {
    return (
      <div className="flex items-center justify-center h-64 text-red-500 text-sm">
        Gagal memuat data. Coba refresh halaman.
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900">Rekonsiliasi Bank</h1>
          <p className="text-sm text-gray-500 mt-0.5">
            {sorted.length} sesi rekonsiliasi
          </p>
        </div>
        <Button onClick={handleOpenCreate}>
          <Plus className="h-4 w-4 mr-2" />
          Buat Sesi Baru
        </Button>
      </div>

      <div className="border rounded-lg bg-white overflow-hidden">
        {isLoading ? (
          <div className="p-4 space-y-3">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-10 w-full" />
            ))}
          </div>
        ) : sorted.length === 0 ? (
          <div className="flex items-center justify-center h-48 text-gray-400 text-sm">
            Belum ada sesi rekonsiliasi. Buat sesi baru untuk memulai.
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Bank</TableHead>
                <TableHead>Periode</TableHead>
                <TableHead className="text-right">Saldo Buku</TableHead>
                <TableHead className="text-right">Saldo Bank</TableHead>
                <TableHead className="text-right">Selisih</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-center">Item Terbuka</TableHead>
                <TableHead>Aksi</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {sorted.map((s: SessionResponse) => {
                const diff = parseFloat(s.difference)
                const diffFmt = formatIDR(s.difference)
                const bookFmt = formatIDR(s.book_balance)
                const bankFmt = formatIDR(s.bank_balance)
                return (
                  <TableRow key={s.id}>
                    <TableCell>
                      <div className="font-medium">{s.bank_account_name}</div>
                      <div className="text-xs text-gray-500">{s.bank_name}</div>
                    </TableCell>
                    <TableCell className="text-sm">
                      {s.period_start} s.d. {s.period_end}
                    </TableCell>
                    <TableCell className={`text-right ${bookFmt.isNegative ? "text-red-600" : ""}`}>
                      {bookFmt.text}
                    </TableCell>
                    <TableCell className={`text-right ${bankFmt.isNegative ? "text-red-600" : ""}`}>
                      {bankFmt.text}
                    </TableCell>
                    <TableCell
                      className={`text-right font-medium ${
                        diff === 0 ? "text-green-600" : "text-red-600"
                      }`}
                    >
                      {diffFmt.text}
                    </TableCell>
                    <TableCell>
                      <Badge
                        className={
                          s.status === "completed"
                            ? "bg-green-100 text-green-800"
                            : "bg-yellow-100 text-yellow-800"
                        }
                        variant="outline"
                      >
                        {s.status === "completed" ? "Selesai" : "Draft"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-center">{s.unresolved_count}</TableCell>
                    <TableCell>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => navigate(`/reconciliation/${s.id}`)}
                      >
                        Buka
                      </Button>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        )}
      </div>

      {/* Create session dialog */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Buat Sesi Rekonsiliasi</DialogTitle>
          </DialogHeader>

          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label>Rekening Bank</Label>
              <select
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={bankAccountId}
                onChange={(e) => setBankAccountId(Number(e.target.value))}
              >
                <option value={0}>Pilih rekening...</option>
                {bankAccounts?.map((ba) => (
                  <option key={ba.id} value={ba.id}>
                    {ba.bank_name} - {ba.name} ({ba.account_number})
                  </option>
                ))}
              </select>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Periode Mulai</Label>
                <Input
                  type="date"
                  value={periodStart}
                  onChange={(e) => setPeriodStart(e.target.value)}
                />
              </div>
              <div className="space-y-1.5">
                <Label>Periode Akhir</Label>
                <Input
                  type="date"
                  value={periodEnd}
                  onChange={(e) => setPeriodEnd(e.target.value)}
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label>Sumber Saldo Bank</Label>
              <div className="flex gap-4">
                <label className="flex items-center gap-2 text-sm cursor-pointer">
                  <input
                    type="radio"
                    name="balanceSource"
                    checked={balanceSource === "auto"}
                    onChange={() => setBalanceSource("auto")}
                  />
                  Otomatis (dari mutasi)
                </label>
                <label className="flex items-center gap-2 text-sm cursor-pointer">
                  <input
                    type="radio"
                    name="balanceSource"
                    checked={balanceSource === "manual"}
                    onChange={() => setBalanceSource("manual")}
                  />
                  Manual
                </label>
              </div>
            </div>

            {balanceSource === "manual" && (
              <div className="space-y-1.5">
                <Label>Saldo Bank Akhir</Label>
                <Input
                  type="number"
                  step="0.01"
                  placeholder="0.00"
                  value={manualBalance}
                  onChange={(e) => setManualBalance(e.target.value)}
                />
              </div>
            )}

            <div className="space-y-1.5">
              <Label>Catatan (opsional)</Label>
              <Textarea
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                rows={2}
                placeholder="Catatan untuk sesi ini..."
              />
            </div>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              Batal
            </Button>
            <Button onClick={handleSubmit} disabled={createSession.isPending}>
              {createSession.isPending ? "Membuat..." : "Buat Sesi"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
