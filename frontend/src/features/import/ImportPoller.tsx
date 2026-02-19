import { useEffect, useState } from "react"
import { useNavigate } from "react-router-dom"
import { toast } from "sonner"
import { useImportStatus } from "./useImport"

export function ImportPoller() {
  const [pendingId, setPendingId] = useState<number | null>(() => {
    const stored = sessionStorage.getItem("pending_import_id")
    return stored ? Number(stored) : null
  })
  const navigate = useNavigate()

  const isPolling = pendingId !== null
  const { data } = useImportStatus(pendingId ?? 0, isPolling)

  useEffect(() => {
    if (!data || !isPolling) return

    if (data.status === "parsed") {
      sessionStorage.removeItem("pending_import_id")
      setPendingId(null)
      toast.success("Import berhasil!", {
        description: `${data.transaction_count} transaksi ditemukan`,
        action: {
          label: "Lihat",
          onClick: () => navigate("/imports"),
        },
      })
    } else if (data.status === "failed") {
      sessionStorage.removeItem("pending_import_id")
      setPendingId(null)
      toast.error("Import gagal", {
        description: data.error_message ?? "File tidak bisa diproses",
      })
    }
  }, [data, isPolling, navigate])

  return null
}
