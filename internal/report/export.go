package report

import (
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

const (
	companyName = "PT Gass Indonesia"
	// Number format: positive with thousands separator, negative in red parentheses.
	amountFormat = `#,##0.00;[Red](#,##0.00)`
	percentFormat = `0.00"%"`
)

// --- Shared Excel helpers ---

// createStyles creates reusable styles for the workbook.
type excelStyles struct {
	header    int
	bold      int
	amount    int
	totalBold int
	percent   int
	sectionBold int
}

func createStyles(f *excelize.File) (*excelStyles, error) {
	header, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14},
	})
	if err != nil {
		return nil, err
	}

	bold, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})
	if err != nil {
		return nil, err
	}

	amount, err := f.NewStyle(&excelize.Style{
		CustomNumFmt: strPtr(amountFormat),
	})
	if err != nil {
		return nil, err
	}

	totalBold, err := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true},
		Border: []excelize.Border{{Type: "top", Style: 1, Color: "000000"}},
		CustomNumFmt: strPtr(amountFormat),
	})
	if err != nil {
		return nil, err
	}

	pct, err := f.NewStyle(&excelize.Style{
		CustomNumFmt: strPtr(percentFormat),
	})
	if err != nil {
		return nil, err
	}

	sectionBold, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 11},
	})
	if err != nil {
		return nil, err
	}

	return &excelStyles{
		header:      header,
		bold:        bold,
		amount:      amount,
		totalBold:   totalBold,
		percent:     pct,
		sectionBold: sectionBold,
	}, nil
}

func strPtr(s string) *string { return &s }

// parseAmount parses a string amount to float64 for Excel cells.
func parseAmount(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// setCell is a shorthand for setting a cell value.
func setCell(f *excelize.File, sheet, cell string, val interface{}) {
	f.SetCellValue(sheet, cell, val)
}

// setCellStyle applies style to a cell.
func setCellStyle(f *excelize.File, sheet, cell string, style int) {
	f.SetCellStyle(sheet, cell, cell, style)
}

// colName returns the Excel column name for a 0-based index.
func colName(idx int) string {
	name, _ := excelize.ColumnNumberToName(idx + 1)
	return name
}

// cell returns a cell reference like "A1".
func cell(col int, row int) string {
	return fmt.Sprintf("%s%d", colName(col), row)
}

// writeReportHeader writes company name, report title, and period info.
func writeReportHeader(f *excelize.File, sheet string, styles *excelStyles, title, period string) int {
	row := 1
	setCell(f, sheet, cell(0, row), companyName)
	setCellStyle(f, sheet, cell(0, row), styles.header)
	row++
	setCell(f, sheet, cell(0, row), title)
	setCellStyle(f, sheet, cell(0, row), styles.bold)
	row++
	setCell(f, sheet, cell(0, row), period)
	row += 2 // blank row
	return row
}

// writeComparativeHeaders writes column headers for comparative reports.
func writeComparativeHeaders(f *excelize.File, sheet string, styles *excelStyles, row int) int {
	headers := []string{"Kode", "Nama Akun", "Periode Ini", "Periode Lalu", "Selisih", "%"}
	for i, h := range headers {
		setCell(f, sheet, cell(i, row), h)
		setCellStyle(f, sheet, cell(i, row), styles.bold)
	}
	return row + 1
}

// writeComparativeLine writes a single comparative line to the sheet.
func writeComparativeLine(f *excelize.File, sheet string, styles *excelStyles, row int, line ComparativeLine) {
	setCell(f, sheet, cell(0, row), line.Code)
	setCell(f, sheet, cell(1, row), line.Name)
	setCell(f, sheet, cell(2, row), parseAmount(line.CurrentAmount))
	setCellStyle(f, sheet, cell(2, row), styles.amount)
	setCell(f, sheet, cell(3, row), parseAmount(line.PreviousAmount))
	setCellStyle(f, sheet, cell(3, row), styles.amount)
	setCell(f, sheet, cell(4, row), parseAmount(line.Selisih))
	setCellStyle(f, sheet, cell(4, row), styles.amount)
	if line.Percentage != nil {
		setCell(f, sheet, cell(5, row), *line.Percentage)
		setCellStyle(f, sheet, cell(5, row), styles.percent)
	}
}

// writeComparativeSummaryRow writes a summary total row.
func writeComparativeSummaryRow(f *excelize.File, sheet string, styles *excelStyles, row int, label string, summary ComparativeSummary) {
	setCell(f, sheet, cell(1, row), label)
	setCellStyle(f, sheet, cell(1, row), styles.bold)
	setCell(f, sheet, cell(2, row), parseAmount(summary.CurrentAmount))
	setCellStyle(f, sheet, cell(2, row), styles.totalBold)
	setCell(f, sheet, cell(3, row), parseAmount(summary.PreviousAmount))
	setCellStyle(f, sheet, cell(3, row), styles.totalBold)
	setCell(f, sheet, cell(4, row), parseAmount(summary.Selisih))
	setCellStyle(f, sheet, cell(4, row), styles.totalBold)
	if summary.Percentage != nil {
		setCell(f, sheet, cell(5, row), *summary.Percentage)
		setCellStyle(f, sheet, cell(5, row), styles.percent)
	}
}

// setColumnWidths sets appropriate column widths for comparative reports.
func setComparativeColumnWidths(f *excelize.File, sheet string) {
	f.SetColWidth(sheet, "A", "A", 12)  // Kode
	f.SetColWidth(sheet, "B", "B", 35)  // Nama Akun
	f.SetColWidth(sheet, "C", "C", 18)  // Periode Ini
	f.SetColWidth(sheet, "D", "D", 18)  // Periode Lalu
	f.SetColWidth(sheet, "E", "E", 18)  // Selisih
	f.SetColWidth(sheet, "F", "F", 10)  // %
}

// --- Income Statement Export ---

// ExportIncomeStatementToExcel creates an Excel file for the income statement.
func ExportIncomeStatementToExcel(report *IncomeStatementResponse) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Laporan Laba Rugi"
	f.SetSheetName("Sheet1", sheet)

	styles, err := createStyles(f)
	if err != nil {
		return nil, fmt.Errorf("create styles: %w", err)
	}

	period := fmt.Sprintf("Periode: %s s/d %s", report.PeriodStart, report.PeriodEnd)
	row := writeReportHeader(f, sheet, styles, "Laporan Laba Rugi", period)
	row = writeComparativeHeaders(f, sheet, styles, row)

	// Revenue section.
	setCell(f, sheet, cell(0, row), "PENDAPATAN")
	setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
	row++

	for _, line := range report.Revenue {
		writeComparativeLine(f, sheet, styles, row, line)
		row++
	}
	writeComparativeSummaryRow(f, sheet, styles, row, "Total Pendapatan", report.TotalRevenue)
	row += 2

	// Expenses section.
	setCell(f, sheet, cell(0, row), "BEBAN")
	setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
	row++

	for _, line := range report.Expenses {
		writeComparativeLine(f, sheet, styles, row, line)
		row++
	}
	writeComparativeSummaryRow(f, sheet, styles, row, "Total Beban", report.TotalExpenses)
	row += 2

	// Net income.
	writeComparativeSummaryRow(f, sheet, styles, row, "LABA/RUGI BERSIH", report.NetIncome)

	setComparativeColumnWidths(f, sheet)

	return f, nil
}

