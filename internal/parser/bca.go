package parser

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// bcaParser handles BCA bisnis and personal e-statement PDFs.
// Both formats (REKENING GIRO and REKENING TAHAPAN) use identical parsing logic.
type bcaParser struct{}

type bcaState int

const (
	bcaIdle bcaState = iota
	bcaInTransaction
)

// Indonesian month name mapping for PERIODE header.
var indonesianMonths = map[string]time.Month{
	"JANUARI":   time.January,
	"FEBRUARI":  time.February,
	"MARET":     time.March,
	"APRIL":     time.April,
	"MEI":       time.May,
	"JUNI":      time.June,
	"JULI":      time.July,
	"AGUSTUS":   time.August,
	"SEPTEMBER": time.September,
	"OKTOBER":   time.October,
	"NOVEMBER":  time.November,
	"DESEMBER":  time.December,
}

var (
	// Matches DD/MM at start of line (date line).
	bcaDateRe = regexp.MustCompile(`^(\d{2})/(\d{2})$`)
	// Matches formatted amounts like "19,000,000.00" or "2,500.00" or "30,000.00".
	bcaAmountRe = regexp.MustCompile(`^[\d,]+\.\d{2}$`)
	// Matches page marker like "1" followed by " /" on next line.
	bcaPageNumRe = regexp.MustCompile(`^\d+$`)
	// Matches "TANGGAL :DD/MM" backdated entries.
	bcaTanggalRe = regexp.MustCompile(`^TANGGAL\s*:(\d{2})/(\d{2})$`)
)

// BCA transaction type lines and their default directions.
var bcaTypePatterns = []struct {
	prefix    string
	direction string // "debit" or "credit" or "" (determined later by DB/CR suffix)
}{
	{"TRSF E-BANKING CR", "credit"},
	{"TRSF E-BANKING DB", "debit"},
	{"BI-FAST DB", "debit"},
	{"BI-FAST CR", "credit"},
	{"SWITCHING CR", "credit"},
	{"SWITCHING DB", "debit"},
	{"BIAYA ADM", "debit"},
}

func (p *bcaParser) Parse(pdfBytes []byte) (*ParseResult, error) {
	text, err := DecryptAndExtractText(pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("BCA parse: %w", err)
	}

	lines := strings.Split(text, "\n")

	// Extract header info.
	accountNo, period, year, month, err := extractBCAHeader(lines)
	if err != nil {
		return nil, fmt.Errorf("BCA header: %w", err)
	}

	// Parse transactions.
	transactions, err := parseBCATransactions(lines, year, month)
	if err != nil {
		return nil, err
	}

	if len(transactions) == 0 {
		return nil, fmt.Errorf("BCA parse: no transactions found")
	}

	// Validate all transactions.
	for i, tx := range transactions {
		if err := validateTransaction(tx, i); err != nil {
			return nil, fmt.Errorf("BCA parse: %w", err)
		}
	}

	return &ParseResult{
		Transactions: transactions,
		AccountNo:    accountNo,
		Period:       period,
	}, nil
}

func extractBCAHeader(lines []string) (accountNo string, period string, year int, month time.Month, err error) {
	for i, line := range lines {
		line = strings.TrimSpace(line)

		// Extract account number: line after "NO. REKENING" and ":"
		if line == "NO. REKENING" {
			// Skip ":" line, then get the account number.
			for j := i + 1; j < len(lines) && j <= i+3; j++ {
				val := strings.TrimSpace(lines[j])
				if val == ":" || val == "" {
					continue
				}
				if accountNo == "" {
					accountNo = val
				}
				break
			}
		}

		// Extract period: line after "PERIODE" and ":"
		if line == "PERIODE" {
			for j := i + 1; j < len(lines) && j <= i+3; j++ {
				val := strings.TrimSpace(lines[j])
				if val == ":" || val == "" {
					continue
				}
				if period == "" {
					period = val
					// Parse "MEI 2025" or "AGUSTUS 2025"
					year, month, err = parseBCAPeriod(val)
					if err != nil {
						return "", "", 0, 0, err
					}
				}
				break
			}
		}

		// Once we have both, stop scanning.
		if accountNo != "" && period != "" {
			break
		}
	}

	if accountNo == "" {
		return "", "", 0, 0, fmt.Errorf("account number not found in header")
	}
	if period == "" {
		return "", "", 0, 0, fmt.Errorf("period not found in header")
	}

	return accountNo, period, year, month, nil
}

