import { useState, useMemo } from "react";
import { format, endOfMonth, subMonths } from "date-fns";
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
import { useNeraca } from "./useReports";
import { DrillDownModal } from "./DrillDownModal";
import { useExcelExport } from "./useExcelExport";
import type { ComparativeLine, ComparativeSummary } from "./useReports";

const DATE_FMT = "yyyy-MM-dd";

function defaultDates() {
  const now = new Date();
  return {
    asOfDate: format(endOfMonth(now), DATE_FMT),
    compareAsOf: format(endOfMonth(subMonths(now, 1)), DATE_FMT),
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

type Layout = "vertikal" | "horizontal";

export default function NeracaPage() {
  const defaults = useMemo(defaultDates, []);
  const [asOfDate, setAsOfDate] = useState(defaults.asOfDate);
  const [compareAsOf, setCompareAsOf] = useState(defaults.compareAsOf);
  const [layout, setLayout] = useState<Layout>("vertikal");

  const [queryParams, setQueryParams] = useState({
    asOfDate: defaults.asOfDate,
    compareAsOf: defaults.compareAsOf,
  });

  const { data, isLoading, error } = useNeraca(
    queryParams.asOfDate,
    queryParams.compareAsOf,
  );

  const { download, isExporting } = useExcelExport();

  const [drillDown, setDrillDown] = useState<{
    open: boolean;
    accountId: number | null;
    accountCode: string;
    accountName: string;
  }>({ open: false, accountId: null, accountCode: "", accountName: "" });

  function handleView() {
    setQueryParams({ asOfDate, compareAsOf });
  }

  function handleExport() {
    download("neraca", {
      as_of_date: queryParams.asOfDate,
      compare_as_of: queryParams.compareAsOf,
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

  // For drill-down, Neraca uses the beginning of period (compare date) to as_of_date
  // We use compare_as_of as start, and as_of_date as end
  const drillDownStartDate = queryParams.compareAsOf;
  const drillDownEndDate = queryParams.asOfDate;

  function renderSectionRows(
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
        {(lines ?? []).map((line) => (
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

  function renderHorizontalSection(
    label: string,
    lines: ComparativeLine[],
    total: ComparativeSummary,
    totalLabel: string,
  ) {
    return (
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[80px]">Kode</TableHead>
            <TableHead>Nama Akun</TableHead>
            <TableHead className="text-right w-[120px]">Saat Ini</TableHead>
            <TableHead className="text-right w-[120px]">Sebelumnya</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow className="bg-gray-50">
            <TableCell colSpan={4} className="font-semibold text-gray-700">
              {label}
            </TableCell>
          </TableRow>
          {(lines ?? []).map((line) => (
            <TableRow key={line.account_id}>
              <TableCell
                className="text-gray-500 font-mono text-xs"
                style={{ paddingLeft: `${(line.depth + 1) * 12}px` }}
              >
                {line.code}
              </TableCell>
              <TableCell style={{ paddingLeft: `${(line.depth + 1) * 12}px` }}>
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
            </TableRow>
          ))}
          <TableRow className="border-t-2">
            <TableCell />
            <TableCell className="font-semibold">{totalLabel}</TableCell>
            <SummaryAmountCell value={total.current_amount} />
            <SummaryAmountCell value={total.previous_amount} />
          </TableRow>
        </TableBody>
      </Table>
    );
  }

  function renderBalanceIndicator() {
    if (!data) return null;
    if (data.is_balanced) {
      return (
        <div className="flex items-center gap-2 text-green-600 text-sm px-4 py-2 bg-green-50 border-t">
          <CheckCircle className="h-4 w-4" />
          <span>Neraca Seimbang</span>
        </div>
      );
    }
    const totalAset = parseFloat(data.total_assets.current_amount) || 0;
    const totalLiabEq =
      (parseFloat(data.total_liabilities.current_amount) || 0) +
      (parseFloat(data.total_equity.current_amount) || 0);
    const diff = formatIDR(totalAset - totalLiabEq);
    return (
      <div className="flex items-center gap-2 text-red-600 text-sm px-4 py-2 bg-red-50 border-t">
        <AlertTriangle className="h-4 w-4" />
        <span>
          Neraca Tidak Seimbang - Selisih: {diff.text}
        </span>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Period selector */}
      <div className="border rounded-lg bg-white p-4 space-y-4">
        <h2 className="text-lg font-medium text-gray-900">Neraca</h2>
        <div className="grid gap-4 sm:grid-cols-4 items-end">
          <div>
            <Label htmlFor="as_of_date">Per Tanggal</Label>
            <Input
              id="as_of_date"
              type="date"
              value={asOfDate}
              onChange={(e) => setAsOfDate(e.target.value)}
            />
          </div>
          <div>
            <Label htmlFor="compare_as_of">Bandingkan Per Tanggal</Label>
            <Input
              id="compare_as_of"
              type="date"
              value={compareAsOf}
              onChange={(e) => setCompareAsOf(e.target.value)}
            />
          </div>
          <div>
            <Label>Tampilan</Label>
            <div className="flex gap-1 mt-1">
              <Button
                variant={layout === "vertikal" ? "default" : "outline"}
                size="sm"
                onClick={() => setLayout("vertikal")}
              >
                Vertikal
              </Button>
              <Button
                variant={layout === "horizontal" ? "default" : "outline"}
                size="sm"
                onClick={() => setLayout("horizontal")}
              >
                Horizontal
              </Button>
            </div>
          </div>
          <Button onClick={handleView}>Lihat Laporan</Button>
        </div>
      </div>

      {/* Report content */}
      <div className="border rounded-lg bg-white overflow-hidden">
        {/* Report header */}
        <div className="text-center py-4 border-b relative">
          <p className="font-semibold text-gray-900">PT Gass Indonesia</p>
          <p className="text-sm font-medium text-gray-700">NERACA</p>
          <p className="text-xs text-gray-500">
            Per tanggal: {queryParams.asOfDate}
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
        ) : layout === "vertikal" ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[100px]">Kode</TableHead>
                <TableHead>Nama Akun</TableHead>
                <TableHead className="text-right w-[140px]">
                  Saat Ini
                </TableHead>
                <TableHead className="text-right w-[140px]">
                  Sebelumnya
                </TableHead>
                <TableHead className="text-right w-[140px]">Selisih</TableHead>
                <TableHead className="text-right w-[80px]">%</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {renderSectionRows(
                "ASET",
                data.assets,
                data.total_assets,
                "Total Aset",
              )}
              {renderSectionRows(
                "LIABILITAS",
                data.liabilities,
                data.total_liabilities,
                "Total Liabilitas",
              )}
              {renderSectionRows(
                "EKUITAS",
                data.equity,
                data.total_equity,
                "Total Ekuitas",
              )}
            </TableBody>
          </Table>
        ) : (
          /* Horizontal layout */
          <div className="grid grid-cols-1 lg:grid-cols-2 divide-y lg:divide-y-0 lg:divide-x">
            <div>
              {renderHorizontalSection(
                "ASET",
                data.assets,
                data.total_assets,
                "Total Aset",
              )}
            </div>
            <div>
              {renderHorizontalSection(
                "LIABILITAS",
                data.liabilities,
                data.total_liabilities,
                "Total Liabilitas",
              )}
              {renderHorizontalSection(
                "EKUITAS",
                data.equity,
                data.total_equity,
                "Total Ekuitas",
              )}
            </div>
          </div>
        )}

        {renderBalanceIndicator()}
      </div>

      <DrillDownModal
        open={drillDown.open}
        onOpenChange={(open) => setDrillDown((prev) => ({ ...prev, open }))}
        accountId={drillDown.accountId}
        accountCode={drillDown.accountCode}
        accountName={drillDown.accountName}
        startDate={drillDownStartDate}
        endDate={drillDownEndDate}
      />
    </div>
  );
}
