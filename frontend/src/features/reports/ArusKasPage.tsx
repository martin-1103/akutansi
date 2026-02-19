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
import { useArusKas } from "./useReports";
import { DrillDownModal } from "./DrillDownModal";
import { useExcelExport } from "./useExcelExport";
import type { CashFlowLine } from "./useReports";

const DATE_FMT = "yyyy-MM-dd";

type Method = "direct" | "indirect";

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

const CATEGORY_LABELS: Record<string, string> = {
  operating: "Arus Kas dari Aktivitas Operasi",
  investing: "Arus Kas dari Aktivitas Investasi",
  financing: "Arus Kas dari Aktivitas Pendanaan",
};

export default function ArusKasPage() {
  const defaults = useMemo(defaultDates, []);
  const [startDate, setStartDate] = useState(defaults.startDate);
  const [endDate, setEndDate] = useState(defaults.endDate);
  const [compareStart, setCompareStart] = useState(defaults.compareStart);
  const [compareEnd, setCompareEnd] = useState(defaults.compareEnd);
  const [method, setMethod] = useState<Method>("direct");

  const [queryParams, setQueryParams] = useState({
    startDate: defaults.startDate,
    endDate: defaults.endDate,
    compareStart: defaults.compareStart,
    compareEnd: defaults.compareEnd,
    method: "direct" as Method,
  });

  const { data, isLoading, error } = useArusKas(
    queryParams.startDate,
    queryParams.endDate,
    queryParams.method,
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
    setQueryParams({ startDate, endDate, compareStart, compareEnd, method });
  }

  function openDrillDown(line: CashFlowLine) {
    setDrillDown({
      open: true,
      accountId: line.account_id,
      accountCode: line.code,
      accountName: line.name,
    });
  }

  function handleExport() {
    download("arus-kas", {
      start_date: queryParams.startDate,
      end_date: queryParams.endDate,
      method: queryParams.method,
      compare_start: queryParams.compareStart,
      compare_end: queryParams.compareEnd,
    });
  }

  const hasCompare = !!(data?.compare_start && data?.compare_end);

  return (
    <div className="space-y-6">
      {/* Period selector */}
      <div className="border rounded-lg bg-white p-4 space-y-4">
        <h2 className="text-lg font-medium text-gray-900">
          Laporan Arus Kas
        </h2>
        <div className="grid gap-4 sm:grid-cols-6 items-end">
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
          <div>
            <Label>Metode</Label>
            <div className="flex gap-1 mt-1">
              <Button
                variant={method === "direct" ? "default" : "outline"}
                size="sm"
                onClick={() => setMethod("direct")}
              >
                Langsung
              </Button>
              <Button
                variant={method === "indirect" ? "default" : "outline"}
                size="sm"
                onClick={() => setMethod("indirect")}
              >
                Tidak Langsung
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
          <p className="text-sm font-medium text-gray-700">
            LAPORAN ARUS KAS
          </p>
          <p className="text-xs text-gray-500">
            Periode: {queryParams.startDate} s.d. {queryParams.endDate}
          </p>
          <p className="text-xs text-gray-500">
            Metode: {queryParams.method === "direct" ? "Langsung" : "Tidak Langsung"}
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
                <TableHead>Keterangan</TableHead>
                <TableHead className="text-right w-[160px]">
                  Jumlah
                </TableHead>
                {hasCompare && (
                  <TableHead className="text-right w-[160px]">
                    Periode Lalu
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
            <TableBody>
              {(data.categories ?? []).map((cat) => (
                <>
                  {/* Category header */}
                  <TableRow key={`header-${cat.category}`} className="bg-gray-50">
                    <TableCell
                      colSpan={hasCompare ? 4 : 3}
                      className="font-semibold text-gray-700"
                    >
                      {CATEGORY_LABELS[cat.category] ?? cat.category}
                    </TableCell>
                  </TableRow>

                  {/* Line items */}
                  {(cat.lines ?? []).map((line) => (
                    <TableRow key={`line-${cat.category}-${line.account_id}`}>
                      <TableCell className="text-gray-500 font-mono text-xs pl-8">
                        {line.code}
                      </TableCell>
                      <TableCell className="pl-8">{line.name}</TableCell>
                      <AmountCell
                        value={line.amount}
                        onClick={() => openDrillDown(line)}
                      />
                      {hasCompare && <TableCell className="text-right">-</TableCell>}
                    </TableRow>
                  ))}

                  {/* Category subtotal */}
                  <TableRow key={`subtotal-${cat.category}`} className="border-t">
                    <TableCell />
                    <TableCell className="font-semibold text-sm">
                      Subtotal {CATEGORY_LABELS[cat.category] ?? cat.category}
                    </TableCell>
                    <SummaryAmountCell value={cat.subtotal} />
                    {hasCompare && <TableCell className="text-right">-</TableCell>}
                  </TableRow>
                </>
              ))}

              {/* Net cash change */}
              <TableRow className="border-t-4 border-double bg-gray-50">
                <TableCell />
                <TableCell className="font-bold">
                  Kenaikan/Penurunan Kas Bersih
                </TableCell>
                <SummaryAmountCell
                  value={data.net_cash_change.current_amount}
                  className="text-base"
                />
                {hasCompare && (
                  <SummaryAmountCell
                    value={data.net_cash_change.previous_amount}
                    className="text-base"
                  />
                )}
              </TableRow>

              {/* Beginning balance */}
              <TableRow>
                <TableCell />
                <TableCell className="font-medium text-gray-700">
                  Saldo Kas Awal Periode
                </TableCell>
                <SummaryAmountCell value={data.begin_balance} />
                {hasCompare && <TableCell className="text-right">-</TableCell>}
              </TableRow>

              {/* Ending balance */}
              <TableRow className="border-t-2">
                <TableCell />
                <TableCell className="font-bold text-base">
                  Saldo Kas Akhir Periode
                </TableCell>
                <SummaryAmountCell
                  value={data.end_balance}
                  className="text-base"
                />
                {hasCompare && <TableCell className="text-right">-</TableCell>}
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