func parseBCAPeriod(period string) (int, time.Month, error) {
	parts := strings.Fields(strings.TrimSpace(period))
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid period format: %q", period)
	}

	monthName := strings.ToUpper(parts[0])
	m, ok := indonesianMonths[monthName]
	if !ok {
		return 0, 0, fmt.Errorf("unknown Indonesian month: %q", parts[0])
	}

	var y int
	if _, err := fmt.Sscanf(parts[1], "%d", &y); err != nil {
		return 0, 0, fmt.Errorf("invalid year in period: %q", parts[1])
	}

	return y, m, nil
}

func parseBCATransactions(lines []string, year int, month time.Month) ([]ParsedTransaction, error) {
	var transactions []ParsedTransaction
	state := bcaIdle

	var currentDate time.Time
	var currentDirection string
	var currentTypeLine string
	var descLines []string
	var amounts []decimal.Decimal // collect formatted amounts for current transaction group

	// Track whether we're past the column headers on any page.
	pastHeaders := false

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if line == "" {
			continue
		}

		// Skip header/footer lines.
		if isSkipLine(line) {
			continue
		}

		// Detect when we pass "SALDO" column header (marks end of page header).
		if line == "SALDO" {
			pastHeaders = true
			continue
		}

		if !pastHeaders {
			continue
		}

		// Skip page number markers (standalone digit followed by " /").
		if bcaPageNumRe.MatchString(line) {
			// Check if next non-empty line is " /"
			if j := nextNonEmpty(lines, i+1); j < len(lines) {
				if strings.TrimSpace(lines[j]) == "/" {
					i = j
					continue
				}
			}
		}

		// Skip summary block at end.
		if isSummaryLine(line) {
			// Emit pending transaction before ending.
			if state == bcaInTransaction && len(amounts) > 0 {
				tx, err := buildBCATransaction(currentDate, currentDirection, currentTypeLine, descLines, amounts, year, month)
				if err != nil {
					return nil, err
				}
				transactions = append(transactions, tx...)
			}
			break
		}

		// Check for "Bersambung ke halaman berikut".
		if strings.HasPrefix(line, "Bersambung") {
			// End of page - we'll pick up on next page after headers.
			pastHeaders = false
			continue
		}

		// Check for SALDO AWAL (opening balance or summary block).
		if strings.HasPrefix(line, "SALDO AWAL") {
			// Emit pending transaction before switching to idle.
			if state == bcaInTransaction && len(amounts) > 0 {
				tx, err := buildBCATransaction(currentDate, currentDirection, currentTypeLine, descLines, amounts, year, month)
				if err != nil {
					return nil, err
				}
				transactions = append(transactions, tx...)
				amounts = nil
				descLines = nil
			}
			state = bcaIdle
			continue
		}

		// Date detection.
		if m := bcaDateRe.FindStringSubmatch(line); m != nil {
			// If we were in a transaction, it means the date started a new one.
			// But first, emit any pending transaction from amounts collected.
			if state == bcaInTransaction && len(amounts) > 0 {
				tx, err := buildBCATransaction(currentDate, currentDirection, currentTypeLine, descLines, amounts, year, month)
				if err != nil {
					return nil, err
				}
				transactions = append(transactions, tx...)
			}

			// Parse new date.
			day, mon := 0, 0
			fmt.Sscanf(m[1], "%d", &day)
			fmt.Sscanf(m[2], "%d", &mon)
			currentDate = time.Date(year, time.Month(mon), day, 0, 0, 0, 0, time.UTC)
			currentDirection = ""
			currentTypeLine = ""
			descLines = nil
			amounts = nil
			state = bcaInTransaction
			continue
		}

		if state == bcaInTransaction {
			// Check for TANGGAL backdated entry - override date.
			if m := bcaTanggalRe.FindStringSubmatch(line); m != nil {
				day, mon := 0, 0
				fmt.Sscanf(m[1], "%d", &day)
				fmt.Sscanf(m[2], "%d", &mon)
				currentDate = time.Date(year, time.Month(mon), day, 0, 0, 0, 0, time.UTC)
				continue
			}

			// Check for transaction type line.
			if dir, matched := matchBCAType(line); matched {
				// If we already have a type and amounts, emit previous transaction.
				if currentTypeLine != "" && len(amounts) > 0 {
					tx, err := buildBCATransaction(currentDate, currentDirection, currentTypeLine, descLines, amounts, year, month)
					if err != nil {
						return nil, err
					}
					transactions = append(transactions, tx...)
					descLines = nil
					amounts = nil
				}
				currentTypeLine = line
				currentDirection = dir
				continue
			}

			// Check for standalone "DB" - direction override.
			if line == "DB" {
				currentDirection = "debit"
				continue
			}

			// Check for formatted amount.
			if bcaAmountRe.MatchString(line) {
				amt, err := parseBCAAmount(line)
				if err != nil {
					return nil, fmt.Errorf("BCA parse: invalid amount %q at transaction date %s: %w", line, currentDate.Format("2006-01-02"), err)
				}
				amounts = append(amounts, amt)
				continue
			}

			// Accumulate description lines.
			descLines = append(descLines, line)
		}
	}

	// Emit last pending transaction.
	if state == bcaInTransaction && len(amounts) > 0 {
		tx, err := buildBCATransaction(currentDate, currentDirection, currentTypeLine, descLines, amounts, year, month)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, tx...)
	}

	return transactions, nil
}

