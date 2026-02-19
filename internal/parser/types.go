package parser

import (
	"time"

	"github.com/shopspring/decimal"
)

// TransactionTag represents a detected payment processor or transaction pattern.
type TransactionTag string

const (
	TagBIFAST   TransactionTag = "BI-FAST"
	TagTransfer TransactionTag = "TRANSFER"
	TagQRIS     TransactionTag = "QRIS"
	TagPOS      TransactionTag = "POS"
	TagFee      TransactionTag = "FEE"
	TagInterest TransactionTag = "INTEREST"
)

// ParsedTransaction represents a single transaction extracted from a bank statement PDF.
type ParsedTransaction struct {
	Date         time.Time
	Description  string
	Amount       decimal.Decimal
	Direction    string // "debit" or "credit"
	BalanceAfter decimal.Decimal
	Reference    string
	Tag          TransactionTag // detected payment pattern, empty if none
}

// ParseResult holds the output of parsing a bank statement PDF.
type ParseResult struct {
	Transactions []ParsedTransaction
	AccountNo    string // extracted from PDF header
	Period       string // extracted from PDF header (e.g., "MEI 2025")
}
