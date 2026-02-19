import { useState, useEffect } from "react"
import { useParams, useNavigate } from "react-router-dom"
import { ArrowLeft, CheckCircle2, AlertTriangle, Plus, Trash2 } from "lucide-react"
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
import {
  Tooltip, TooltipContent, TooltipProvider, TooltipTrigger,
} from "@/components/ui/tooltip"
import { formatIDR } from "@/lib/formatNumber"
import {
  useGetSession,
  useUpdateSession,
  useListItems,
  useCreateItem,
  useResolveItem,
  useDeleteItem,
  type ItemResponse,
} from "./useReconciliation"
import { useSessionStore } from "./useSessionStore"

const ITEM_TYPE_LABELS: Record<string, string> = {
  book_only: "Hanya di Buku",
  bank_only: "Hanya di Bank",
  amount_mismatch: "Selisih Jumlah",
}

const RESOLUTION_LABELS: Record<string, string> = {
  adjustment_journal: "Jurnal Penyesuaian",
  acknowledged: "Diakui",
}

export default function ReconciliationSession() {
  const { id } = useParams<{ id: string }>()
  const sessionId = Number(id) || 0
  const navigate = useNavigate()

  const { data: session, isLoading: sessionLoading, refetch: refetchSession } = useGetSession(sessionId)
  const { data: items, isLoading: itemsLoading } = useListItems(sessionId)
  const updateSession = useUpdateSession()
  const createItem = useCreateItem(sessionId)
  const resolveItem = useResolveItem(sessionId)
  const deleteItem = useDeleteItem(sessionId)

  // Zustand store for UI state persistence
  const { uiState, setNotes, hydrate, serialize } = useSessionStore()

  // Hydrate UI state from session_state on load
  useEffect(() => {
    if (session?.session_state) {
      try {
        const parsed = JSON.parse(session.session_state)
        hydrate(parsed)
      } catch {
        // invalid JSON, ignore
      }
    }
    if (session?.notes) {
      setNotes(session.notes)
    }
  }, [session?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  // Add item dialog
  const [addItemOpen, setAddItemOpen] = useState(false)
  const [newItemDesc, setNewItemDesc] = useState("")
  const [newItemAmount, setNewItemAmount] = useState("")
  const [newItemType, setNewItemType] = useState("book_only")

  // Resolve item dialog
  const [resolveDialogOpen, setResolveDialogOpen] = useState(false)
  const [resolvingItemId, setResolvingItemId] = useState<number>(0)
  const [resolution, setResolution] = useState("acknowledged")

  // Manual bank balance override
  const [editingBalance, setEditingBalance] = useState(false)
  const [manualBalance, setManualBalance] = useState("")

  function handleAddItem() {
    if (!newItemDesc.trim() || !newItemAmount.trim()) {
      toast.error("Isi deskripsi dan jumlah.")
      return
    }
    createItem.mutate(
      { description: newItemDesc, amount: newItemAmount, item_type: newItemType },
      {
        onSuccess: () => {
          toast.success("Item penyesuaian ditambahkan.")
          setAddItemOpen(false)
          setNewItemDesc("")
          setNewItemAmount("")
          setNewItemType("book_only")
        },
        onError: (err) => toast.error(err.message),
      },
    )
  }

  function handleResolve() {
    resolveItem.mutate(
      { itemId: resolvingItemId, data: { resolution } },
      {
        onSuccess: () => {
          toast.success("Item berhasil diselesaikan.")
          setResolveDialogOpen(false)
        },
        onError: (err) => toast.error(err.message),
      },
    )
  }

  function handleDelete(itemId: number) {
    deleteItem.mutate(itemId, {
      onSuccess: () => toast.success("Item dihapus."),
      onError: (err) => toast.error(err.message),
    })
  }

  function handleSaveDraft() {
    if (!session) return
    updateSession.mutate(
      {
        id: sessionId,
        data: {
          bank_balance_source: session.bank_balance_source,
          status: "draft",
          notes: uiState.notes,
          session_state: serialize(),
          expected_updated_at: session.updated_at,
        },
      },
      {
        onSuccess: () => toast.success("Sesi berhasil disimpan."),
        onError: (err) => {
          if (err.message && (err as { status?: number }).status === 409) {
            toast.error("Sesi ini telah diubah oleh pengguna lain. Halaman akan dimuat ulang.")
            refetchSession()
          } else {
            toast.error(err.message || "Gagal menyimpan sesi.")
          }
        },
      },
    )
  }

  function handleComplete() {
    if (!session) return
    updateSession.mutate(
      {
        id: sessionId,
        data: {
          bank_balance_source: session.bank_balance_source,
          status: "completed",
          notes: uiState.notes,
          session_state: serialize(),
          expected_updated_at: session.updated_at,
        },
      },
      {
        onSuccess: () => {
          toast.success("Sesi rekonsiliasi berhasil diselesaikan.")
          navigate("/reconciliation")
        },
        onError: (err) => {
          const apiErr = err as { status?: number }
          if (apiErr.status === 409) {
            toast.error("Sesi ini telah diubah oleh pengguna lain. Halaman akan dimuat ulang.")
            refetchSession()
          } else if (apiErr.status === 422) {
            toast.error(
              "Terdapat item yang belum diselesaikan. Selesaikan semua item sebelum menutup sesi.",
            )
          } else {
            toast.error(err.message || "Gagal menyelesaikan sesi.")
          }
        },
      },
    )
  }

  function handleSwitchToManual() {
    setEditingBalance(true)
    setManualBalance(session?.bank_balance ?? "")
  }

  function handleSaveManualBalance() {
    if (!session) return
    updateSession.mutate(
      {
        id: sessionId,
        data: {
          bank_balance: manualBalance,
          bank_balance_source: "manual",
          status: session.status,
          notes: uiState.notes,
          session_state: serialize(),
          expected_updated_at: session.updated_at,
        },
      },
      {
        onSuccess: () => {
          toast.success("Saldo bank diperbarui.")
          setEditingBalance(false)
        },
        onError: (err) => {
          const apiErr = err as { status?: number }
          if (apiErr.status === 409) {
            toast.error("Sesi ini telah diubah oleh pengguna lain. Halaman akan dimuat ulang.")
            refetchSession()
          } else {
            toast.error(err.message || "Gagal memperbarui saldo bank.")
          }
        },
      },
    )
  }

  if (sessionLoading) {
    return (
      <div className="space-y-4 p-4">
        <Skeleton className="h-8 w-64" />
        <Skeleton className="h-40 w-full" />
        <Skeleton className="h-60 w-full" />
      </div>
    )
  }

  if (!session) {
    return (
      <div className="flex items-center justify-center h-64 text-red-500 text-sm">
        Sesi tidak ditemukan.
      </div>
    )
  }

  const diff = parseFloat(session.difference)
  const diffFmt = formatIDR(session.difference)
  const bookFmt = formatIDR(session.book_balance)
  const bankFmt = formatIDR(session.bank_balance)

  return (
    <div className="space-y-6">
      {/* Session Header */}
      <div className="flex items-center gap-4">
        <Button variant="ghost" size="sm" onClick={() => navigate("/reconciliation")}>
          <ArrowLeft className="h-4 w-4 mr-1" />
          Kembali
        </Button>
        <div className="flex-1">
          <h1 className="text-xl font-semibold text-gray-900">
            {session.bank_name} - {session.bank_account_name}
          </h1>
          <p className="text-sm text-gray-500">
            Periode: {session.period_start} s.d. {session.period_end}
          </p>
        </div>
        <Badge
          className={
            session.status === "completed"
              ? "bg-green-100 text-green-800"
              : "bg-yellow-100 text-yellow-800"
          }
          variant="outline"
        >
          {session.status === "completed" ? "Selesai" : "Draft"}
        </Badge>
      </div>

      {/* Balance Comparison Card */}
      <div className="border rounded-lg bg-white p-6">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="text-center">
            <p className="text-sm text-gray-500 mb-1">Saldo Buku</p>
            <p className={`text-2xl font-bold ${bookFmt.isNegative ? "text-red-600" : "text-gray-900"}`}>
              {bookFmt.text}
            </p>
            <p className="text-xs text-gray-400 mt-1">(dari jurnal)</p>
          </div>
          <div className="text-center">
            <p className="text-sm text-gray-500 mb-1">Saldo Bank</p>
            <p className={`text-2xl font-bold ${bankFmt.isNegative ? "text-red-600" : "text-gray-900"}`}>
              {bankFmt.text}
            </p>
            <p className="text-xs text-gray-400 mt-1">
              {session.bank_balance_source === "auto"
                ? "(otomatis dari mutasi)"
                : "(input manual)"}
            </p>
            {!editingBalance ? (
              <Button
                variant="link"
                size="sm"
                className="text-xs mt-1"
                onClick={handleSwitchToManual}
              >
                Ubah manual
              </Button>
            ) : (
              <div className="flex items-center gap-2 mt-2 justify-center">
                <Input
                  type="number"
                  step="0.01"
                  className="w-40 h-8 text-sm"
                  value={manualBalance}
                  onChange={(e) => setManualBalance(e.target.value)}
                />
                <Button size="sm" className="h-8" onClick={handleSaveManualBalance}>
                  Simpan
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-8"
                  onClick={() => setEditingBalance(false)}
                >
                  Batal
                </Button>
              </div>
            )}
          </div>
          <div className="text-center">
            <p className="text-sm text-gray-500 mb-1">Selisih</p>
            {diff === 0 ? (
              <div className="flex items-center justify-center gap-2">
                <CheckCircle2 className="h-6 w-6 text-green-600" />
                <p className="text-2xl font-bold text-green-600">Seimbang</p>
              </div>
            ) : (
              <div className="flex items-center justify-center gap-2">
                <AlertTriangle className="h-6 w-6 text-red-600" />
                <p className="text-2xl font-bold text-red-600">{diffFmt.text}</p>
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Discrepancy Items Section */}
      <div className="border rounded-lg bg-white overflow-hidden">
        <div className="flex items-center justify-between px-4 py-3 border-b">
          <h2 className="font-semibold text-gray-900">Item Penyesuaian</h2>
          <Button size="sm" onClick={() => setAddItemOpen(true)}>
            <Plus className="h-4 w-4 mr-1" />
            Tambah Item
          </Button>
        </div>

        {itemsLoading ? (
          <div className="p-4 space-y-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <Skeleton key={i} className="h-10 w-full" />
            ))}
          </div>
        ) : !items || items.length === 0 ? (
          <div className="flex items-center justify-center h-32 text-gray-400 text-sm">
            Belum ada item penyesuaian.
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Deskripsi</TableHead>
                <TableHead className="text-right">Jumlah</TableHead>
                <TableHead>Tipe</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Aksi</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item: ItemResponse) => {
                const amtFmt = formatIDR(item.amount)
                const isResolved = !!item.resolution
                return (
                  <TableRow key={item.id}>
                    <TableCell className="font-medium">{item.description}</TableCell>
                    <TableCell className={`text-right ${amtFmt.isNegative ? "text-red-600" : ""}`}>
                      {amtFmt.text}
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline" className="text-xs">
                        {ITEM_TYPE_LABELS[item.item_type] || item.item_type}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      {isResolved ? (
                        <Badge className="bg-green-100 text-green-800" variant="outline">
                          {RESOLUTION_LABELS[item.resolution!] || item.resolution}
                        </Badge>
                      ) : (
                        <Badge className="bg-yellow-100 text-yellow-800" variant="outline">
                          Belum Diselesaikan
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-1">
                        {!isResolved && (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => {
                              setResolvingItemId(item.id)
                              setResolution("acknowledged")
                              setResolveDialogOpen(true)
                            }}
                          >
                            Selesaikan
                          </Button>
                        )}
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-red-500 hover:text-red-700"
                          onClick={() => handleDelete(item.id)}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        )}
      </div>

      {/* Notes */}
      <div className="border rounded-lg bg-white p-4 space-y-2">
        <Label>Catatan Sesi</Label>
        <Textarea
          value={uiState.notes}
          onChange={(e) => setNotes(e.target.value)}
          rows={3}
          placeholder="Tambahkan catatan untuk sesi rekonsiliasi ini..."
        />
      </div>

      {/* Session Actions */}
      <div className="flex items-center justify-end gap-3 border-t pt-4">
        <Button
          variant="outline"
          onClick={handleSaveDraft}
          disabled={updateSession.isPending}
        >
          {updateSession.isPending ? "Menyimpan..." : "Simpan Sesi"}
        </Button>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <span className="inline-block">
                <Button
                  onClick={handleComplete}
                  disabled={session.unresolved_count > 0 || updateSession.isPending}
                  className={
                    session.unresolved_count > 0 ? "cursor-not-allowed" : ""
                  }
                >
                  Selesai
                </Button>
              </span>
            </TooltipTrigger>
            {session.unresolved_count > 0 && (
              <TooltipContent>
                Selesaikan semua item penyesuaian terlebih dahulu ({session.unresolved_count} item belum diselesaikan)
              </TooltipContent>
            )}
          </Tooltip>
        </TooltipProvider>
      </div>

      {/* Add item dialog */}
      <Dialog open={addItemOpen} onOpenChange={setAddItemOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Tambah Item Penyesuaian</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label>Deskripsi</Label>
              <Input
                value={newItemDesc}
                onChange={(e) => setNewItemDesc(e.target.value)}
                placeholder="Deskripsi item..."
              />
            </div>
            <div className="space-y-1.5">
              <Label>Jumlah</Label>
              <Input
                type="number"
                step="0.01"
                value={newItemAmount}
                onChange={(e) => setNewItemAmount(e.target.value)}
                placeholder="0.00"
              />
            </div>
            <div className="space-y-1.5">
              <Label>Tipe</Label>
              <div className="space-y-2">
                {(["book_only", "bank_only", "amount_mismatch"] as const).map((t) => (
                  <label key={t} className="flex items-center gap-2 text-sm cursor-pointer">
                    <input
                      type="radio"
                      name="itemType"
                      checked={newItemType === t}
                      onChange={() => setNewItemType(t)}
                    />
                    {ITEM_TYPE_LABELS[t]}
                  </label>
                ))}
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAddItemOpen(false)}>
              Batal
            </Button>
            <Button onClick={handleAddItem} disabled={createItem.isPending}>
              {createItem.isPending ? "Menambahkan..." : "Tambah"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Resolve item dialog */}
      <Dialog open={resolveDialogOpen} onOpenChange={setResolveDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Selesaikan Item</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <p className="text-sm text-gray-500">Pilih cara penyelesaian item ini:</p>
            <div className="space-y-3">
              <label className="flex items-start gap-3 p-3 border rounded-lg cursor-pointer hover:bg-gray-50">
                <input
                  type="radio"
                  name="resolution"
                  checked={resolution === "adjustment_journal"}
                  onChange={() => setResolution("adjustment_journal")}
                  className="mt-0.5"
                />
                <div>
                  <p className="font-medium text-sm">Buat Jurnal Penyesuaian</p>
                  <p className="text-xs text-gray-500">
                    Buat jurnal penyesuaian untuk mengoreksi selisih ini
                  </p>
                </div>
              </label>
              <label className="flex items-start gap-3 p-3 border rounded-lg cursor-pointer hover:bg-gray-50">
                <input
                  type="radio"
                  name="resolution"
                  checked={resolution === "acknowledged"}
                  onChange={() => setResolution("acknowledged")}
                  className="mt-0.5"
                />
                <div>
                  <p className="font-medium text-sm">Tandai Diakui</p>
                  <p className="text-xs text-gray-500">
                    Perbedaan diketahui dan tidak perlu koreksi
                  </p>
                </div>
              </label>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setResolveDialogOpen(false)}>
              Batal
            </Button>
            <Button onClick={handleResolve} disabled={resolveItem.isPending}>
              {resolveItem.isPending ? "Menyimpan..." : "Selesaikan"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
