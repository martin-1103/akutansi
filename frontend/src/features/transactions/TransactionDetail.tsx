import { useState } from "react"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { CoaPicker } from "./CoaPicker"
import {
  useTransaction,
  useCategorize,
  useApprove,
  useReject,
} from "./useTransactions"

const amountFormatter = new Intl.NumberFormat("id-ID")

const sourceBadgeLabel: Record<string, string> = {
  manual: "Manual",
  rule: "Rule",
  dedicated_account: "Dedicated",
}

interface TransactionDetailProps {
  transactionId: number | null
  open: boolean
  onClose: () => void
}

export function TransactionDetail({
  transactionId,
  open,
  onClose,
}: TransactionDetailProps) {
  const { data: tx, isLoading } = useTransaction(transactionId ?? 0)
  const categorize = useCategorize()
  const approve = useApprove()
  const rejectMutation = useReject()
  const [rejectNote, setRejectNote] = useState("")
  const [showRejectInput, setShowRejectInput] = useState(false)

  const canCategorize =
    tx?.status === "pending" || tx?.status === "rejected"
  const canApprove = tx?.status === "categorized"

  const handleCategorize = (coaId: number, _code: string, _name: string) => {
    if (!tx) return
    categorize.mutate({ id: tx.id, coa_id: coaId })
  }

  const handleApprove = () => {
    if (!tx) return
    approve.mutate(tx.id)
  }

  const handleReject = () => {
    if (!tx || !rejectNote.trim()) return
    rejectMutation.mutate(
      { id: tx.id, note: rejectNote.trim() },
      {
        onSuccess: () => {
          setRejectNote("")
          setShowRejectInput(false)
        },
      },
    )
  }

  return (
    <Sheet open={open} onOpenChange={(o) => !o && onClose()}>
      <SheetContent className="overflow-y-auto sm:max-w-lg">
        <SheetHeader>
          <SheetTitle>Detail Transaksi</SheetTitle>
          <SheetDescription>
            {tx ? `ID: ${tx.id}` : "Memuat..."}
          </SheetDescription>
        </SheetHeader>

        {isLoading || !tx ? (
          <div className="p-4 text-muted-foreground">Memuat...</div>
        ) : (
          <div className="space-y-6 px-4 pb-6">
            {/* Basic info */}
            <div className="space-y-3">
              <DetailRow label="Tanggal" value={tx.transaction_date} />
              <DetailRow label="Bank" value={`${tx.bank_name} - ${tx.bank_account_name}`} />
              <DetailRow label="Deskripsi" value={tx.description} />
              <DetailRow
                label="Jumlah"
                value={
                  <span
                    className={`font-mono ${tx.direction === "credit" ? "text-green-600" : "text-red-600"}`}
                  >
                    {tx.direction === "credit" ? "+" : "-"}
                    {amountFormatter.format(Math.abs(parseFloat(tx.amount)))}
                  </span>
                }
              />
              <DetailRow
                label="Saldo Setelah"
                value={
                  <span className="font-mono">
                    {amountFormatter.format(parseFloat(tx.balance_after))}
                  </span>
                }
              />
              <DetailRow
                label="Arah"
                value={tx.direction === "credit" ? "Dana Masuk" : "Dana Keluar"}
              />
              <DetailRow
                label="Status"
                value={
                  <Badge variant="outline">{tx.status}</Badge>
                }
              />
              {tx.categorization_source && (
                <DetailRow
                  label="Sumber"
                  value={
                    <Badge variant="outline">
                      {sourceBadgeLabel[tx.categorization_source] ??
                        tx.categorization_source}
                    </Badge>
                  }
                />
              )}
            </div>

            {/* Category */}
            <div className="space-y-2">
              <h3 className="text-sm font-medium">Kategori</h3>
              {tx.coa_code ? (
                <div className="text-sm">
                  <span className="font-mono">{tx.coa_code}</span>{" "}
                  <span className="text-muted-foreground">{tx.coa_name}</span>
                </div>
              ) : (
                <div className="text-sm text-muted-foreground">
                  Belum dikategorikan
                </div>
              )}
              {canCategorize && (
                <div className="pt-1">
                  <CoaPicker
                    value={tx.coa_id}
                    onSelect={handleCategorize}
                    placeholder="Pilih kategori..."
                  />
                </div>
              )}
            </div>

            {/* Approval actions */}
            {canApprove && (
              <div className="space-y-2">
                <h3 className="text-sm font-medium">Persetujuan</h3>
                <div className="flex gap-2">
                  <Button size="sm" onClick={handleApprove}>
                    Setujui
                  </Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    onClick={() => setShowRejectInput(true)}
                  >
                    Tolak
                  </Button>
                </div>
                {showRejectInput && (
                  <div className="flex gap-2 pt-2">
                    <Input
                      value={rejectNote}
                      onChange={(e) => setRejectNote(e.target.value)}
                      placeholder="Alasan penolakan..."
                      className="flex-1"
                    />
                    <Button
                      variant="destructive"
                      size="sm"
                      disabled={!rejectNote.trim()}
                      onClick={handleReject}
                    >
                      Kirim
                    </Button>
                  </div>
                )}
              </div>
            )}

            {/* Rejection info */}
            {tx.rejection_note && (
              <div className="space-y-1">
                <h3 className="text-sm font-medium text-red-600">
                  Catatan Penolakan
                </h3>
                <p className="text-sm text-red-500">{tx.rejection_note}</p>
              </div>
            )}

            {/* Timeline */}
            <div className="space-y-2">
              <h3 className="text-sm font-medium">Timeline</h3>
              <div className="space-y-1 text-xs text-muted-foreground">
                {tx.categorized_at && (
                  <p>
                    Dikategorikan: {tx.categorized_at}
                    {tx.categorized_by && ` (User ${tx.categorized_by})`}
                  </p>
                )}
                {tx.approved_at && (
                  <p>
                    Disetujui: {tx.approved_at}
                    {tx.approved_by && ` (User ${tx.approved_by})`}
                  </p>
                )}
                {tx.rejected_at && (
                  <p>
                    Ditolak: {tx.rejected_at}
                    {tx.rejected_by && ` (User ${tx.rejected_by})`}
                  </p>
                )}
              </div>
            </div>
          </div>
        )}
      </SheetContent>
    </Sheet>
  )
}

function DetailRow({
  label,
  value,
}: {
  label: string
  value: React.ReactNode
}) {
  return (
    <div className="flex justify-between gap-4">
      <span className="text-sm text-muted-foreground shrink-0">{label}</span>
      <span className="text-sm text-right">{value}</span>
    </div>
  )
}