// --- Balance Sheet Export ---

// ExportBalanceSheetToExcel creates an Excel file for the balance sheet.
func ExportBalanceSheetToExcel(report *BalanceSheetResponse) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Neraca"
	f.SetSheetName("Sheet1", sheet)

	styles, err := createStyles(f)
	if err != nil {
		return nil, fmt.Errorf("create styles: %w", err)
	}

	period := fmt.Sprintf("Per tanggal: %s", report.AsOfDate)
	row := writeReportHeader(f, sheet, styles, "Neraca", period)
	row = writeComparativeHeaders(f, sheet, styles, row)

	// Assets section.
	setCell(f, sheet, cell(0, row), "ASET")
	setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
	row++

	for _, line := range report.Assets {
		writeComparativeLine(f, sheet, styles, row, line)
		row++
	}
	writeComparativeSummaryRow(f, sheet, styles, row, "Total Aset", report.TotalAssets)
	row += 2

	// Liabilities section.
	setCell(f, sheet, cell(0, row), "LIABILITAS")
	setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
	row++

	for _, line := range report.Liabilities {
		writeComparativeLine(f, sheet, styles, row, line)
		row++
	}
	writeComparativeSummaryRow(f, sheet, styles, row, "Total Liabilitas", report.TotalLiabilities)
	row += 2

	// Equity section.
	setCell(f, sheet, cell(0, row), "EKUITAS")
	setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
	row++

	for _, line := range report.Equity {
		writeComparativeLine(f, sheet, styles, row, line)
		row++
	}
	writeComparativeSummaryRow(f, sheet, styles, row, "Total Ekuitas", report.TotalEquity)
	row += 2

	// Balance check.
	if report.IsBalanced {
		setCell(f, sheet, cell(1, row), "Neraca Seimbang (Balanced)")
	} else {
		setCell(f, sheet, cell(1, row), "PERHATIAN: Neraca Tidak Seimbang!")
	}
	setCellStyle(f, sheet, cell(1, row), styles.bold)

	setComparativeColumnWidths(f, sheet)

	return f, nil
}

// --- Cash Flow Export ---

