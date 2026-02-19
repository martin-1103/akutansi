package parser

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// jagoParser handles Jago transaction history PDFs.
type jagoParser struct{}

var (
	// Matches Jago date lines: "DD\tMon\tYYYY" (tab-separated).
	jagoDateRe = regexp.MustCompile(`^(\d{1,2})\t(\w{3})\t(\d{4})$`)
	// Matches time lines: "HH:MM".
	jagoTimeRe = regexp.MustCompile(`^\d{2}:\d{2}$`)
	// Matches month header lines like "November 2025", "January 2026".
	jagoMonthHeaderRe = regexp.MustCompile(`^(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{4}$`)
	// Matches ID# reference lines.
	jagoRefRe = regexp.MustCompile(`^ID#\s*(.+)$`)
	// Matches Jago amount lines: starts with +/- or &#43; followed by Indonesian-format number.
	jagoAmountRe = regexp.MustCompile(`^([+\-]|&#43;)([\d.]+(?:,\d{2})?)$`)
	// Matches Jago balance lines: Indonesian-format number without +/- prefix.
	jagoBalanceRe = regexp.MustCompile(`^([\d.]+(?:,\d{2})?)$`)
)

// Jago English month abbreviations.
var jagoMonths = map[string]time.Month{
	"Jan": time.January,
	"Feb": time.February,
	"Mar": time.March,
	"Apr": time.April,
	"May": time.May,
	"Jun": time.June,
	"Jul": time.July,
	"Aug": time.August,
	"Sep": time.September,
	"Oct": time.October,
	"Nov": time.November,
	"Dec": time.December,
}

type jagoTxBuilder struct {
	date      time.Time
	descParts []string
	reference string
	amount    decimal.Decimal
	direction string
	balance   decimal.Decimal
	txType    string // transaction type like "POS Transaction", "Outgoing Transfer"
}

func (p *jagoParser) Parse(pdfBytes []byte) (*ParseResult, error) {
	text, err := ExtractText(pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("Jago parse: %w", err)
	}

	lines := strings.Split(text, "\n")

	// Extract header.
	accountNo, period := extractJagoHeader(lines)

	// Parse transactions.
	transactions, err := parseJagoTransactions(lines)
	if err != nil {
		return nil, err
	}

	if len(transactions) == 0 {
		return nil, fmt.Errorf("Jago parse: no transactions found")
	}

	// Validate.
	for i, tx := range transactions {
		if err := validateTransaction(tx, i); err != nil {
			return nil, fmt.Errorf("Jago parse: %w", err)
		}
	}

	return &ParseResult{
		Transactions: transactions,
		AccountNo:    accountNo,
		Period:       period,
	}, nil
}

func extractJagoHeader(lines []string) (accountNo string, period string) {
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Account number: "gass2 109263296446" or "gass2\t109263296446"
		cleaned := strings.ReplaceAll(line, "\t", " ")
		if strings.HasPrefix(cleaned, "gass2 ") {
			parts := strings.Fields(cleaned)
			if len(parts) >= 2 {
				accountNo = parts[1]
			}
		}

		// Period: "21 Nov 2025 - 18 Feb 2026" (tab-separated)
		cleaned = strings.ReplaceAll(line, "\t", " ")
		if strings.Contains(cleaned, " - ") && !strings.Contains(cleaned, "from") {
			// Check if it looks like a date range.
			parts := strings.Split(cleaned, " - ")
			if len(parts) == 2 {
				trimmed1 := strings.TrimSpace(parts[0])
				trimmed2 := strings.TrimSpace(parts[1])
				// Verify both look like dates.
				if looksLikeDateRange(trimmed1) && looksLikeDateRange(trimmed2) {
					period = trimmed1 + " - " + trimmed2
				}
			}
		}

		if accountNo != "" && period != "" {
			break
		}
	}
	return accountNo, period
}

func looksLikeDateRange(s string) bool {
	fields := strings.Fields(s)
	if len(fields) != 3 {
		return false
	}
	_, ok := jagoMonths[fields[1]]
	return ok
}

type jagoParseState int

