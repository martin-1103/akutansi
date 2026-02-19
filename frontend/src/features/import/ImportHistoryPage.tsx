import { useNavigate } from "react-router-dom"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table"
import { useListImports, useRetryImport } from "./useImport"

const statusConfig: Record<string, { label: string; className: string }> = {
  processing: { label: "Memproses...", className: "bg-amber-100 text-amber-800" },
  parsed: { label: "Siap dikonfirmasi", className: "bg-blue-100 text-blue-800" },
  failed: { label: "Gagal", className: "bg-red-100 text-red-800" },
  confirmed: { label: "Selesai", className: "bg-green-100 text-green-800" },
}

export default function ImportHistoryPage() {
  const { data: imports, isLoading } = useListImports()
  const retry = useRetryImport()
  const navigate = useNavigate()

  function handleRetry(importId: number) {
    retry.mutate(importId, {
      onSuccess: () => toast.info("Import sedang diproses ulang..."),
      onError: (err) => toast.error("Retry gagal", { description: err.message }),
    })
  }

  if (isLoading) {
    return (
      <div className="space-y-4">
        <h1 className="text-2xl font-semibold text-gray-900">Riwayat Import</h1>
        <p className="text-gray-500">Memuat...</p>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-gray-900">Riwayat Import</h1>

      {!imports?.length ? (
        <p className="text-gray-500">Belum ada import. Upload mutasi bank terlebih dahulu.</p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Filename</TableHead>
              <TableHead>Bank</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Jumlah Transaksi</TableHead>
              <TableHead>Tanggal Upload</TableHead>
              <TableHead></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {imports.map((imp) => {
              const cfg = statusConfig[imp.status] ?? statusConfig.processing
              return (
                <TableRow key={imp.id}>
                  <TableCell className="font-medium">{imp.filename}</TableCell>
                  <TableCell>{imp.bank_account_name} ({imp.bank_name})</TableCell>
                  <TableCell>
                    <Badge variant="secondary" className={cfg.className}>
                      {cfg.label}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right">
                    {imp.transaction_count > 0 ? imp.transaction_count : "-"}
                  </TableCell>
                  <TableCell>
                    {new Date(imp.created_at).toLocaleDateString("id-ID", {
                      day: "2-digit",
                      month: "short",
                      year: "numeric",
                      hour: "2-digit",
                      minute: "2-digit",
                    })}
                  </TableCell>
                  <TableCell>
                    {imp.status === "parsed" && (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => navigate(`/imports/${imp.id}/preview`)}
                      >
                        Lihat Preview
                      </Button>
                    )}
                    {imp.status === "failed" && (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleRetry(imp.id)}
                        disabled={retry.isPending}
                      >
                        Coba Lagi
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      )}
    </div>
  )
}
