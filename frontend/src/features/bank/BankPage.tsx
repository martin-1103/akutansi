import { useState } from "react"
import { Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useListBankAccounts, type BankAccount } from "./useBankAccounts"
import { BankList } from "./BankList"
import { BankDialog } from "./BankDialog"

export default function BankPage() {
  const { data: accounts, isLoading, error } = useListBankAccounts()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingAccount, setEditingAccount] = useState<BankAccount | null>(null)

  function handleEdit(account: BankAccount) {
    setEditingAccount(account)
    setDialogOpen(true)
  }

  function handleOpenCreate() {
    setEditingAccount(null)
    setDialogOpen(true)
  }

  function handleDialogClose(open: boolean) {
    setDialogOpen(open)
    if (!open) setEditingAccount(null)
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-400 text-sm">
        Memuat rekening bank...
      </div>
    )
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
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900">Bank Accounts</h1>
          <p className="text-sm text-gray-500 mt-0.5">
            {accounts?.length ?? 0} rekening terdaftar
          </p>
        </div>
        <Button onClick={handleOpenCreate}>
          <Plus className="h-4 w-4 mr-2" />
          Daftarkan Rekening
        </Button>
      </div>

      <div className="border rounded-lg bg-white overflow-hidden">
        <BankList accounts={accounts ?? []} onEdit={handleEdit} />
      </div>

      <BankDialog
        open={dialogOpen}
        onOpenChange={handleDialogClose}
        editingAccount={editingAccount}
      />
    </div>
  )
}
