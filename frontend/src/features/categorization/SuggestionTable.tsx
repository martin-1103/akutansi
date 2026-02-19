import { useState, useMemo } from "react"
import { Check, Pencil, X } from "lucide-react"
import { toast } from "sonner"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Tooltip, TooltipContent, TooltipProvider, TooltipTrigger,
} from "@/components/ui/tooltip"
import { useCoaTree, type Account } from "@/features/coa/useCoa"
import {
  useAcceptSuggestion,
  useCorrectSuggestion,
  type Suggestion,
} from "./useCategorization"

interface SuggestionTableProps {
  suggestions: Suggestion[]
  selectedIds: number[]
  onSelectionChange: (ids: number[]) => void
  isLoading: boolean
}

function formatIDR(amount: string, direction: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  const formatted = new Intl.NumberFormat("id-ID", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(Math.abs(num))
  const prefix = direction === "debit" ? "-" : "+"
  return `${prefix} Rp ${formatted}`
}

function ConfidenceBadge({ confidence, reasoning }: { confidence: number | null; reasoning: string | null }) {
  if (confidence == null || confidence < 30) {
    return (
      <span className="text-xs text-muted-foreground italic">
        Unsure — pilih manual
      </span>
    )
  }

  const badge = (
    <Badge
      variant="default"
      className={
        confidence >= 70
          ? "bg-green-600 hover:bg-green-700"
          : "bg-yellow-500 text-black hover:bg-yellow-600"
      }
    >
      {confidence}%
    </Badge>
  )

  if (!reasoning) return badge

  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          {badge}
        </TooltipTrigger>
        <TooltipContent className="max-w-xs">
          <p>{reasoning}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  )
}

function SourceTag({ source }: { source: string | null }) {
  if (!source) return null
  const label = source === "ai" ? "AI" : source === "rule" ? "Rule" : "Manual"
  return (
    <Badge variant="outline" className="text-[10px] px-1.5 py-0 ml-1">
      {label}
    </Badge>
  )
}

function CoaPicker({
  accounts,
  onSelect,
  onCancel,
}: {
  accounts: Account[]
  onSelect: (id: number) => void
  onCancel: () => void
}) {
  const [search, setSearch] = useState("")
  const filtered = useMemo(() => {
    const q = search.toLowerCase()
    return accounts
      .filter((a) => a.is_leaf && a.is_active)
      .filter(
        (a) =>
          a.code.toLowerCase().includes(q) ||
          a.name.toLowerCase().includes(q)
      )
      .slice(0, 20)
  }, [accounts, search])

  return (
    <div className="absolute z-50 mt-1 w-72 rounded-md border bg-background shadow-lg">
      <div className="p-2 border-b">
        <input
          autoFocus
          type="text"
          placeholder="Cari akun..."
          className="w-full text-sm px-2 py-1 border rounded-md outline-none focus:ring-1 focus:ring-ring"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") onCancel()
          }}
        />
      </div>
      <div className="max-h-48 overflow-y-auto">
        {filtered.length === 0 ? (
          <div className="p-3 text-sm text-muted-foreground text-center">
            Tidak ditemukan
          </div>
        ) : (
          filtered.map((a) => (
            <button
              key={a.id}
              className="w-full text-left px-3 py-1.5 text-sm hover:bg-accent flex gap-2"
              onClick={() => onSelect(a.id)}
            >
              <span className="font-mono text-muted-foreground">{a.code}</span>
              <span className="truncate">{a.name}</span>
            </button>
          ))
        )}
      </div>
      <div className="p-1.5 border-t flex justify-end">
        <Button variant="ghost" size="xs" onClick={onCancel}>
          <X className="h-3 w-3" />
          Batal
        </Button>
      </div>
    </div>
  )
}

