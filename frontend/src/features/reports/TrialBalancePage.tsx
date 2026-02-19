import { useState, useMemo } from "react";
import { format, startOfMonth, endOfMonth } from "date-fns";
import { CheckCircle, AlertTriangle, Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatIDR } from "@/lib/formatNumber";
import { cn } from "@/lib/utils";
import { useTrialBalance } from "./useReports";
import { DrillDownModal } from "./DrillDownModal";
import { useExcelExport } from "./useExcelExport";
import type { TrialBalanceLine } from "./useReports";

const DATE_FMT = "yyyy-MM-dd";

function defaultDates() {
  const now = new Date();
  return {
    startDate: format(startOfMonth(now), DATE_FMT),
    endDate: format(endOfMonth(now), DATE_FMT),
  };
}

function AmountCell({
  value,
  onClick,
  className,
}: {
  value: string;
  onClick?: () => void;
  className?: string;
}) {
  const { text, isNegative } = formatIDR(value);
  return (
    <TableCell
      className={cn(
        "text-right tabular-nums",
        onClick && "cursor-pointer hover:bg-blue-50",
        isNegative && "text-red-600",
        className,
      )}
      onClick={onClick}
    >
      {text}
    </TableCell>
  );
}

export default function TrialBalancePage() {
  const defaults = useMemo(defaultDates, []);
  const [startDate, setStartDate] = useState(defaults.startDate);
  const [endDate, setEndDate] = useState(defaults.endDate);

  const [queryParams, setQueryParams] = useState({
    startDate: defaults.startDate,
    endDate: defaults.endDate,
  });

  const { data, isLoading, error } = useTrialBalance(
    queryParams.startDate,
    queryParams.endDate,
  );

  const { download, isExporting } = useExcelExport();

  // Drill-down modal state
  const [drillDown, setDrillDown] = useState<{
    open: boolean;
    accountId: number | null;
    accountCode: string;
    accountName: string;
  }>({ open: false, accountId: null, accountCode: "", accountName: "" });

  function handleView() {
    setQueryParams({ startDate, endDate });
  }

  function openDrillDown(line: TrialBalanceLine) {
    setDrillDown({
      open: true,
      accountId: line.account_id,
      accountCode: line.code,
      accountName: line.name,
    });
  }

  function handleExport() {
    download("trial-balance", {
      start_date: queryParams.startDate,
      end_date: queryParams.endDate,
    });
  }

  function renderBalanceIndicator() {
    if (!data) return null;
    if (data.is_balanced) {
      return (
        <div className="flex items-center gap-2 text-green-600 text-sm px-4 py-2 bg-green-50 border-t">
          <CheckCircle className="h-4 w-4" />
          <span>Seimbang</span>
        </div>
      );
    }
    const totalDebit = parseFloat(data.total_debit) || 0;
    const totalCredit = parseFloat(data.total_credit) || 0;
    const diff = formatIDR(totalDebit - totalCredit);
    return (
      <div className="flex items-center gap-2 text-red-600 text-sm px-4 py-2 bg-red-50 border-t">
        <AlertTriangle className="h-4 w-4" />
        <span>
          Tidak Seimbang - Selisih: {diff.text}
        </span>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Period selector */}
      <div className="border rounded-lg bg-white p-4 space-y-4">
        <h2 className="text-lg font-medium text-gray-900">Neraca Saldo</h2>
        <div className="grid gap-4 sm:grid-cols-3 items-end">
          <div>
            <Label htmlFor="start_date">Periode Mulai</Label>
            <Input
              id="start_date"
              type="date"
              value={startDate}
              onChange={(e) => setStartDate(e.target.value)}
            />
          </div>
          <div>
            <Label htmlFor="end_date">Periode Akhir</Label>
            <Input
              id="end_date"
              type="date"
              value={endDate}
              onChange={(e) => setEndDate(e.target.value)}
            />
          </div>
          <Button onClick={handleView}>Lihat Laporan</Button>
        </div>
      </div>

      {/* Report content */}
      <div className="border rounded-lg bg-white overflow-hidden">
        {/* Report header */}
        <div className="text-center py-4 border-b relative">
          <p className="font-semibold text-gray-900">PT Gass Indonesia</p>
          <p className="text-sm font-medium text-gray-700">NERACA SALDO</p>
          <p className="text-xs text-gray-500">
            Periode: {queryParams.startDate} s.d. {queryParams.endDate}
          </p>
          <div className="absolute right-4 top-4">
            <Button
              variant="outline"
              size="sm"
              onClick={handleExport}
              disabled={isExporting || !data}
            >
              <Download className="h-4 w-4 mr-1" />
              {isExporting ? "Mengunduh..." : "Unduh Excel"}
            </Button>
          </div>
        </div>

        {isLoading ? (
          <div className="p-4 space-y-2">
            {Array.from({ length: 10 }).map((_, i) => (
              <Skeleton key={i} className="h-8 w-full" />
            ))}
          </div>
        ) : error ? (
          <p className="text-sm text-red-500 py-8 text-center">
            Gagal memuat laporan. Silakan coba lagi.
          </p>
        ) : !data ? (
          <p className="text-sm text-muted-foreground py-8 text-center">
            Tidak ada data untuk periode yang dipilih
          </p>
        ) : (
          <>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-[100px]">Kode</TableHead>
                  <TableHead>Nama Akun</TableHead>
                  <TableHead className="text-right w-[160px]">Debit</TableHead>
                  <TableHead className="text-right w-[160px]">Kredit</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(data.lines ?? []).map((line) => (
                  <TableRow key={line.account_id}>
                    <TableCell
                      className="text-gray-500 font-mono text-xs"
                      style={{ paddingLeft: `${(line.depth + 1) * 16}px` }}
                    >
                      {line.code}
                    </TableCell>
                    <TableCell style={{ paddingLeft: `${(line.depth + 1) * 16}px` }}>
                      {line.name}
                    </TableCell>
                    <AmountCell
                      value={line.total_debit}
                      onClick={() => openDrillDown(line)}
                    />
                    <AmountCell
                      value={line.total_credit}
                      onClick={() => openDrillDown(line)}
                    />
                  </TableRow>
                ))}

                {/* Grand total row */}
                <TableRow className="border-t-4 border-double bg-gray-50">
                  <TableCell />
                  <TableCell className="font-bold text-base">Total</TableCell>
                  <TableCell className="text-right tabular-nums font-bold text-base">
                    {formatIDR(data.total_debit).text}
                  </TableCell>
                  <TableCell className="text-right tabular-nums font-bold text-base">
                    {formatIDR(data.total_credit).text}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>

            {renderBalanceIndicator()}
          </>
        )}
      </div>

      <DrillDownModal
        open={drillDown.open}
        onOpenChange={(open) => setDrillDown((prev) => ({ ...prev, open }))}
        accountId={drillDown.accountId}
        accountCode={drillDown.accountCode}
        accountName={drillDown.accountName}
        startDate={queryParams.startDate}
        endDate={queryParams.endDate}
      />
    </div>
  );
}
