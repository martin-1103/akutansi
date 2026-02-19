import { useState } from "react"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogDescription,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { useVoidJournal, useJournalEntry, type JournalEntry } from "./useJournals"

const amountFormatter = new Intl.NumberFormat("id-ID")

function formatAmount(amount: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  return amountFormatter.format(num)
}

interface VoidDialogProps {
  entry: JournalEntry
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function VoidDialog({ entry, open, onOpenChange }: VoidDialogProps) {
  const [reason, setReason] = useState("")
  const voidJournal = useVoidJournal()
  const { data: fullEntry } = useJournalEntry(open ? entry.id : 0)

  const lines = fullEntry?.lines ?? []

  const handleConfirm = () => {
    if (!reason.trim()) return
    voidJournal.mutate(
      { id: entry.id, reason: reason.trim() },
      {
        onSuccess: () => {
          setReason("")
          onOpenChange(false)
        },
      },
    )
  }

  const handleOpenChange = (o: boolean) => {
    if (!o) setReason("")
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-[560px]">
        <DialogHeader>
          <DialogTitle>Void Jurnal</DialogTitle>
          <DialogDescription>
            Ini akan membuat jurnal pembalik yang membatalkan{" "}
            <span className="font-mono font-semibold">
              {entry.entry_number}
            </span>
            . Jurnal asli akan ditandai sebagai voided.
          </DialogDescription>
        </DialogHeader>

        {lines.length > 0 && (
          <div className="space-y-3">
            <div>
              <p className="text-sm font-medium mb-1">Jurnal Asli</p>
              <div className="rounded border">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b bg-muted/50">
                      <th className="text-left py-1.5 px-2 font-medium">
                        Akun
                      </th>
                      <th className="text-right py-1.5 px-2 font-medium">
                        Debit
                      </th>
                      <th className="text-right py-1.5 px-2 font-medium">
                        Kredit
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {lines.map((line) => (
                      <tr key={line.id} className="border-b last:border-0">
                        <td className="py-1.5 px-2">
                          <span className="font-mono text-xs mr-1">
                            {line.account_code}
                          </span>
                          {line.account_name}
                        </td>
                        <td className="py-1.5 px-2 text-right font-mono">
                          {line.side === "debit" ? formatAmount(line.amount) : ""}
                        </td>
                        <td className="py-1.5 px-2 text-right font-mono">
                          {line.side === "credit"
                            ? formatAmount(line.amount)
                            : ""}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            <div>
              <p className="text-sm font-medium mb-1 flex items-center gap-2">
                Jurnal Pembalik{" "}
                <Badge variant="secondary" className="text-xs">
                  Preview
                </Badge>
              </p>
              <div className="rounded border border-dashed border-red-300 bg-red-50/50">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b bg-red-50">
                      <th className="text-left py-1.5 px-2 font-medium">
                        Akun
                      </th>
                      <th className="text-right py-1.5 px-2 font-medium">
                        Debit
                      </th>
                      <th className="text-right py-1.5 px-2 font-medium">
                        Kredit
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {lines.map((line) => {
                      const reversedSide =
                        line.side === "debit" ? "credit" : "debit"
                      return (
                        <tr
                          key={`rev-${line.id}`}
                          className="border-b last:border-0"
                        >
                          <td className="py-1.5 px-2">
                            <span className="font-mono text-xs mr-1">
                              {line.account_code}
                            </span>
                            {line.account_name}
                          </td>
                          <td className="py-1.5 px-2 text-right font-mono">
                            {reversedSide === "debit"
                              ? formatAmount(line.amount)
                              : ""}
                          </td>
                          <td className="py-1.5 px-2 text-right font-mono">
                            {reversedSide === "credit"
                              ? formatAmount(line.amount)
                              : ""}
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        <div className="space-y-2">
          <label className="text-sm font-medium">Alasan Void</label>
          <Input
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            placeholder="Alasan void jurnal..."
          />
        </div>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={() => handleOpenChange(false)}
          >
            Batal
          </Button>
          <Button
            variant="destructive"
            onClick={handleConfirm}
            disabled={!reason.trim() || voidJournal.isPending}
          >
            {voidJournal.isPending ? "Memproses..." : "Void Jurnal"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
