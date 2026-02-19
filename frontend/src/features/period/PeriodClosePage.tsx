import { useState } from "react"
import { AlertTriangle, CheckCircle2, Info } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import {
  Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter,
  DialogDescription,
} from "@/components/ui/dialog"
import {
  useListPeriods,
  useGetChecklist,
  useClosePeriod,
  useReopenPeriod,
  type FiscalPeriod,
} from "./usePeriod"

const BULAN = [
  "Januari", "Februari", "Maret", "April", "Mei", "Juni",
  "Juli", "Agustus", "September", "Oktober", "November", "Desember",
]

function formatPeriod(year: number, month: number): string {
  return `${BULAN[month - 1]} ${year}`
}

function formatDate(dateStr: string | undefined): string {
  if (!dateStr) return "-"
  const d = new Date(dateStr)
  return d.toLocaleDateString("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
  })
}

export default function PeriodClosePage() {
  const { data: periods, isLoading, error } = useListPeriods()
  const closePeriod = useClosePeriod()
  const reopenPeriod = useReopenPeriod()

  // Close flow state
  const [closeFlowPeriod, setCloseFlowPeriod] = useState<FiscalPeriod | null>(null)
  const [closeStep, setCloseStep] = useState<"checklist" | "confirm">("checklist")

  // Reopen flow state
  const [reopenPeriodData, setReopenPeriodData] = useState<FiscalPeriod | null>(null)

  function handleStartClose(period: FiscalPeriod) {
    setCloseFlowPeriod(period)
    setCloseStep("checklist")
  }

  function handleConfirmClose() {
    if (!closeFlowPeriod) return
    closePeriod.mutate(closeFlowPeriod.id, {
      onSuccess: () => {
        toast.success(
          `Periode ${formatPeriod(closeFlowPeriod.year, closeFlowPeriod.month)} berhasil ditutup. Jurnal penutup telah dibuat.`,
        )
        setCloseFlowPeriod(null)
      },
      onError: (err) => {
        toast.error(err.message || "Gagal menutup periode.")
      },
    })
  }

  function handleConfirmReopen() {
    if (!reopenPeriodData) return
    reopenPeriod.mutate(reopenPeriodData.id, {
      onSuccess: () => {
        toast.success(
          `Periode ${formatPeriod(reopenPeriodData.year, reopenPeriodData.month)} berhasil dibuka kembali.`,
        )
        setReopenPeriodData(null)
      },
      onError: (err) => {
        toast.error(err.message || "Gagal membuka kembali periode.")
      },
    })
  }

  if (error) {
    return (
      <div className="flex items-center justify-center h-64 text-red-500 text-sm">
        Gagal memuat data. Coba refresh halaman.
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-semibold text-gray-900">Tutup Periode</h1>
        <p className="text-sm text-gray-500 mt-0.5">
          Kelola periode akuntansi dan tutup buku bulanan
        </p>
      </div>

      <div className="border rounded-lg bg-white overflow-hidden">
        {isLoading ? (
          <div className="p-4 space-y-3">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-10 w-full" />
            ))}
          </div>
        ) : !periods || periods.length === 0 ? (
          <div className="flex items-center justify-center h-48 text-gray-400 text-sm">
            Periode akuntansi akan dibuat otomatis saat transaksi diproses.
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Periode</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Ditutup Oleh</TableHead>
                <TableHead>Tanggal Tutup</TableHead>
                <TableHead>Aksi</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {periods.map((p: FiscalPeriod) => (
                <TableRow key={p.id}>
                  <TableCell className="font-medium">
                    {formatPeriod(p.year, p.month)}
                  </TableCell>
                  <TableCell>
                    <Badge
                      className={
                        p.status === "closed"
                          ? "bg-gray-100 text-gray-800"
                          : "bg-green-100 text-green-800"
                      }
                      variant="outline"
                    >
                      {p.status === "closed" ? "Tertutup" : "Terbuka"}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-sm text-gray-600">
                    {p.closed_by ? `User #${p.closed_by}` : "-"}
                  </TableCell>
                  <TableCell className="text-sm text-gray-600">
                    {formatDate(p.closed_at)}
                  </TableCell>
                  <TableCell>
                    {p.status === "open" ? (
                      <Button size="sm" onClick={() => handleStartClose(p)}>
                        Tutup Periode
                      </Button>
                    ) : (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setReopenPeriodData(p)}
                      >
                        Buka Kembali
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </div>

      {/* Close Period Flow Dialog */}
      <Dialog
        open={!!closeFlowPeriod}
        onOpenChange={(open) => {
          if (!open) setCloseFlowPeriod(null)
        }}
      >
        <DialogContent className="sm:max-w-lg">
          {closeFlowPeriod && closeStep === "checklist" && (
            <ChecklistStep
              periodId={closeFlowPeriod.id}
              year={closeFlowPeriod.year}
              month={closeFlowPeriod.month}
              onNext={() => setCloseStep("confirm")}
              onCancel={() => setCloseFlowPeriod(null)}
            />
          )}
          {closeFlowPeriod && closeStep === "confirm" && (
            <>
              <DialogHeader>
                <DialogTitle>
                  Tutup periode {formatPeriod(closeFlowPeriod.year, closeFlowPeriod.month)}?
                </DialogTitle>
                <DialogDescription>
                  Konfirmasi penutupan periode akuntansi.
                </DialogDescription>
              </DialogHeader>
              <div className="space-y-3 text-sm text-gray-600">
                <p>
                  Sistem akan membuat jurnal penutup secara otomatis (menutup akun
                  pendapatan dan beban ke Laba Ditahan).
                </p>
                <p>
                  Periode yang ditutup tidak dapat menerima posting baru.
                </p>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setCloseStep("checklist")}>
                  Kembali
                </Button>
                <Button onClick={handleConfirmClose} disabled={closePeriod.isPending}>
                  {closePeriod.isPending ? "Menutup..." : "Tutup Periode"}
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>

      {/* Reopen Period Dialog */}
      <Dialog
        open={!!reopenPeriodData}
        onOpenChange={(open) => {
          if (!open) setReopenPeriodData(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          {reopenPeriodData && (
            <>
              <DialogHeader>
                <DialogTitle>
                  Buka kembali periode{" "}
                  {formatPeriod(reopenPeriodData.year, reopenPeriodData.month)}?
                </DialogTitle>
                <DialogDescription>
                  Konfirmasi pembukaan kembali periode akuntansi.
                </DialogDescription>
              </DialogHeader>
              <div className="space-y-3 text-sm text-gray-600">
                <div className="flex items-start gap-2 p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
                  <AlertTriangle className="h-5 w-5 text-yellow-600 shrink-0 mt-0.5" />
                  <div>
                    <p className="font-medium text-yellow-800">Perhatian</p>
                    <p className="text-yellow-700 mt-1">
                      Jurnal penutup yang telah dibuat akan di-void (dibatalkan).
                    </p>
                  </div>
                </div>
                <p>Periode akan dapat menerima posting baru kembali.</p>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setReopenPeriodData(null)}>
                  Batal
                </Button>
                <Button
                  variant="destructive"
                  onClick={handleConfirmReopen}
                  disabled={reopenPeriod.isPending}
                >
                  {reopenPeriod.isPending ? "Membuka..." : "Buka Kembali"}
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

// --- Checklist Step Component ---

function ChecklistStep({
  periodId,
  year,
  month,
  onNext,
  onCancel,
}: {
  periodId: number
  year: number
  month: number
  onNext: () => void
  onCancel: () => void
}) {
  const { data: checklist, isLoading } = useGetChecklist(periodId)

  return (
    <>
      <DialogHeader>
        <DialogTitle>
          Checklist Tutup Periode {formatPeriod(year, month)}
        </DialogTitle>
        <DialogDescription>
          Periksa kondisi periode sebelum menutup.
        </DialogDescription>
      </DialogHeader>

      {isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      ) : checklist ? (
        <div className="space-y-3">
          {/* Pending transactions */}
          <div
            className={`flex items-start gap-3 p-3 rounded-lg border ${
              checklist.pending_transactions > 0
                ? "bg-yellow-50 border-yellow-200"
                : "bg-green-50 border-green-200"
            }`}
          >
            {checklist.pending_transactions > 0 ? (
              <AlertTriangle className="h-5 w-5 text-yellow-600 shrink-0 mt-0.5" />
            ) : (
              <CheckCircle2 className="h-5 w-5 text-green-600 shrink-0 mt-0.5" />
            )}
            <div className="text-sm">
              <p className={checklist.pending_transactions > 0 ? "text-yellow-800 font-medium" : "text-green-800 font-medium"}>
                Transaksi belum dikategorisasi: {checklist.pending_transactions}
              </p>
            </div>
          </div>

          {/* Unresolved rekon items */}
          <div
            className={`flex items-start gap-3 p-3 rounded-lg border ${
              checklist.unresolved_rekon_items > 0
                ? "bg-yellow-50 border-yellow-200"
                : "bg-green-50 border-green-200"
            }`}
          >
            {checklist.unresolved_rekon_items > 0 ? (
              <AlertTriangle className="h-5 w-5 text-yellow-600 shrink-0 mt-0.5" />
            ) : (
              <CheckCircle2 className="h-5 w-5 text-green-600 shrink-0 mt-0.5" />
            )}
            <div className="text-sm">
              <p className={checklist.unresolved_rekon_items > 0 ? "text-yellow-800 font-medium" : "text-green-800 font-medium"}>
                Item rekonsiliasi belum diselesaikan: {checklist.unresolved_rekon_items}
              </p>
            </div>
          </div>

          {/* Closing entries */}
          <div
            className={`flex items-start gap-3 p-3 rounded-lg border ${
              checklist.has_closing_entries
                ? "bg-blue-50 border-blue-200"
                : "bg-gray-50 border-gray-200"
            }`}
          >
            <Info className="h-5 w-5 text-blue-600 shrink-0 mt-0.5" />
            <div className="text-sm">
              <p className={checklist.has_closing_entries ? "text-blue-800 font-medium" : "text-gray-600 font-medium"}>
                {checklist.has_closing_entries
                  ? "Jurnal penutup sudah ada"
                  : "Jurnal penutup belum dibuat"}
              </p>
            </div>
          </div>

          {/* Advisory note */}
          <div className="flex items-start gap-2 p-3 bg-gray-50 border border-gray-200 rounded-lg">
            <Info className="h-4 w-4 text-gray-500 shrink-0 mt-0.5" />
            <p className="text-xs text-gray-500">
              Checklist ini bersifat informasi. Anda tetap dapat menutup periode
              meskipun ada item yang belum selesai.
            </p>
          </div>
        </div>
      ) : (
        <div className="text-sm text-red-500">Gagal memuat checklist.</div>
      )}

      <DialogFooter>
        <Button variant="outline" onClick={onCancel}>
          Batal
        </Button>
        <Button onClick={onNext}>Lanjut</Button>
      </DialogFooter>
    </>
  )
}
