import { useState, useMemo } from "react"
import { CheckIcon, Eye, ThumbsUp, ThumbsDown, Tag, BookOpen } from "lucide-react"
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
import { Checkbox } from "@/components/ui/checkbox"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { CoaPicker } from "./CoaPicker"
import { TransactionDetail } from "./TransactionDetail"
import {
  useTransactions,
  useTransactionCounts,
  useCategorize,
  useBulkCategorize,
  useApprove,
  useBulkApprove,
  useReject,
  useBulkReject,
  type Transaction,
} from "./useTransactions"
import { useGenerateJournal } from "@/features/journal/useJournals"

const STATUS_OPTIONS = [
  { value: "all", label: "Semua" },
  { value: "pending", label: "Pending" },
  { value: "categorized", label: "Categorized" },
  { value: "suggested", label: "Suggested" },
  { value: "approved", label: "Approved" },
  { value: "rejected", label: "Rejected" },
  { value: "posted", label: "Posted" },
  { value: "skipped", label: "Skipped" },
]

const statusBadgeVariant: Record<string, string> = {
  pending: "bg-gray-100 text-gray-700",
  categorized: "bg-blue-100 text-blue-700",
  suggested: "bg-cyan-100 text-cyan-700",
  approved: "bg-green-100 text-green-700",
  rejected: "bg-red-100 text-red-700",
  posted: "bg-purple-100 text-purple-700",
  skipped: "bg-yellow-100 text-yellow-700",
}

const sourceBadgeLabel: Record<string, string> = {
  manual: "Manual",
  rule: "Rule",
  dedicated_account: "Dedicated",
}

const amountFormatter = new Intl.NumberFormat("id-ID")

function formatAmount(amount: string, direction: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  const formatted = amountFormatter.format(Math.abs(num))
  if (direction === "credit") {
    return `+${formatted}`
  }
  return `-${formatted}`
}

