import { useState } from "react";
import { getToken } from "@/hooks/useToken";

const BASE_URL = "/api/v1";

/**
 * Download an Excel file from a report export endpoint.
 * Returns a download function and loading state.
 */
export function useExcelExport() {
  const [isExporting, setIsExporting] = useState(false);

  const download = async (
    reportType: "laba-rugi" | "neraca" | "arus-kas" | "trial-balance",
    params: Record<string, string | undefined>,
  ) => {
    setIsExporting(true);
    try {
      const search = new URLSearchParams();
      Object.entries(params).forEach(([k, v]) => {
        if (v) search.set(k, v);
      });

      const token = getToken();
      const res = await fetch(
        `${BASE_URL}/reports/${reportType}/export?${search.toString()}`,
        {
          headers: token ? { Authorization: `Bearer ${token}` } : {},
        },
      );

      if (!res.ok) {
        throw new Error(`Export failed: ${res.statusText}`);
      }

      // Create blob and trigger download
      const blob = await res.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;

      // Extract filename from Content-Disposition header (set by backend)
      const disposition = res.headers.get("Content-Disposition");
      const filename = disposition
        ? disposition.split("filename=")[1]?.replace(/"/g, "")
        : `laporan-${reportType}.xlsx`;

      a.download = filename;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      window.URL.revokeObjectURL(url);
    } finally {
      setIsExporting(false);
    }
  };

  return { download, isExporting };
}
