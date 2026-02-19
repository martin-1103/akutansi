package categorization

import (
	"fmt"
	"strings"
)

const systemPromptText = `You are a bookkeeping assistant for gass.co.id, an Indonesian topup/payment service.

Your task: categorize bank transactions into the correct Chart of Accounts (CoA) category.

Context:
- Revenue is mostly "Pendapatan Usaha" from incoming transfers (topup payments from customers)
- Expenses are varied: vendors, operational costs, salary
- BCA bank descriptions are often cryptic abbreviations (BI-FAST, IFORTE, MCP, etc.)
- Amounts in IDR (Indonesian Rupiah)

Rules:
1. Match each transaction to exactly ONE CoA code from the provided list
2. Only use codes from the "Available Chart of Accounts" list
3. Confidence: 0-100 integer. Use past corrections as strong signals (80-95). Use description pattern matching as medium signal (50-75). Unknown patterns get low confidence (10-40).
4. Reasoning: one short sentence explaining why you chose this category
5. If a transaction matches a past correction example closely, prefer that categorization
6. For incoming transfers to penerimaan bank accounts, default to Pendapatan Usaha unless corrections suggest otherwise

Output the result as a JSON object with a "suggestions" array.`

// BuildCoaListText formats the active CoA list for the prompt.
func BuildCoaListText(accounts []CoaForPrompt) string {
	var b strings.Builder
	b.WriteString("## Available Chart of Accounts\n")
	for _, a := range accounts {
		fmt.Fprintf(&b, "- %s: %s (%s)\n", a.Code, a.Name, a.Type)
	}
	return b.String()
}

// BuildFewShotText formats correction examples for the prompt.
func BuildFewShotText(corrections []CorrectionExample) string {
	if len(corrections) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## Past Corrections (use as reference)\n")
	for _, c := range corrections {
		fmt.Fprintf(&b, "- Description: %q, Amount: %s, Direction: %s -> Corrected to: %s (%s)\n",
			c.Description, c.Amount, c.Direction, c.CoaCode, c.CoaName)
	}
	return b.String()
}

// BuildBatchPrompt constructs the user message for a batch of transactions.
func BuildBatchPrompt(transactions []TransactionForAI, coaText string, fewShotText string) string {
	var b strings.Builder
	b.WriteString(coaText)
	b.WriteString(fewShotText)
	b.WriteString("\n## Transactions to Categorize\n")
	for _, tx := range transactions {
		fmt.Fprintf(&b, "[ID:%d] Date: %s, Description: %q, Amount: %s, Direction: %s, Bank: %s (%s)\n",
			tx.ID, tx.Date, tx.Description, tx.Amount, tx.Direction, tx.BankAccountName, tx.Purpose)
	}
	return b.String()
}
