import { useState, useMemo } from "react"
import { ChevronDown, ChevronRight, Plus, Ban } from "lucide-react"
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
import { Input } from "@/components/ui/input"
import {
  useJournalEntries,
  useJournalEntry,
  type JournalEntry,
} from "./useJournals"
import { ManualJournalForm } from "./ManualJournalForm"
import { VoidDialog } from "./VoidDialog"

const sourceBadge: Record<string, { label: string; className: string }> = {
  bank_upload: { label: "Bank Upload", className: "bg-blue-100 text-blue-700" },
  manual: { label: "Manual", className: "bg-gray-100 text-gray-700" },
  opening_balance: { label: "Opening", className: "bg-emerald-100 text-emerald-700" },
  closing: { label: "Closing", className: "bg-amber-100 text-amber-700" },
  void: { label: "Void", className: "bg-red-100 text-red-700" },
}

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

export default function JournalListPage() {
  const defaults = useMemo(() => getDefaultDateRange(), [])
  const [startDate, setStartDate] = useState(defaults.startStr)
  const [endDate, setEndDate] = useState(defaults.endStr)
  const [expandedId, setExpandedId] = useState<number | null>(null)
  const [manualFormOpen, setManualFormOpen] = useState(false)
  const [voidEntry, setVoidEntry] = useState<JournalEntry | null>(null)

  const { data: entries = [], isLoading } = useJournalEntries(startDate, endDate)

  const toggleExpand = (id: number) => {
    setExpandedId((prev) => (prev === id ? null : id))
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold text-gray-900">Jurnal</h1>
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
          <Button onClick={() => setManualFormOpen(true)}>
            <Plus className="h-4 w-4 mr-1" />
            Jurnal Manual
          </Button>
        </div>
      </div>

      {isLoading ? (
        <div className="py-8 text-center text-muted-foreground">
          Memuat jurnal...
        </div>
      ) : entries.length === 0 ? (
        <div className="py-8 text-center text-muted-foreground">
          Tidak ada jurnal ditemukan.
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-8" />
              <TableHead>No. Jurnal</TableHead>
              <TableHead>Tanggal</TableHead>
              <TableHead>Deskripsi</TableHead>
              <TableHead>Sumber</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="w-20">Aksi</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {entries.map((entry) => (
              <JournalRow
                key={entry.id}
                entry={entry}
                isExpanded={expandedId === entry.id}
                onToggle={() => toggleExpand(entry.id)}
                onVoid={() => setVoidEntry(entry)}
              />
            ))}
          </TableBody>
        </Table>
      )}

      <ManualJournalForm
        open={manualFormOpen}
        onOpenChange={setManualFormOpen}
      />

      {voidEntry && (
        <VoidDialog
          entry={voidEntry}
          open={!!voidEntry}
          onOpenChange={(o) => {
            if (!o) setVoidEntry(null)
          }}
        />
      )}
    </div>
  )
}

function JournalRow({
  entry,
  isExpanded,
  onToggle,
  onVoid,
}: {
  entry: JournalEntry
  isExpanded: boolean
  onToggle: () => void
  onVoid: () => void
}) {
  const badge = sourceBadge[entry.source] ?? {
    label: entry.source,
    className: "bg-gray-100 text-gray-700",
  }

  return (
    <>
      <TableRow
        className={entry.is_void ? "opacity-60" : "cursor-pointer hover:bg-muted/50"}
        onClick={onToggle}
      >
        <TableCell>
          <Button variant="ghost" size="sm" className="h-6 w-6 p-0">
            {isExpanded ? (
              <ChevronDown className="h-4 w-4" />
            ) : (
              <ChevronRight className="h-4 w-4" />
            )}
          </Button>
        </TableCell>
        <TableCell className={`font-mono text-sm ${entry.is_void ? "line-through" : ""}`}>
          {entry.entry_number}
        </TableCell>
        <TableCell className={`text-sm ${entry.is_void ? "line-through" : ""}`}>
          {entry.entry_date}
        </TableCell>
        <TableCell className={`text-sm max-w-[300px] ${entry.is_void ? "line-through" : ""}`}>
          {entry.description.length > 60
            ? entry.description.slice(0, 60) + "..."
            : entry.description}
        </TableCell>
        <TableCell>
          <span
            className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${badge.className}`}
          >
            {badge.label}
          </span>
        </TableCell>
        <TableCell>
          {entry.is_void ? (
            <Badge variant="destructive" className="text-xs">
              VOID
            </Badge>
          ) : entry.void_entry_id ? (
            <Badge variant="secondary" className="text-xs">
              Reversed
            </Badge>
          ) : null}
        </TableCell>
        <TableCell>
          {!entry.is_void && entry.source !== "void" && (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 px-2 text-red-600 hover:text-red-700 hover:bg-red-50"
              onClick={(e) => {
                e.stopPropagation()
                onVoid()
              }}
              title="Void jurnal"
            >
              <Ban className="h-3.5 w-3.5 mr-1" />
              Void
            </Button>
          )}
        </TableCell>
      </TableRow>
      {isExpanded && <JournalLinesDetail entryId={entry.id} />}
    </>
  )
}

function JournalLinesDetail({ entryId }: { entryId: number }) {
  const { data: entry, isLoading } = useJournalEntry(entryId)

  if (isLoading) {
    return (
      <TableRow>
        <TableCell colSpan={7} className="bg-muted/30 p-4">
          <div className="text-sm text-muted-foreground">Memuat detail...</div>
        </TableCell>
      </TableRow>
    )
  }

  if (!entry?.lines?.length) {
    return (
      <TableRow>
        <TableCell colSpan={7} className="bg-muted/30 p-4">
          <div className="text-sm text-muted-foreground">
            Tidak ada baris jurnal.
          </div>
        </TableCell>
      </TableRow>
    )
  }

  return (
    <TableRow>
      <TableCell colSpan={7} className="bg-muted/30 p-0">
        <div className="px-8 py-3">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="text-left py-1 font-medium">Kode Akun</th>
                <th className="text-left py-1 font-medium">Nama Akun</th>
                <th className="text-right py-1 font-medium">Debit</th>
                <th className="text-right py-1 font-medium">Kredit</th>
              </tr>
            </thead>
            <tbody>
              {entry.lines.map((line) => (
                <tr key={line.id} className="border-b last:border-0">
                  <td className="py-1 font-mono">{line.account_code}</td>
                  <td className="py-1">{line.account_name}</td>
                  <td className="py-1 text-right font-mono">
                    {line.side === "debit" ? formatAmount(line.amount) : ""}
                  </td>
                  <td className="py-1 text-right font-mono">
                    {line.side === "credit" ? formatAmount(line.amount) : ""}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </TableCell>
    </TableRow>
  )
}