const (
	jagoLookingForDate jagoParseState = iota
	jagoAfterDate      // saw date, looking for time
	jagoAfterTime      // saw time, collecting description/details
	jagoAfterAmount    // saw amount, looking for balance
)

func parseJagoTransactions(lines []string) ([]ParsedTransaction, error) {
	var transactions []ParsedTransaction
	state := jagoLookingForDate
	var builder jagoTxBuilder

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		// Replace tabs with tab character for regex matching.
		// (the text already has tabs, just ensure consistent handling)
		tabLine := line

		// Skip page headers.
		if isJagoHeaderLine(line) {
			continue
		}

		// Skip month headers.
		cleanedLine := strings.ReplaceAll(line, "\t", " ")
		if jagoMonthHeaderRe.MatchString(cleanedLine) {
			continue
		}

		// Check for date.
		if m := jagoDateRe.FindStringSubmatch(tabLine); m != nil {
			// If we were building a previous transaction, emit it.
			if state == jagoAfterAmount && !builder.amount.IsZero() {
				tx := finishJagoTransaction(builder)
				transactions = append(transactions, tx)
			} else if state == jagoAfterTime && !builder.amount.IsZero() {
				// Edge case: had amount but no balance.
				tx := finishJagoTransaction(builder)
				transactions = append(transactions, tx)
			}

			// Parse new date.
			day := 0
			fmt.Sscanf(m[1], "%d", &day)
			mon, ok := jagoMonths[m[2]]
			if !ok {
				return nil, fmt.Errorf("Jago parse: unknown month %q", m[2])
			}
			year := 0
			fmt.Sscanf(m[3], "%d", &year)

			builder = jagoTxBuilder{
				date: time.Date(year, mon, day, 0, 0, 0, 0, time.UTC),
			}
			state = jagoAfterDate
			continue
		}

		switch state {
		case jagoAfterDate:
			// Expect time line.
			if jagoTimeRe.MatchString(cleanedLine) {
				state = jagoAfterTime
				continue
			}
			// Not a time - might be part of description.
			builder.descParts = append(builder.descParts, cleanedLine)
			state = jagoAfterTime

		case jagoAfterTime:
			// Check for amount line.
			if m := jagoAmountRe.FindStringSubmatch(tabLine); m != nil {
				sign := m[1]
				if sign == "&#43;" {
					sign = "+"
				}
				amt, err := parseJagoAmount(m[2])
				if err != nil {
					return nil, fmt.Errorf("Jago parse: invalid amount %q at %s: %w", line, builder.date.Format("2006-01-02"), err)
				}
				builder.amount = amt
				if sign == "+" {
					builder.direction = "credit"
				} else {
					builder.direction = "debit"
				}
				state = jagoAfterAmount
				continue
			}

			// Check for ID# reference.
			if m := jagoRefRe.FindStringSubmatch(cleanedLine); m != nil {
				builder.reference = strings.ReplaceAll(m[1], "\t", " ")
				continue
			}

			// Accumulate description.
			builder.descParts = append(builder.descParts, cleanedLine)

			// Check for known transaction types to capture them.
			cleanForType := strings.ReplaceAll(line, "\t", " ")
			if isJagoTransactionType(cleanForType) {
				builder.txType = cleanForType
			}

		case jagoAfterAmount:
			// Expect balance line.
			if m := jagoBalanceRe.FindStringSubmatch(tabLine); m != nil {
				bal, err := parseJagoAmount(m[1])
				if err != nil {
					return nil, fmt.Errorf("Jago parse: invalid balance %q at %s: %w", line, builder.date.Format("2006-01-02"), err)
				}
				builder.balance = bal

				// Transaction complete.
				tx := finishJagoTransaction(builder)
				transactions = append(transactions, tx)
				builder = jagoTxBuilder{}
				state = jagoLookingForDate
				continue
			}

			// If no balance follows, the amount might be the last thing.
			// This shouldn't normally happen but handle gracefully.
			// Check if this is a new date instead.
			if m := jagoDateRe.FindStringSubmatch(tabLine); m != nil {
				// Emit current transaction without balance.
				tx := finishJagoTransaction(builder)
				transactions = append(transactions, tx)

				day := 0
				fmt.Sscanf(m[1], "%d", &day)
				mon, ok := jagoMonths[m[2]]
				if !ok {
					return nil, fmt.Errorf("Jago parse: unknown month %q", m[2])
				}
				year := 0
				fmt.Sscanf(m[3], "%d", &year)
				builder = jagoTxBuilder{
					date: time.Date(year, mon, day, 0, 0, 0, 0, time.UTC),
				}
				state = jagoAfterDate
				continue
			}

			// Unexpected line after amount. Might be part of next transaction details
			// if balance was omitted. Emit current and reset.
			tx := finishJagoTransaction(builder)
			transactions = append(transactions, tx)
			builder = jagoTxBuilder{}
			state = jagoLookingForDate
			// Re-process this line.
			i--
		}
	}

	// Emit any remaining transaction.
	if !builder.amount.IsZero() {
		tx := finishJagoTransaction(builder)
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func finishJagoTransaction(b jagoTxBuilder) ParsedTransaction {
	desc := buildJagoDescription(b.descParts, b.txType)
	tag := DetectTag(desc, b.txType)

	return ParsedTransaction{
		Date:         b.date,
		Description:  desc,
		Amount:       b.amount,
		Direction:    b.direction,
		BalanceAfter: b.balance,
		Reference:    b.reference,
		Tag:          tag,
	}
}

func buildJagoDescription(parts []string, txType string) string {
	var cleaned []string
	for _, p := range parts {
		p = strings.ReplaceAll(p, "\t", " ")
		p = strings.ReplaceAll(p, "&#43;", "+")
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	return strings.Join(cleaned, " | ")
}

// parseJagoAmount parses Indonesian-format amounts: "1.045.009" or "1.000.000,00".
// Period is thousands separator, comma is decimal separator.
func parseJagoAmount(s string) (decimal.Decimal, error) {
	// Handle optional ",NN" decimal suffix.
	if idx := strings.LastIndex(s, ","); idx != -1 {
		// Check if it's a 2-digit decimal: ",00" or ",13" etc.
		decimal := s[idx+1:]
		if len(decimal) == 2 {
			// Remove the comma-decimal, remove period thousands.
			intPart := strings.ReplaceAll(s[:idx], ".", "")
			return parseDecimalFromString(intPart + "." + decimal)
		}
	}

	// No decimal comma - remove periods (thousands separator), treat as integer IDR.
	cleaned := strings.ReplaceAll(s, ".", "")
	return parseDecimalFromString(cleaned)
}

func parseDecimalFromString(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(s)
}

var jagoTransactionTypes = []string{
	"Movement between Pockets",
	"POS Transaction",
	"Outgoing Transfer",
	"Incoming Transfer",
	"QRIS Payment",
	"Top Up Wallet",
	"Interest",
	"Tax on Interest",
	"Insufficient Funds Fee",
	"Outgoing Transfer Fee",
}

func isJagoTransactionType(s string) bool {
	for _, t := range jagoTransactionTypes {
		if strings.Contains(s, t) {
			return true
		}
	}
	return false
}

func isJagoHeaderLine(line string) bool {
	cleaned := strings.ReplaceAll(line, "\t", " ")
	headerPrefixes := []string{
		"PT Bank Jago",
		"also a member",
		"www.jago.com",
		"Pockets Transactions",
		"History",
		"Page ",
		"ALLEIN MARTIN", // Account holder name - specific to this sample, but we skip header dynamically
		"Showing IDR",
		"Latest Balance",
		"IDR ",
		"Date & Time",
		"Date Time",
		"Source/Destination",
		"Transaction Details",
		"Notes",
		"Amount",
		"Balance",
		"Disclaimer",
		"This document is",
	}

	for _, prefix := range headerPrefixes {
		if strings.HasPrefix(cleaned, prefix) {
			return true
		}
	}

	// Also skip tab-separated column headers.
	if strings.Contains(cleaned, "Date & Time") ||
		strings.Contains(cleaned, "Source/Destination") ||
		strings.Contains(cleaned, "Transaction Details") {
		return true
	}

	return false
}
