import { useState } from "react"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogDescription,
} from "@/components/ui/dialog"
import { usePeriods, useClosePeriod, useReopenPeriod, type FiscalPeriod } from "./usePeriods"

const MONTH_NAMES = [
  "Januari",
  "Februari",
  "Maret",
  "April",
  "Mei",
  "Juni",
  "Juli",
  "Agustus",
  "September",
  "Oktober",
  "November",
  "Desember",
]

function formatPeriodLabel(period: FiscalPeriod): string {
  const monthName = MONTH_NAMES[period.month - 1] ?? String(period.month)
  return `${monthName} ${period.year}`
}

export default function PeriodsPage() {
  const { data: periods = [], isLoading } = usePeriods()
  const closePeriod = useClosePeriod()
  const reopenPeriod = useReopenPeriod()
  const [confirmPeriod, setConfirmPeriod] = useState<FiscalPeriod | null>(null)
  const [confirmAction, setConfirmAction] = useState<"close" | "reopen">("close")

  const openConfirm = (period: FiscalPeriod, action: "close" | "reopen") => {
    setConfirmPeriod(period)
    setConfirmAction(action)
  }

  const handleConfirm = () => {
    if (!confirmPeriod) return
    if (confirmAction === "close") {
      closePeriod.mutate(confirmPeriod.id, {
        onSuccess: () => setConfirmPeriod(null),
      })
    } else {
      reopenPeriod.mutate(confirmPeriod.id, {
        onSuccess: () => setConfirmPeriod(null),
      })
    }
  }

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-gray-900">Periode Fiskal</h1>

      {isLoading ? (
        <div className="py-8 text-center text-muted-foreground">
          Memuat periode...
        </div>
      ) : periods.length === 0 ? (
        <div className="py-8 text-center text-muted-foreground">
          Belum ada periode fiskal. Periode dibuat otomatis saat jurnal diposting.
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Periode</TableHead>
              <TableHead>Tanggal Mulai</TableHead>
              <TableHead>Tanggal Akhir</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Ditutup</TableHead>
              <TableHead className="w-32">Aksi</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {periods.map((period) => (
              <TableRow key={period.id}>
                <TableCell className="font-medium">
                  {formatPeriodLabel(period)}
                </TableCell>
                <TableCell className="text-sm">{period.start_date}</TableCell>
                <TableCell className="text-sm">{period.end_date}</TableCell>
                <TableCell>
                  {period.status === "open" ? (
                    <Badge className="bg-green-100 text-green-700 hover:bg-green-100">
                      Buka
                    </Badge>
                  ) : (
                    <Badge variant="destructive" className="text-xs">
                      Tutup
                    </Badge>
                  )}
                </TableCell>
                <TableCell className="text-sm text-muted-foreground">
                  {period.closed_at
                    ? new Date(period.closed_at).toLocaleDateString("id-ID")
                    : "-"}
                </TableCell>
                <TableCell>
                  {period.status === "open" ? (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => openConfirm(period, "close")}
                    >
                      Tutup Periode
                    </Button>
                  ) : (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => openConfirm(period, "reopen")}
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

      <Dialog
        open={!!confirmPeriod}
        onOpenChange={(o) => !o && setConfirmPeriod(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {confirmAction === "close" ? "Tutup Periode" : "Buka Kembali Periode"}
            </DialogTitle>
            <DialogDescription>
              {confirmAction === "close"
                ? `Apakah Anda yakin ingin menutup ${confirmPeriod ? formatPeriodLabel(confirmPeriod) : ""}? Tidak ada jurnal baru yang bisa diposting ke periode ini.`
                : `Buka kembali ${confirmPeriod ? formatPeriodLabel(confirmPeriod) : ""}? Jurnal baru akan bisa diposting.`}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setConfirmPeriod(null)}>
              Batal
            </Button>
            <Button
              variant={confirmAction === "close" ? "destructive" : "default"}
              onClick={handleConfirm}
              disabled={closePeriod.isPending || reopenPeriod.isPending}
            >
              {confirmAction === "close" ? "Tutup" : "Buka Kembali"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
