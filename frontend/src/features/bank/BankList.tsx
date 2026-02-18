import { Building2, MoreHorizontal } from "lucide-react"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  type BankAccount, type Purpose, useDeactivateBankAccount,
} from "./useBankAccounts"

const PURPOSE_LABELS: Record<Purpose, string> = {
  penerimaan: "Penerimaan",
  pengeluaran: "Pengeluaran",
  campuran: "Campuran",
}

const PURPOSE_VARIANTS: Record<Purpose, "default" | "secondary" | "outline"> = {
  penerimaan: "default",
  pengeluaran: "secondary",
  campuran: "outline",
}

interface BankListProps {
  accounts: BankAccount[]
  onEdit: (account: BankAccount) => void
}

export function BankList({ accounts, onEdit }: BankListProps) {
  const deactivate = useDeactivateBankAccount()

  function handleDeactivate(account: BankAccount) {
    if (!confirm(`Nonaktifkan rekening ${account.name}?`)) return
    deactivate.mutate(account.id)
  }

  if (accounts.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <Building2 className="h-10 w-10 text-gray-300 mb-3" />
        <p className="text-gray-500 text-sm">Belum ada rekening bank terdaftar.</p>
        <p className="text-gray-400 text-xs mt-1">Klik "Daftarkan Rekening" untuk mulai.</p>
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Nama Rekening</TableHead>
          <TableHead>Bank</TableHead>
          <TableHead>No. Rekening</TableHead>
          <TableHead>Pemilik</TableHead>
          <TableHead>Tujuan</TableHead>
          <TableHead>Default CoA</TableHead>
          <TableHead className="w-12" />
        </TableRow>
      </TableHeader>
      <TableBody>
        {accounts.map((account) => (
          <TableRow key={account.id}>
            <TableCell className="font-medium">{account.name}</TableCell>
            <TableCell>
              <span className="font-mono text-sm">{account.bank_name}</span>
            </TableCell>
            <TableCell className="font-mono text-sm">{account.account_number}</TableCell>
            <TableCell className="text-sm text-gray-600">{account.account_holder}</TableCell>
            <TableCell>
              <Badge variant={PURPOSE_VARIANTS[account.purpose]}>
                {PURPOSE_LABELS[account.purpose]}
              </Badge>
            </TableCell>
            <TableCell className="text-sm text-gray-600">
              {account.default_coa_code && account.default_coa_name
                ? `${account.default_coa_code} - ${account.default_coa_name}`
                : <span className="text-gray-400">--</span>
              }
            </TableCell>
            <TableCell>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                    <MoreHorizontal className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => onEdit(account)}>
                    Edit
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    className="text-red-600"
                    onClick={() => handleDeactivate(account)}
                  >
                    Nonaktifkan
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
