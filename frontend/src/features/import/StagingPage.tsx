import { useState, useEffect } from "react"
import { useNavigate } from "react-router-dom"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import { useListBankAccounts } from "@/features/bank/useBankAccounts"
import { useListStaging, type StagingParams } from "./useImport"

function formatAmount(amount: string) {
  const num = parseFloat(amount)
  if (isNaN(num)) return amount
  return new Intl.NumberFormat("id-ID", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Math.abs(num))
}

const ALL_BANKS = "__all__"

export default function StagingPage() {
  const navigate = useNavigate()
  const { data: bankAccounts } = useListBankAccounts()

  const [bankAccountId, setBankAccountId] = useState<string>(ALL_BANKS)
  const [dateFrom, setDateFrom] = useState("")
  const [dateTo, setDateTo] = useState("")
  const [searchInput, setSearchInput] = useState("")
  const [debouncedSearch, setDebouncedSearch] = useState("")

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(searchInput), 300)
    return () => clearTimeout(timer)
  }, [searchInput])

  const params: StagingParams = {
    bank_account_id: bankAccountId !== ALL_BANKS ? Number(bankAccountId) : undefined,
    date_from: dateFrom || undefined,
    date_to: dateTo || undefined,
    search: debouncedSearch || undefined,
  }

  const { data: transactions, isLoading } = useListStaging(params)

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold text-gray-900">Transaksi Bank</h1>
        <Button onClick={() => navigate("/import")}>Import Mutasi</Button>
      </div>

      <div className="flex flex-wrap gap-3">
        <Select value={bankAccountId} onValueChange={setBankAccountId}>
          <SelectTrigger className="w-56">
            <SelectValue placeholder="Semua rekening" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL_BANKS}>Semua rekening</SelectItem>
            {bankAccounts?.map((bank) => (
              <SelectItem key={bank.id} value={String(bank.id)}>
                {bank.name} - {bank.bank_name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Input
          type="date"
          value={dateFrom}
          onChange={(e) => setDateFrom(e.target.value)}
          className="w-40"
          placeholder="Dari tanggal"
        />
        <Input
          type="date"
          value={dateTo}
          onChange={(e) => setDateTo(e.target.value)}
          className="w-40"
          placeholder="Sampai tanggal"
        />

        <Input
          type="text"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          className="w-64"
          placeholder="Cari deskripsi..."
        />
      </div>

      {isLoading ? (
        <p className="text-gray-500">Memuat...</p>
      ) : !transactions?.length ? (
        <p className="text-gray-500">Belum ada transaksi. Import mutasi bank terlebih dahulu.</p>
      ) : (
        <div className="rounded-md border overflow-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Tanggal</TableHead>
                <TableHead>Deskripsi Bank</TableHead>
                <TableHead className="text-right">Nominal</TableHead>
                <TableHead>Tipe</TableHead>
                <TableHead>Bank</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {transactions.map((tx) => (
                <TableRow key={tx.id}>
                  <TableCell className="whitespace-nowrap">{tx.transaction_date}</TableCell>
                  <TableCell className="max-w-sm truncate" title={tx.description}>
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
                  <TableCell className="whitespace-nowrap">
                    {tx.bank_account_name} ({tx.bank_name})
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}
