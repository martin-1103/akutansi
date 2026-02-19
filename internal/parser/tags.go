package parser

import "strings"

// DetectTag examines a transaction description and type to identify payment processor patterns.
func DetectTag(description string, transactionType string) TransactionTag {
	combined := strings.ToUpper(description + " " + transactionType)

	switch {
	case strings.Contains(combined, "BI-FAST") ||
		strings.Contains(combined, "BI FAST") ||
		strings.Contains(combined, "BIFAST") ||
		strings.Contains(combined, "BIF TRANSFER") ||
		strings.Contains(combined, "BIF BIAYA"):
		return TagBIFAST

	case strings.Contains(combined, "QRIS"):
		return TagQRIS

	case strings.Contains(combined, "POS TRANSACTION") ||
		strings.Contains(combined, "POS "):
		return TagPOS

	case strings.Contains(combined, "BIAYA ADM") ||
		strings.Contains(combined, "ADMIN FEE") ||
		strings.Contains(combined, "INSUFFICIENT FUNDS FEE") ||
		strings.Contains(combined, "OUTGOING TRANSFER FEE"):
		return TagFee

	case strings.Contains(combined, "INTEREST") ||
		strings.Contains(combined, "TAX ON INTEREST"):
		return TagInterest

	case strings.Contains(combined, "TRSF") ||
		strings.Contains(combined, "TRANSFER") ||
		strings.Contains(combined, "SWITCHING"):
		return TagTransfer

	default:
		return ""
	}
}