// buildBCATransaction builds one or more transactions from accumulated state.
// BCA format has formatted amounts in the MUTASI column and SALDO column.
// The last amount is always the balance. The preceding amount(s) are transaction amounts.
// Multiple formatted amounts between balance lines mean multiple transactions share a date block.
func buildBCATransaction(date time.Time, direction string, typeLine string, descLines []string, amounts []decimal.Decimal, year int, month time.Month) ([]ParsedTransaction, error) {
	if len(amounts) == 0 {
		return nil, fmt.Errorf("BCA parse: no amounts for transaction at %s", date.Format("2006-01-02"))
	}

	// Filter out raw reference amounts (unformatted numbers like "19000000.00" in description).
	// These appear in description area and don't have commas.
	// The formatted amounts we care about always have commas: "19,000,000.00"
	// Since bcaAmountRe already matches only comma-formatted amounts, amounts slice is clean.

	// Build description from accumulated lines.
	desc := buildDescription(typeLine, descLines)

	// Detect tag.
	tag := DetectTag(desc, typeLine)

	if direction == "" {
		// Default to credit if no explicit direction was found.
		direction = "credit"
	}

	// With the actual BCA format, amounts alternate between MUTASI (transaction amount)
	// and SALDO (running balance). The last amount on a transaction group is always a balance.
	// For a single transaction: [amount, balance] -> 1 tx
	// For grouped transactions with same date: each has its own amount, last one followed by balance.

	// Simple case: 1 amount = transaction amount, no explicit balance (balance comes next group).
	// 2 amounts = [txn_amount, balance].
	// In practice from the text output, each BCA transaction block usually has exactly
	// 1 formatted amount (MUTASI) and optionally 1 balance (SALDO).

	// From observation: each transaction has exactly one formatted amount.
	// The balance appears at the end of a "balance group" (last tx before page break or next date).
	// We just assign the first amount as the transaction amount.
	// If there are 2+, the last is the running balance.

	var txAmount decimal.Decimal
	var balanceAfter decimal.Decimal

	if len(amounts) == 1 {
		txAmount = amounts[0]
		// No explicit balance for this transaction.
	} else {
		// Last amount is balance, first is transaction amount.
		txAmount = amounts[0]
		balanceAfter = amounts[len(amounts)-1]
	}

	tx := ParsedTransaction{
		Date:         date,
		Description:  desc,
		Amount:       txAmount,
		Direction:    direction,
		BalanceAfter: balanceAfter,
		Tag:          tag,
	}

	return []ParsedTransaction{tx}, nil
}

