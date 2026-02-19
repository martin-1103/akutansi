import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Skeleton } from "@/components/ui/skeleton";
import { formatIDR } from "@/lib/formatNumber";
import { useDrillDown } from "./useReports";
import { cn } from "@/lib/utils";

interface DrillDownModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accountId: number | null;
  accountCode: string;
  accountName: string;
  startDate: string;
  endDate: string;
}

export function DrillDownModal({
  open,
  onOpenChange,
  accountId,
  accountCode,
  accountName,
  startDate,
  endDate,
}: DrillDownModalProps) {
  const { data, isLoading } = useDrillDown(
    open ? accountId : null,
    startDate,
    endDate,
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-3xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {accountCode} - {accountName}
          </DialogTitle>
        </DialogHeader>

        {isLoading ? (
          <div className="space-y-2">
            {Array.from({ length: 5 }).map((_, i) => (
              <Skeleton key={i} className="h-8 w-full" />
            ))}
          </div>
        ) : !data?.entries?.length ? (
          <p className="text-sm text-muted-foreground py-8 text-center">
            Tidak ada jurnal untuk akun ini di periode yang dipilih
          </p>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Tanggal</TableHead>
                <TableHead>No. Jurnal</TableHead>
                <TableHead>Deskripsi</TableHead>
                <TableHead>Sumber</TableHead>
                <TableHead className="text-right">Debit</TableHead>
                <TableHead className="text-right">Kredit</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data.entries.map((entry) => {
                const amt = formatIDR(entry.amount);
                return (
                  <TableRow key={entry.id}>
                    <TableCell>{entry.entry_date}</TableCell>
                    <TableCell className="font-mono text-xs">
                      {entry.entry_number}
                    </TableCell>
                    <TableCell>
                      {entry.line_description ?? entry.entry_description}
                    </TableCell>
                    <TableCell>{entry.source}</TableCell>
                    <TableCell
                      className={cn(
                        "text-right tabular-nums",
                        entry.side === "debit" && amt.isNegative && "text-red-600",
                      )}
                    >
                      {entry.side === "debit" ? amt.text : ""}
                    </TableCell>
                    <TableCell
                      className={cn(
                        "text-right tabular-nums",
                        entry.side === "credit" && amt.isNegative && "text-red-600",
                      )}
                    >
                      {entry.side === "credit" ? amt.text : ""}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        )}
      </DialogContent>
    </Dialog>
  );
}
