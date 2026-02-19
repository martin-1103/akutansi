import { useState, useMemo } from "react";
import { format, startOfMonth, endOfMonth, subMonths } from "date-fns";
import { Download } from "lucide-react";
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
import { useLabaRugi } from "./useReports";
import { DrillDownModal } from "./DrillDownModal";
import { useExcelExport } from "./useExcelExport";
import type { ComparativeLine, ComparativeSummary } from "./useReports";

const DATE_FMT = "yyyy-MM-dd";

function defaultDates() {
  const now = new Date();
  return {
    startDate: format(startOfMonth(now), DATE_FMT),
    endDate: format(endOfMonth(now), DATE_FMT),
    compareStart: format(startOfMonth(subMonths(now, 1)), DATE_FMT),
    compareEnd: format(endOfMonth(subMonths(now, 1)), DATE_FMT),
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

function SummaryAmountCell({
  value,
  className,
}: {
  value: string;
  className?: string;
}) {
  const { text, isNegative } = formatIDR(value);
  return (
    <TableCell
      className={cn(
        "text-right tabular-nums font-semibold",
        isNegative && "text-red-600",
        className,
      )}
    >
      {text}
    </TableCell>
  );
}

function PercentCell({ value }: { value: number | null }) {
  if (value == null) return <TableCell className="text-right text-gray-400">-</TableCell>;
  const formatted = value.toFixed(1);
  return (
    <TableCell className="text-right tabular-nums">
      {value >= 0 ? formatted : `(${Math.abs(value).toFixed(1)})`}%
    </TableCell>
  );
}

export default function LabaRugiPage() {
  const defaults = useMemo(defaultDates, []);
  const [startDate, setStartDate] = useState(defaults.startDate);
  const [endDate, setEndDate] = useState(defaults.endDate);
  const [compareStart, setCompareStart] = useState(defaults.compareStart);
  const [compareEnd, setCompareEnd] = useState(defaults.compareEnd);

  // Query params -- only sent after user clicks "Lihat Laporan"
  const [queryParams, setQueryParams] = useState({
    startDate: defaults.startDate,
    endDate: defaults.endDate,
    compareStart: defaults.compareStart,
    compareEnd: defaults.compareEnd,
  });

  const { data, isLoading, error } = useLabaRugi(
    queryParams.startDate,
    queryParams.endDate,
    queryParams.compareStart,
    queryParams.compareEnd,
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
    setQueryParams({ startDate, endDate, compareStart, compareEnd });
  }

  function handleExport() {
    download("laba-rugi", {
      start_date: queryParams.startDate,
      end_date: queryParams.endDate,
      compare_start: queryParams.compareStart,
      compare_end: queryParams.compareEnd,
    });
  }

  function openDrillDown(line: ComparativeLine) {
    setDrillDown({
      open: true,
      accountId: line.account_id,
      accountCode: line.code,
      accountName: line.name,
    });
  }

  function renderSection(
    label: string,
    lines: ComparativeLine[],
    total: ComparativeSummary,
    totalLabel: string,
  ) {
    return (
      <>
        <TableRow className="bg-gray-50">
          <TableCell colSpan={6} className="font-semibold text-gray-700">
            {label}
          </TableCell>
        </TableRow>
        {lines.map((line) => (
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
              value={line.current_amount}
              onClick={() => openDrillDown(line)}
            />
            <AmountCell
              value={line.previous_amount}
              onClick={() => openDrillDown(line)}
            />
            <AmountCell value={line.selisih} />
            <PercentCell value={line.percentage} />
          </TableRow>
        ))}
        <TableRow className="border-t-2">
          <TableCell />
          <TableCell className="font-semibold">{totalLabel}</TableCell>
          <SummaryAmountCell value={total.current_amount} />
          <SummaryAmountCell value={total.previous_amount} />
          <SummaryAmountCell value={total.selisih} />
          <PercentCell value={total.percentage} />
        </TableRow>
      </>
    );
  }

  return (
    <div className="space-y-6">
      {/* Period selector */}
      <div className="border rounded-lg bg-white p-4 space-y-4">
        <h2 className="text-lg font-medium text-gray-900">
          Laporan Laba Rugi
        </h2>
        <div className="grid gap-4 sm:grid-cols-5 items-end">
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
          <div>
            <Label htmlFor="compare_start">Bandingkan Mulai</Label>
            <Input
              id="compare_start"
              type="date"
              value={compareStart}
              onChange={(e) => setCompareStart(e.target.value)}
            />
          </div>
          <div>
            <Label htmlFor="compare_end">Bandingkan Akhir</Label>
            <Input
              id="compare_end"
              type="date"
              value={compareEnd}
              onChange={(e) => setCompareEnd(e.target.value)}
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
          <p className="text-sm font-medium text-gray-700">
            LAPORAN LABA RUGI
          </p>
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
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[100px]">Kode</TableHead>
                <TableHead>Nama Akun</TableHead>
                <TableHead className="text-right w-[140px]">
                  Periode Ini
                </TableHead>
                <TableHead className="text-right w-[140px]">
                  Periode Lalu
                </TableHead>
                <TableHead className="text-right w-[140px]">Selisih</TableHead>
                <TableHead className="text-right w-[80px]">%</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {renderSection(
                "PENDAPATAN",
                data.revenue ?? [],
                data.total_revenue,
                "Total Pendapatan",
              )}
              {renderSection(
                "BEBAN",
                data.expenses ?? [],
                data.total_expenses,
                "Total Beban",
              )}
              {/* Net income */}
              <TableRow className="border-t-4 border-double bg-gray-50">
                <TableCell />
                <TableCell className="font-bold text-base">
                  LABA / RUGI BERSIH
                </TableCell>
                <SummaryAmountCell
                  value={data.net_income.current_amount}
                  className="text-base"
                />
                <SummaryAmountCell
                  value={data.net_income.previous_amount}
                  className="text-base"
                />
                <SummaryAmountCell
                  value={data.net_income.selisih}
                  className="text-base"
                />
                <PercentCell value={data.net_income.percentage} />
              </TableRow>
            </TableBody>
          </Table>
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