func buildDescription(typeLine string, descLines []string) string {
	var parts []string
	if typeLine != "" {
		parts = append(parts, typeLine)
	}
	for _, l := range descLines {
		l = strings.TrimSpace(l)
		if l != "" && !isRawAmount(l) {
			parts = append(parts, l)
		}
	}
	return strings.Join(parts, " ")
}

// isRawAmount checks if a line looks like an unformatted BCA reference amount (e.g., "19000000.00").
// These appear in the KETERANGAN column as transfer references, not actual transaction amounts.
func isRawAmount(s string) bool {
	// Raw amounts: digits + optional single decimal point + digits, no commas.
	if strings.ContainsRune(s, ',') {
		return false
	}
	matched, _ := regexp.MatchString(`^\d+\.\d{2}$`, s)
	return matched
}

func matchBCAType(line string) (direction string, matched bool) {
	for _, tp := range bcaTypePatterns {
		if strings.HasPrefix(line, tp.prefix) {
			return tp.direction, true
		}
	}
	return "", false
}

func parseBCAAmount(s string) (decimal.Decimal, error) {
	// Remove commas (thousands separator), keep decimal point.
	cleaned := strings.ReplaceAll(s, ",", "")
	return decimal.NewFromString(cleaned)
}

func isSkipLine(line string) bool {
	// Check TANGGAL backdated entries first -- they should NOT be skipped.
	if bcaTanggalRe.MatchString(line) {
		return false
	}

	skipPrefixes := []string{
		"REKENING GIRO", "REKENING TAHAPAN",
		"KCU ", "KCP ",
		"RT0", "UNIT ",
		"THE MANSION", "JAKARTA", "JEBRES", "JL ", "KOTA ",
		"INDONESIA",
		"NO. REKENING", "HALAMAN", "MATA UANG",
		"CATATAN:", "Apabila nasabah", "telah menyetujui",
		"Rekening ini", "BCA berhak",
		"Laporan Mutasi",
		"TANGGAL", "KETERANGAN", "CBG", "MUTASI",
	}

	for _, prefix := range skipPrefixes {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}

	// Skip isolated punctuation/symbols.
	if line == ":" || line == "/" || line == "•" || line == "IDR" {
		return true
	}

	// Skip " • " type lines.
	trimmed := strings.TrimSpace(line)
	if trimmed == "•" || trimmed == "• " || trimmed == " •" {
		return true
	}

	return false
}

func isSummaryLine(line string) bool {
	return strings.HasPrefix(line, "MUTASI CR") ||
		strings.HasPrefix(line, "MUTASI DB") ||
		strings.HasPrefix(line, "SALDO AKHIR")
}

func nextNonEmpty(lines []string, start int) int {
	for i := start; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "" {
			return i
		}
	}
	return len(lines)
}

func validateTransaction(tx ParsedTransaction, index int) error {
	if tx.Amount.IsZero() {
		return fmt.Errorf("transaction %d has zero amount", index+1)
	}
	if tx.Date.IsZero() {
		return fmt.Errorf("transaction %d has zero date", index+1)
	}
	if tx.Direction != "debit" && tx.Direction != "credit" {
		return fmt.Errorf("transaction %d has invalid direction %q", index+1, tx.Direction)
	}
	if tx.Description == "" {
		return fmt.Errorf("transaction %d has empty description", index+1)
	}
	return nil
}
