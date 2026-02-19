package parser

import (
	"fmt"
	"os"
	"testing"
)

func TestBCABisnis(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/ESTATEMENT_00353520803_202505-1.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	p, err := GetParser("BCA")
	if err != nil {
		t.Fatalf("get parser: %v", err)
	}

	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	t.Logf("Account: %s", result.AccountNo)
	t.Logf("Period: %s", result.Period)
	t.Logf("Transaction count: %d", len(result.Transactions))

	if result.AccountNo != "0353520803" {
		t.Errorf("expected account 0353520803, got %s", result.AccountNo)
	}
	if result.Period != "MEI 2025" {
		t.Errorf("expected period MEI 2025, got %s", result.Period)
	}

	// BCA bisnis summary says: MUTASI CR 6 + MUTASI DB 29 = 35 transactions.
	if len(result.Transactions) < 30 {
		t.Errorf("expected ~35 transactions, got %d", len(result.Transactions))
	}

	// Print all transactions for debugging.
	for i, tx := range result.Transactions {
		fmt.Printf("[%d] %s | %s | %s | %s | bal=%s | tag=%s | ref=%s\n",
			i+1, tx.Date.Format("2006-01-02"), tx.Direction, tx.Amount.String(), tx.Description, tx.BalanceAfter.String(), tx.Tag, tx.Reference)
	}

	// Verify no zero amounts.
	for i, tx := range result.Transactions {
		if tx.Amount.IsZero() {
			t.Errorf("transaction %d has zero amount", i+1)
		}
		if tx.Date.Year() != 2025 {
			t.Errorf("transaction %d has wrong year: %d", i+1, tx.Date.Year())
		}
	}
}

func TestBCAPersonal(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/0154363374_AUG_2025.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	p, err := GetParser("BCA")
	if err != nil {
		t.Fatalf("get parser: %v", err)
	}

	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	t.Logf("Account: %s", result.AccountNo)
	t.Logf("Period: %s", result.Period)
	t.Logf("Transaction count: %d", len(result.Transactions))

	if result.AccountNo != "0154363374" {
		t.Errorf("expected account 0154363374, got %s", result.AccountNo)
	}
	if result.Period != "AGUSTUS 2025" {
		t.Errorf("expected period AGUSTUS 2025, got %s", result.Period)
	}

	// BCA personal summary: MUTASI CR 75 + MUTASI DB 3 = 78 transactions.
	if len(result.Transactions) < 70 {
		t.Errorf("expected ~78 transactions, got %d", len(result.Transactions))
	}

	// Print all transactions for debugging.
	for i, tx := range result.Transactions {
		fmt.Printf("[%d] %s | %s | %s | %s | bal=%s | tag=%s\n",
			i+1, tx.Date.Format("2006-01-02"), tx.Direction, tx.Amount.String(), tx.Description, tx.BalanceAfter.String(), tx.Tag)
	}

	// Verify no zero amounts and correct year.
	for i, tx := range result.Transactions {
		if tx.Amount.IsZero() {
			t.Errorf("transaction %d has zero amount", i+1)
		}
		if tx.Date.Year() != 2025 {
			t.Errorf("transaction %d has wrong year: %d", i+1, tx.Date.Year())
		}
	}
}

func TestJago(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/Jago_gass2_History_18022026.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	p, err := GetParser("Jago")
	if err != nil {
		t.Fatalf("get parser: %v", err)
	}

	result, err := p.Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	t.Logf("Account: %s", result.AccountNo)
	t.Logf("Period: %s", result.Period)
	t.Logf("Transaction count: %d", len(result.Transactions))

	if result.AccountNo != "109263296446" {
		t.Errorf("expected account 109263296446, got %s", result.AccountNo)
	}

	if len(result.Transactions) < 50 {
		t.Errorf("expected ~60 transactions, got %d", len(result.Transactions))
	}

	// Print all transactions for debugging.
	for i, tx := range result.Transactions {
		fmt.Printf("[%d] %s | %s | %s | %s | bal=%s | tag=%s | ref=%s\n",
			i+1, tx.Date.Format("2006-01-02"), tx.Direction, tx.Amount.String(), tx.Description, tx.BalanceAfter.String(), tx.Tag, tx.Reference)
	}

	// Verify no zero amounts.
	for i, tx := range result.Transactions {
		if tx.Amount.IsZero() {
			t.Errorf("transaction %d has zero amount", i+1)
		}
		if tx.Date.IsZero() {
			t.Errorf("transaction %d has zero date", i+1)
		}
	}
}

func TestGetParserUnknown(t *testing.T) {
	_, err := GetParser("Mandiri")
	if err == nil {
		t.Error("expected error for unknown bank")
	}
}

func TestDetectTag(t *testing.T) {
	tests := []struct {
		desc     string
		txType   string
		expected TransactionTag
	}{
		{"BIF TRANSFER KE 008", "BI-FAST DB", TagBIFAST},
		{"TRSF E-BANKING CR", "", TagTransfer},
		{"QRIS Payment", "QRIS Payment", TagQRIS},
		{"OPENAI", "POS Transaction", TagPOS},
		{"BIAYA ADM", "", TagFee},
		{"Insufficient Funds Fee", "", TagFee},
		{"Interest gass2", "Interest", TagInterest},
		{"random description", "", ""},
	}

	for _, tt := range tests {
		got := DetectTag(tt.desc, tt.txType)
		if got != tt.expected {
			t.Errorf("DetectTag(%q, %q) = %q, want %q", tt.desc, tt.txType, got, tt.expected)
		}
	}
}