// ExportCashFlowToExcel creates an Excel file for the cash flow statement.
func ExportCashFlowToExcel(report *CashFlowResponse) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Laporan Arus Kas"
	f.SetSheetName("Sheet1", sheet)

	styles, err := createStyles(f)
	if err != nil {
		return nil, fmt.Errorf("create styles: %w", err)
	}

	methodLabel := "Metode Langsung"
	if report.Method == "indirect" {
		methodLabel = "Metode Tidak Langsung"
	}
	period := fmt.Sprintf("Periode: %s s/d %s (%s)", report.PeriodStart, report.PeriodEnd, methodLabel)
	row := writeReportHeader(f, sheet, styles, "Laporan Arus Kas", period)

	// Column headers for cash flow (simpler: Kode, Nama, Jumlah).
	headers := []string{"Kode", "Keterangan", "Jumlah"}
	for i, h := range headers {
		setCell(f, sheet, cell(i, row), h)
		setCellStyle(f, sheet, cell(i, row), styles.bold)
	}
	row++

	categoryLabels := map[string]string{
		"operating":  "Aktivitas Operasi",
		"investing":  "Aktivitas Investasi",
		"financing":  "Aktivitas Pendanaan",
	}

	var netCash float64
	for _, cat := range report.Categories {
		label := categoryLabels[cat.Category]
		if label == "" {
			label = cat.Category
		}
		setCell(f, sheet, cell(0, row), label)
		setCellStyle(f, sheet, cell(0, row), styles.sectionBold)
		row++

		for _, line := range cat.Lines {
			setCell(f, sheet, cell(0, row), line.Code)
			setCell(f, sheet, cell(1, row), line.Name)
			setCell(f, sheet, cell(2, row), parseAmount(line.Amount))
			setCellStyle(f, sheet, cell(2, row), styles.amount)
			row++
		}

		subtotal := parseAmount(cat.Subtotal)
		netCash += subtotal
		setCell(f, sheet, cell(1, row), fmt.Sprintf("Subtotal %s", label))
		setCellStyle(f, sheet, cell(1, row), styles.bold)
		setCell(f, sheet, cell(2, row), subtotal)
		setCellStyle(f, sheet, cell(2, row), styles.totalBold)
		row += 2
	}

	// Net cash change.
	setCell(f, sheet, cell(1, row), "Kenaikan/Penurunan Kas Bersih")
	setCellStyle(f, sheet, cell(1, row), styles.bold)
	setCell(f, sheet, cell(2, row), netCash)
	setCellStyle(f, sheet, cell(2, row), styles.totalBold)
	row += 2

	// Begin/end balance.
	setCell(f, sheet, cell(1, row), "Saldo Awal Kas")
	setCell(f, sheet, cell(2, row), parseAmount(report.BeginBalance))
	setCellStyle(f, sheet, cell(2, row), styles.amount)
	row++
	setCell(f, sheet, cell(1, row), "Saldo Akhir Kas")
	setCellStyle(f, sheet, cell(1, row), styles.bold)
	setCell(f, sheet, cell(2, row), parseAmount(report.EndBalance))
	setCellStyle(f, sheet, cell(2, row), styles.totalBold)

	f.SetColWidth(sheet, "A", "A", 12)
	f.SetColWidth(sheet, "B", "B", 35)
	f.SetColWidth(sheet, "C", "C", 18)

	return f, nil
}

// --- Trial Balance Export ---

// ExportTrialBalanceToExcel creates an Excel file for the trial balance.
func ExportTrialBalanceToExcel(report *TrialBalanceResponse) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Neraca Saldo"
	f.SetSheetName("Sheet1", sheet)

	styles, err := createStyles(f)
	if err != nil {
		return nil, fmt.Errorf("create styles: %w", err)
	}

	period := fmt.Sprintf("Periode: %s s/d %s", report.PeriodStart, report.PeriodEnd)
	row := writeReportHeader(f, sheet, styles, "Neraca Saldo", period)

	// Column headers.
	headers := []string{"Kode", "Nama Akun", "Debit", "Kredit"}
	for i, h := range headers {
		setCell(f, sheet, cell(i, row), h)
		setCellStyle(f, sheet, cell(i, row), styles.bold)
	}
	row++

	for _, line := range report.Lines {
		setCell(f, sheet, cell(0, row), line.Code)
		setCell(f, sheet, cell(1, row), line.Name)
		setCell(f, sheet, cell(2, row), parseAmount(line.TotalDebit))
		setCellStyle(f, sheet, cell(2, row), styles.amount)
		setCell(f, sheet, cell(3, row), parseAmount(line.TotalCredit))
		setCellStyle(f, sheet, cell(3, row), styles.amount)
		row++
	}

	// Grand total row.
	setCell(f, sheet, cell(1, row), "TOTAL")
	setCellStyle(f, sheet, cell(1, row), styles.bold)
	setCell(f, sheet, cell(2, row), parseAmount(report.TotalDebit))
	setCellStyle(f, sheet, cell(2, row), styles.totalBold)
	setCell(f, sheet, cell(3, row), parseAmount(report.TotalCredit))
	setCellStyle(f, sheet, cell(3, row), styles.totalBold)
	row++

	// Balance check.
	if report.IsBalanced {
		setCell(f, sheet, cell(1, row), "Neraca Saldo Seimbang (Balanced)")
	} else {
		setCell(f, sheet, cell(1, row), "PERHATIAN: Neraca Saldo Tidak Seimbang!")
	}
	setCellStyle(f, sheet, cell(1, row), styles.bold)

	f.SetColWidth(sheet, "A", "A", 12)
	f.SetColWidth(sheet, "B", "B", 35)
	f.SetColWidth(sheet, "C", "C", 18)
	f.SetColWidth(sheet, "D", "D", 18)

	return f, nil
}