export default function TransactionListPage() {
  const [statusFilter, setStatusFilter] = useState<string>("all")
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [detailTxId, setDetailTxId] = useState<number | null>(null)
  const [categorizeTxId, setCategorizeTxId] = useState<number | null>(null)
  const [bulkCategorizeOpen, setBulkCategorizeOpen] = useState(false)
  const [rejectTxId, setRejectTxId] = useState<number | null>(null)
  const [bulkRejectOpen, setBulkRejectOpen] = useState(false)
  const [rejectNote, setRejectNote] = useState("")

  const queryStatus = statusFilter === "all" ? undefined : statusFilter
  const { data: transactions = [], isLoading } = useTransactions(queryStatus)
  const { data: counts = [] } = useTransactionCounts()

  const categorize = useCategorize()
  const bulkCategorize = useBulkCategorize()
  const approve = useApprove()
  const bulkApprove = useBulkApprove()
  const reject = useReject()
  const bulkReject = useBulkReject()
  const generateJournal = useGenerateJournal()

  const selectedArray = useMemo(() => Array.from(selected), [selected])
  const allVisibleIds = useMemo(
    () => new Set(transactions.map((t) => t.id)),
    [transactions],
  )
  const allSelected =
    transactions.length > 0 && transactions.every((t) => selected.has(t.id))

  const toggleSelect = (id: number) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  const toggleSelectAll = () => {
    if (allSelected) {
      setSelected(new Set())
    } else {
      setSelected(new Set(allVisibleIds))
    }
  }

  const clearSelection = () => setSelected(new Set())

  const handleSingleCategorize = (coaId: number) => {
    if (!categorizeTxId) return
    categorize.mutate(
      { id: categorizeTxId, coa_id: coaId },
      { onSuccess: () => setCategorizeTxId(null) },
    )
  }

  const handleBulkCategorize = (coaId: number) => {
    bulkCategorize.mutate(
      { ids: selectedArray, coa_id: coaId },
      {
        onSuccess: () => {
          setBulkCategorizeOpen(false)
          clearSelection()
        },
      },
    )
  }

  const handleSingleApprove = (id: number) => {
    approve.mutate(id, {
      onSuccess: () => {
        generateJournal.mutate(id)
      },
    })
  }

  const handleBulkApprove = () => {
    bulkApprove.mutate(selectedArray, {
      onSuccess: () => {
        clearSelection()
        // Trigger journal generation for each approved transaction
        for (const id of selectedArray) {
          generateJournal.mutate(id)
        }
      },
    })
  }

  const handleGenerateJournal = (id: number) => {
    generateJournal.mutate(id)
  }

  const handleSingleReject = () => {
    if (!rejectTxId || !rejectNote.trim()) return
    reject.mutate(
      { id: rejectTxId, note: rejectNote.trim() },
      {
        onSuccess: () => {
          setRejectTxId(null)
          setRejectNote("")
        },
      },
    )
  }

  const handleBulkReject = () => {
    if (!rejectNote.trim()) return
    bulkReject.mutate(
      { ids: selectedArray, note: rejectNote.trim() },
      {
        onSuccess: () => {
          setBulkRejectOpen(false)
          setRejectNote("")
          clearSelection()
        },
      },
    )
  }

  const totalCount = counts.reduce((sum, c) => sum + c.count, 0)

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-semibold text-gray-900">Transaksi</h1>
          <Badge variant="outline" className="text-xs">
            {totalCount} total
          </Badge>
        </div>
        <div className="flex items-center gap-2">
          <Select
            value={statusFilter}
            onValueChange={(v) => {
              setStatusFilter(v)
              clearSelection()
            }}
          >
            <SelectTrigger className="w-[160px]">
              <SelectValue placeholder="Filter status" />
            </SelectTrigger>
            <SelectContent>
              {STATUS_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      {/* Bulk action bar */}
      {selected.size > 0 && (
        <div className="flex items-center gap-2 rounded-md border bg-muted/50 px-4 py-2">
          <span className="text-sm font-medium">
            {selected.size} dipilih
          </span>
          <div className="flex-1" />

          <Popover
            open={bulkCategorizeOpen}
            onOpenChange={setBulkCategorizeOpen}
          >
            <PopoverTrigger asChild>
              <Button variant="outline" size="sm">
                <Tag className="h-4 w-4 mr-1" />
                Kategorikan
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-[360px] p-0" align="end">
              <CoaPicker
                value={null}
                onSelect={(id) => handleBulkCategorize(id)}
                placeholder="Pilih akun untuk batch..."
              />
            </PopoverContent>
          </Popover>

          <Button variant="outline" size="sm" onClick={handleBulkApprove}>
            <ThumbsUp className="h-4 w-4 mr-1" />
            Setujui
          </Button>

          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setBulkRejectOpen(true)
              setRejectNote("")
            }}
          >
            <ThumbsDown className="h-4 w-4 mr-1" />
            Tolak
          </Button>

          <Button variant="ghost" size="sm" onClick={clearSelection}>
            Batal
          </Button>
        </div>
      )}

      {/* Table */}
      {isLoading ? (
        <div className="py-8 text-center text-muted-foreground">
          Memuat transaksi...
        </div>
      ) : transactions.length === 0 ? (
        <div className="py-8 text-center text-muted-foreground">
          Tidak ada transaksi ditemukan.
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-10">
                <Checkbox
                  checked={allSelected}
                  onCheckedChange={toggleSelectAll}
                />
              </TableHead>
              <TableHead>Tanggal</TableHead>
              <TableHead>Bank</TableHead>
              <TableHead>Deskripsi</TableHead>
              <TableHead className="text-right">Jumlah</TableHead>
              <TableHead>Kategori</TableHead>
              <TableHead>Sumber</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Aksi</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {transactions.map((tx) => (
              <TransactionRow
                key={tx.id}
                tx={tx}
                isSelected={selected.has(tx.id)}
                onToggleSelect={() => toggleSelect(tx.id)}
                onCategorize={() => setCategorizeTxId(tx.id)}
                onApprove={() => handleSingleApprove(tx.id)}
                onReject={() => {
                  setRejectTxId(tx.id)
                  setRejectNote("")
                }}
                onViewDetail={() => setDetailTxId(tx.id)}
                onGenerateJournal={() => handleGenerateJournal(tx.id)}
                categorizeTxId={categorizeTxId}
                onCategorizeSelect={(coaId) => handleSingleCategorize(coaId)}
                onCategorizeClose={() => setCategorizeTxId(null)}
              />
            ))}
          </TableBody>
        </Table>
      )}

      {/* Transaction detail sheet */}
      <TransactionDetail
        transactionId={detailTxId}
        open={detailTxId !== null}
        onClose={() => setDetailTxId(null)}
      />

      {/* Reject note dialog (single) */}
      <Dialog
        open={rejectTxId !== null}
        onOpenChange={(open) => {
          if (!open) {
            setRejectTxId(null)
            setRejectNote("")
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Tolak Transaksi</DialogTitle>
          </DialogHeader>
          <div className="space-y-2">
            <label className="text-sm font-medium">
              Catatan penolakan (wajib)
            </label>
            <Input
              value={rejectNote}
              onChange={(e) => setRejectNote(e.target.value)}
              placeholder="Alasan penolakan..."
            />
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => {
                setRejectTxId(null)
                setRejectNote("")
              }}
            >
              Batal
            </Button>
            <Button
              variant="destructive"
              disabled={!rejectNote.trim()}
              onClick={handleSingleReject}
            >
              Tolak
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Reject note dialog (bulk) */}
      <Dialog
        open={bulkRejectOpen}
        onOpenChange={(open) => {
          if (!open) {
            setBulkRejectOpen(false)
            setRejectNote("")
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              Tolak {selected.size} Transaksi
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-2">
            <label className="text-sm font-medium">
              Catatan penolakan (wajib)
            </label>
            <Input
              value={rejectNote}
              onChange={(e) => setRejectNote(e.target.value)}
              placeholder="Alasan penolakan..."
            />
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => {
                setBulkRejectOpen(false)
                setRejectNote("")
              }}
            >
              Batal
            </Button>
            <Button
              variant="destructive"
              disabled={!rejectNote.trim()}
              onClick={handleBulkReject}
            >
              Tolak Semua
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

/* ---- Transaction Row ---- */

function TransactionRow({
  tx,
  isSelected,
  onToggleSelect,
  onCategorize,
  onApprove,
  onReject,
  onViewDetail,
  onGenerateJournal,
  categorizeTxId,
  onCategorizeSelect,
  onCategorizeClose,
}: {
  tx: Transaction
  isSelected: boolean
  onToggleSelect: () => void
  onCategorize: () => void
  onApprove: () => void
  onReject: () => void
  onViewDetail: () => void
  onGenerateJournal: () => void
  categorizeTxId: number | null
  onCategorizeSelect: (coaId: number) => void
  onCategorizeClose: () => void
}) {
  const desc =
    tx.description.length > 60
      ? tx.description.slice(0, 60) + "..."
      : tx.description

  const canCategorize = tx.status === "pending" || tx.status === "rejected"
  const canApprove = tx.status === "categorized"
  const canGenerateJournal =
    tx.status === "approved" && tx.journal_entry_id === null

  return (
    <TableRow data-state={isSelected ? "selected" : undefined}>
      <TableCell>
        <Checkbox checked={isSelected} onCheckedChange={onToggleSelect} />
      </TableCell>
      <TableCell className="text-xs">{tx.transaction_date}</TableCell>
      <TableCell>
        <Badge variant="outline" className="text-xs">
          {tx.bank_name}
        </Badge>
      </TableCell>
      <TableCell title={tx.description} className="max-w-[300px]">
        <span className="text-sm">{desc}</span>
      </TableCell>
      <TableCell className="text-right font-mono text-sm">
        <span
          className={
            tx.direction === "credit" ? "text-green-600" : "text-red-600"
          }
        >
          {formatAmount(tx.amount, tx.direction)}
        </span>
      </TableCell>
      <TableCell>
        {tx.coa_code ? (
          <span className="text-xs">
            <span className="font-mono">{tx.coa_code}</span>{" "}
            <span className="text-muted-foreground">{tx.coa_name}</span>
          </span>
        ) : (
          <Badge variant="secondary" className="text-xs">
            Uncategorized
          </Badge>
        )}
      </TableCell>
      <TableCell>
        {tx.categorization_source && (
          <Badge variant="outline" className="text-xs">
            {sourceBadgeLabel[tx.categorization_source] ??
              tx.categorization_source}
          </Badge>
        )}
      </TableCell>
      <TableCell>
        <span
          className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${statusBadgeVariant[tx.status] ?? "bg-gray-100 text-gray-700"}`}
        >
          {tx.status}
        </span>
      </TableCell>
      <TableCell className="text-right">
        <div className="flex items-center justify-end gap-1">
          {canCategorize && (
            <Popover
              open={categorizeTxId === tx.id}
              onOpenChange={(open) => {
                if (open) onCategorize()
                else onCategorizeClose()
              }}
            >
              <PopoverTrigger asChild>
                <Button variant="ghost" size="sm" title="Kategorikan">
                  <Tag className="h-4 w-4" />
                </Button>
              </PopoverTrigger>
              <PopoverContent className="w-[360px] p-0" align="end">
                <CoaPicker
                  value={tx.coa_id}
                  onSelect={(id) => onCategorizeSelect(id)}
                  placeholder="Pilih akun..."
                />
              </PopoverContent>
            </Popover>
          )}
          {canApprove && (
            <>
              <Button
                variant="ghost"
                size="sm"
                onClick={onApprove}
                title="Setujui"
              >
                <CheckIcon className="h-4 w-4 text-green-600" />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={onReject}
                title="Tolak"
              >
                <ThumbsDown className="h-4 w-4 text-red-600" />
              </Button>
            </>
          )}
          {canGenerateJournal && (
            <Button
              variant="ghost"
              size="sm"
              onClick={onGenerateJournal}
              title="Generate Journal"
            >
              <BookOpen className="h-4 w-4 text-purple-600" />
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            onClick={onViewDetail}
            title="Detail"
          >
            <Eye className="h-4 w-4" />
          </Button>
        </div>
      </TableCell>
    </TableRow>
  )
}
