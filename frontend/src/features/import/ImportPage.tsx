import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { toast } from "sonner"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { useListBankAccounts } from "@/features/bank/useBankAccounts"
import { useUploadImport } from "./useImport"
import { UploadDropzone } from "./UploadDropzone"

export default function ImportPage() {
  const [bankAccountId, setBankAccountId] = useState<string>("")
  const navigate = useNavigate()
  const { data: bankAccounts, isLoading: banksLoading } = useListBankAccounts()
  const upload = useUploadImport()

  const activeBanks = bankAccounts?.filter((b) => b.is_active) ?? []

  function handleFileSelect(file: File) {
    if (!bankAccountId) return

    const formData = new FormData()
    formData.append("bank_account_id", bankAccountId)
    formData.append("file", file)

    upload.mutate(formData, {
      onSuccess: (data) => {
        toast.info("File sedang diproses...")
        // Store pending import for background polling
        sessionStorage.setItem("pending_import_id", String(data.import_id))
        navigate("/staging")
      },
      onError: (err) => {
        toast.error("Upload gagal", { description: err.message })
      },
    })
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold text-gray-900">Import Mutasi Bank</h1>

      <div className="space-y-4 max-w-md">
        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-700">Pilih Rekening Bank</label>
          <Select value={bankAccountId} onValueChange={setBankAccountId}>
            <SelectTrigger>
              <SelectValue placeholder={banksLoading ? "Memuat..." : "Pilih rekening"} />
            </SelectTrigger>
            <SelectContent>
              {activeBanks.map((bank) => (
                <SelectItem key={bank.id} value={String(bank.id)}>
                  {bank.name} - {bank.bank_name} ({bank.account_number})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <UploadDropzone
          onFileSelect={handleFileSelect}
          disabled={!bankAccountId || upload.isPending}
        />

        {upload.isPending && (
          <p className="text-sm text-gray-500">Mengupload file...</p>
        )}
      </div>
    </div>
  )
}
