import { useState, useCallback } from "react"
import { useCoaTree, type Account } from "./useCoa"
import { CoaTree } from "./CoaTree"
import { CoaSheet } from "./CoaSheet"

type SheetMode = "view" | "create" | "edit"

export default function CoaPage() {
  const { data: accounts, isLoading, error } = useCoaTree()

  const [sheetOpen, setSheetOpen] = useState(false)
  const [sheetMode, setSheetMode] = useState<SheetMode>("view")
  const [selectedAccount, setSelectedAccount] = useState<Account | null>(null)
  const [parentAccount, setParentAccount] = useState<Account | null>(null)

  function handleSelectAccount(account: Account) {
    setSelectedAccount(account)
    setParentAccount(null)
    setSheetMode("view")
    setSheetOpen(true)
  }

  function handleAddChild(parent: Account) {
    setParentAccount(parent)
    setSelectedAccount(null)
    setSheetMode("create")
    setSheetOpen(true)
  }

  // B3 fix: Switch from view mode to edit mode WITHOUT closing the sheet
  const handleEdit = useCallback(() => {
    setSheetMode("edit")
  }, [])

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64 text-muted-foreground text-sm">
        Memuat Chart of Accounts...
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex items-center justify-center h-64 text-destructive text-sm">
        Gagal memuat CoA. Coba refresh halaman.
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Chart of Accounts</h1>
          <p className="text-sm text-muted-foreground mt-0.5">
            {accounts?.length ?? 0} akun terdaftar
          </p>
        </div>
      </div>

      <div className="border rounded-lg p-4 bg-card min-h-[400px]">
        {accounts && accounts.length > 0 ? (
          <CoaTree
            accounts={accounts}
            onSelectAccount={handleSelectAccount}
            onAddChild={handleAddChild}
          />
        ) : (
          <div className="flex items-center justify-center h-64 text-muted-foreground text-sm">
            Belum ada akun. Mulai dengan menambah akun root.
          </div>
        )}
      </div>

      <CoaSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        mode={sheetMode}
        onEdit={handleEdit}
        account={selectedAccount}
        parentAccount={parentAccount}
      />
    </div>
  )
}
