import { useMemo, useState } from "react"
import { useNavigate, useParams } from "react-router-dom"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import { useImportPreview, useImportStatus, useConfirmImport } from "./useImport"

function formatAmount(amount: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  return new Intl.NumberFormat("id-ID", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Math.abs(num))
}

export default function ImportPreviewPage() {
  const { id } = useParams<{ id: string }>()
  const importId = Number(id)
  const navigate = useNavigate()
  const { data: importInfo } = useImportStatus(importId, false)
  const { data: transactions, isLoading } = useImportPreview(importId)
  const confirm = useConfirmImport()

  // Initialize selected: non-duplicates checked, duplicates unchecked.
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [initialized, setInitialized] = useState(false)

  useMemo(() => {
    if (transactions && !initialized) {
      const initial = new Set<number>()
      for (const tx of transactions) {
        if (!tx.is_duplicate) {
          initial.add(tx.index)
        }
      }
      setSelected(initial)
      setInitialized(true)
    }
  }, [transactions, initialized])

  const duplicateCount = transactions?.filter((tx) => tx.is_duplicate).length ?? 0

  function toggleSelect(index: number) {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(index)) {
        next.delete(index)
      } else {
        next.add(index)
      }
      return next
    })
  }

  function selectAll() {
    if (!transactions) return
    setSelected(new Set(transactions.map((tx) => tx.index)))
  }

  function deselectAll() {
    setSelected(new Set())
  }

  function handleConfirm() {
    const indices = Array.from(selected).sort((a, b) => a - b)
    confirm.mutate(
      { importId, selectedIndices: indices },
      {
        onSuccess: (data) => {
          toast.success(`${data.count} transaksi berhasil diimport`)
          navigate("/staging")
        },
        onError: (err) => {
          toast.error("Konfirmasi gagal", { description: err.message })
        },
      },
    )
  }

  if (isLoading) {
    return (
      <div className="space-y-4">
        <h1 className="text-2xl font-semibold text-gray-900">Preview Import</h1>
        <p className="text-gray-500">Memuat...</p>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-gray-900">
        Preview Import {importInfo?.filename ? `- ${importInfo.filename}` : ""}
      </h1>

      <div className="flex items-center justify-between">
        <p className="text-sm text-gray-600">
          {transactions?.length ?? 0} transaksi ditemukan
          {duplicateCount > 0 && `, ${duplicateCount} duplikat`}
        </p>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={selectAll}>
            Pilih Semua
          </Button>
          <Button variant="outline" size="sm" onClick={deselectAll}>
            Hapus Semua
          </Button>
        </div>
      </div>

      <div className="rounded-md border overflow-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-10"></TableHead>
              <TableHead>Tanggal</TableHead>
              <TableHead>Deskripsi</TableHead>
              <TableHead className="text-right">Nominal</TableHead>
              <TableHead>Tipe</TableHead>
              <TableHead>Tag</TableHead>
              <TableHead>Status</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {transactions?.map((tx) => (
              <TableRow key={tx.index} className={tx.is_duplicate ? "opacity-60" : ""}>
                <TableCell>
                  <Checkbox
                    checked={selected.has(tx.index)}
                    onCheckedChange={() => toggleSelect(tx.index)}
                  />
                </TableCell>
                <TableCell className="whitespace-nowrap">{tx.date}</TableCell>
                <TableCell className="max-w-xs truncate" title={tx.description}>
                  {tx.description}
                </TableCell>
                <TableCell
                  className={`text-right whitespace-nowrap font-mono ${
                    tx.direction === "debit" ? "text-red-600" : "text-green-600"
                  }`}
                >
                  {tx.direction === "debit" ? "-" : "+"}{formatAmount(tx.amount)}
                </TableCell>
                <TableCell>
                  <Badge
                    variant="outline"
                    className={
                      tx.direction === "debit"
                        ? "border-red-200 text-red-700"
                        : "border-green-200 text-green-700"
                    }
                  >
                    {tx.direction === "debit" ? "Debit" : "Kredit"}
                  </Badge>
                </TableCell>
                <TableCell>
                  {tx.tag && (
                    <Badge variant="secondary" className="text-xs">
                      {tx.tag}
                    </Badge>
                  )}
                </TableCell>
                <TableCell>
                  {tx.is_duplicate && (
                    <Badge variant="destructive" className="text-xs">
                      Duplikat
                    </Badge>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>

      <div className="flex justify-end">
        <Button
          onClick={handleConfirm}
          disabled={selected.size === 0 || confirm.isPending}
        >
          {confirm.isPending
            ? "Memproses..."
            : `Konfirmasi ${selected.size} transaksi`}
        </Button>
      </div>
    </div>
  )
}