export function SuggestionTable({
  suggestions,
  selectedIds,
  onSelectionChange,
  isLoading,
}: SuggestionTableProps) {
  const [editingRow, setEditingRow] = useState<number | null>(null)
  const { data: coaTree } = useCoaTree()
  const acceptMutation = useAcceptSuggestion()
  const correctMutation = useCorrectSuggestion()

  const allSelected =
    suggestions.length > 0 &&
    suggestions.every((s) => selectedIds.includes(s.transaction_id))

  function toggleAll() {
    if (allSelected) {
      onSelectionChange([])
    } else {
      onSelectionChange(suggestions.map((s) => s.transaction_id))
    }
  }

  function toggleOne(id: number) {
    if (selectedIds.includes(id)) {
      onSelectionChange(selectedIds.filter((x) => x !== id))
    } else {
      onSelectionChange([...selectedIds, id])
    }
  }

  function handleAccept(id: number) {
    acceptMutation.mutate(id, {
      onSuccess: () => toast.success("Suggestion accepted"),
      onError: (err) => toast.error(`Failed: ${err.message}`),
    })
  }

  function handleCorrect(transactionId: number, coaId: number) {
    correctMutation.mutate(
      { id: transactionId, coa_id: coaId },
      {
        onSuccess: (data) => {
          setEditingRow(null)
          if (data.rule_suggestion) {
            toast.success("Correction saved — rule suggestion created")
          } else {
            toast.success("Correction saved — will improve future suggestions")
          }
        },
        onError: (err) => toast.error(`Failed: ${err.message}`),
      }
    )
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-12 text-muted-foreground">
        Loading suggestions...
      </div>
    )
  }

  if (suggestions.length === 0) {
    return (
      <div className="flex items-center justify-center py-12 text-muted-foreground">
        No AI suggestions. Click &quot;Run AI&quot; to categorize uncategorized transactions.
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead className="w-10">
            <Checkbox
              checked={allSelected}
              onCheckedChange={toggleAll}
              aria-label="Select all"
            />
          </TableHead>
          <TableHead>Tanggal</TableHead>
          <TableHead>Deskripsi</TableHead>
          <TableHead className="text-right">Jumlah</TableHead>
          <TableHead>Bank</TableHead>
          <TableHead>Suggested CoA</TableHead>
          <TableHead>Confidence</TableHead>
          <TableHead className="w-20">Aksi</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {suggestions.map((s) => {
          const hasAssigned = s.assigned_coa_id != null
          return (
            <TableRow key={s.transaction_id} data-state={selectedIds.includes(s.transaction_id) ? "selected" : undefined}>
              <TableCell>
                <Checkbox
                  checked={selectedIds.includes(s.transaction_id)}
                  onCheckedChange={() => toggleOne(s.transaction_id)}
                  aria-label={`Select transaction ${s.transaction_id}`}
                />
              </TableCell>
              <TableCell className="text-sm">{s.date}</TableCell>
              <TableCell className="text-sm max-w-[200px] truncate" title={s.description}>
                {s.description}
              </TableCell>
              <TableCell className={`text-sm text-right font-mono ${s.direction === "credit" ? "text-green-600" : "text-red-600"}`}>
                {formatIDR(s.amount, s.direction)}
              </TableCell>
              <TableCell className="text-sm">{s.bank_account_name}</TableCell>
              <TableCell className="relative">
                {hasAssigned ? (
                  <span className="text-sm">
                    <span className="font-mono text-muted-foreground">{s.assigned_coa_code}</span>{" "}
                    {s.assigned_coa_name}
                  </span>
                ) : editingRow === s.transaction_id ? (
                  <CoaPicker
                    accounts={coaTree ?? []}
                    onSelect={(coaId) => handleCorrect(s.transaction_id, coaId)}
                    onCancel={() => setEditingRow(null)}
                  />
                ) : (
                  <button
                    className="text-sm text-left hover:underline cursor-pointer flex items-center gap-1 group"
                    onClick={() => setEditingRow(s.transaction_id)}
                  >
                    {s.suggested_coa_code ? (
                      <>
                        <span className="font-mono text-muted-foreground">{s.suggested_coa_code}</span>{" "}
                        <span>{s.suggested_coa_name}</span>
                        <SourceTag source={s.suggestion_source} />
                        <Pencil className="h-3 w-3 opacity-0 group-hover:opacity-50 ml-1" />
                      </>
                    ) : (
                      <span className="text-muted-foreground italic">Pilih akun...</span>
                    )}
                  </button>
                )}
              </TableCell>
              <TableCell>
                <ConfidenceBadge
                  confidence={s.ai_confidence}
                  reasoning={s.ai_reasoning}
                />
              </TableCell>
              <TableCell>
                {!hasAssigned && s.suggested_coa_id != null && (
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    className="text-green-600 hover:text-green-700 hover:bg-green-50"
                    onClick={() => handleAccept(s.transaction_id)}
                    disabled={acceptMutation.isPending}
                    title="Accept suggestion"
                  >
                    <Check className="h-4 w-4" />
                  </Button>
                )}
              </TableCell>
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}
