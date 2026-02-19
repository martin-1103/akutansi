package report

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/sync/errgroup"

	db "gassbooks/internal/db/sqlc"
)

// Service provides report generation logic.
type Service struct {
	queries *db.Queries
}

// NewService creates a new report service.
func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

// --- Numeric helpers ---

// numericToString converts pgtype.Numeric to a decimal string (e.g. "1500000.00").
// All monetary amounts must pass through this before JSON serialization.
func numericToString(n pgtype.Numeric) string {
	if !n.Valid || n.Int == nil {
		return "0.00"
	}
	// Use big.Float for reliable decimal formatting.
	bf := new(big.Float).SetInt(n.Int)
	if n.Exp < 0 {
		divisor := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-n.Exp)), nil))
		bf.Quo(bf, divisor)
	} else if n.Exp > 0 {
		multiplier := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n.Exp)), nil))
		bf.Mul(bf, multiplier)
	}
	return bf.Text('f', 2)
}

// numericToFloat64 converts pgtype.Numeric to float64 for Excel export.
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid || n.Int == nil {
		return 0.0
	}
	f, _ := new(big.Float).SetInt(n.Int).Float64()
	if n.Exp < 0 {
		divisor := math.Pow10(-int(n.Exp))
		f /= divisor
	} else if n.Exp > 0 {
		multiplier := math.Pow10(int(n.Exp))
		f *= multiplier
	}
	return f
}

// computeComparative calculates selisih and percentage from two float64 values.
// Uses float64 since this is display-only, not storage.
func computeComparative(current, previous float64) (selisih string, percentage *float64) {
	diff := current - previous
	selisih = fmt.Sprintf("%.2f", diff)
	if previous != 0 {
		pct := (diff / previous) * 100
		percentage = &pct
	}
	return
}

// computeBalance computes the natural balance for an account given its debit/credit totals.
// For debit-normal accounts (asset, expense): balance = debit - credit
// For credit-normal accounts (liability, equity, revenue): balance = credit - debit
func computeBalance(normalBalance string, debitTotal, creditTotal pgtype.Numeric) float64 {
	d := numericToFloat64(debitTotal)
	c := numericToFloat64(creditTotal)
	if normalBalance == "debit" {
		return d - c
	}
	return c - d
}

// floatToString formats a float64 as a decimal string with 2 decimal places.
func floatToString(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

// toDate converts time.Time to pgtype.Date.
func toDate(t time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  t,
		Valid: true,
	}
}

// --- Income Statement (Laporan Laba Rugi) ---

// GetIncomeStatement returns comparative income statement for two periods.
func (s *Service) GetIncomeStatement(ctx context.Context, currentStart, currentEnd, prevStart, prevEnd time.Time) (*IncomeStatementResponse, error) {
	var currentRows, prevRows []db.GetIncomeStatementRow

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var err error
		currentRows, err = s.queries.GetIncomeStatement(gCtx, db.GetIncomeStatementParams{
			StartDate: toDate(currentStart),
			EndDate:   toDate(currentEnd),
		})
		return err
	})

	g.Go(func() error {
		var err error
		prevRows, err = s.queries.GetIncomeStatement(gCtx, db.GetIncomeStatementParams{
			StartDate: toDate(prevStart),
			EndDate:   toDate(prevEnd),
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("get income statement: %w", err)
	}

	// Index previous period by account_id for quick lookup.
	prevMap := make(map[int64]db.GetIncomeStatementRow, len(prevRows))
	for _, r := range prevRows {
		prevMap[r.AccountID] = r
	}

	// Also track accounts only in previous period.
	seenCurrent := make(map[int64]bool, len(currentRows))

	var revenue, expenses []ComparativeLine
	var totalRevCurr, totalRevPrev, totalExpCurr, totalExpPrev float64

	for _, cur := range currentRows {
		seenCurrent[cur.AccountID] = true
		prev := prevMap[cur.AccountID] // zero value if missing

		normalBal := cur.NormalBalance
		curBal := computeBalance(normalBal, cur.DebitTotal, cur.CreditTotal)
		prevBal := computeBalance(normalBal, prev.DebitTotal, prev.CreditTotal)

		selisih, pct := computeComparative(curBal, prevBal)

		line := ComparativeLine{
			AccountID:      cur.AccountID,
			Code:           cur.Code,
			Name:           cur.Name,
			Type:           cur.Type,
			ParentID:       cur.ParentID,
			Depth:          cur.Depth,
			CurrentAmount:  floatToString(curBal),
			PreviousAmount: floatToString(prevBal),
			Selisih:        selisih,
			Percentage:     pct,
		}

		if cur.Type == "revenue" {
			revenue = append(revenue, line)
			totalRevCurr += curBal
			totalRevPrev += prevBal
		} else {
			expenses = append(expenses, line)
			totalExpCurr += curBal
			totalExpPrev += prevBal
		}
	}

	// Add accounts that only exist in previous period.
	for _, prev := range prevRows {
		if seenCurrent[prev.AccountID] {
			continue
		}
		normalBal := prev.NormalBalance
		prevBal := computeBalance(normalBal, prev.DebitTotal, prev.CreditTotal)
		if prevBal == 0 {
			continue
		}
		selisih, pct := computeComparative(0, prevBal)

		line := ComparativeLine{
			AccountID:      prev.AccountID,
			Code:           prev.Code,
			Name:           prev.Name,
			Type:           prev.Type,
			ParentID:       prev.ParentID,
			Depth:          prev.Depth,
			CurrentAmount:  "0.00",
			PreviousAmount: floatToString(prevBal),
			Selisih:        selisih,
			Percentage:     pct,
		}

		if prev.Type == "revenue" {
			revenue = append(revenue, line)
			totalRevPrev += prevBal
		} else {
			expenses = append(expenses, line)
			totalExpPrev += prevBal
		}
	}

	revSelisih, revPct := computeComparative(totalRevCurr, totalRevPrev)
	expSelisih, expPct := computeComparative(totalExpCurr, totalExpPrev)

	netCurr := totalRevCurr - totalExpCurr
	netPrev := totalRevPrev - totalExpPrev
	netSelisih, netPct := computeComparative(netCurr, netPrev)

	return &IncomeStatementResponse{
		PeriodStart:  currentStart.Format("2006-01-02"),
		PeriodEnd:    currentEnd.Format("2006-01-02"),
		CompareStart: prevStart.Format("2006-01-02"),
		CompareEnd:   prevEnd.Format("2006-01-02"),
		Revenue:      revenue,
		Expenses:     expenses,
		TotalRevenue: ComparativeSummary{
			CurrentAmount:  floatToString(totalRevCurr),
			PreviousAmount: floatToString(totalRevPrev),
			Selisih:        revSelisih,
			Percentage:     revPct,
		},
		TotalExpenses: ComparativeSummary{
			CurrentAmount:  floatToString(totalExpCurr),
			PreviousAmount: floatToString(totalExpPrev),
			Selisih:        expSelisih,
			Percentage:     expPct,
		},
		NetIncome: ComparativeSummary{
			CurrentAmount:  floatToString(netCurr),
			PreviousAmount: floatToString(netPrev),
			Selisih:        netSelisih,
			Percentage:     netPct,
		},
	}, nil
}

// --- Balance Sheet (Neraca) ---

// GetBalanceSheet returns comparative balance sheet for two dates.
func (s *Service) GetBalanceSheet(ctx context.Context, asOfDate, compareDate time.Time) (*BalanceSheetResponse, error) {
	var currentRows, prevRows []db.GetBalanceSheetRow
	var currentPLRows, prevPLRows []db.GetIncomeStatementRow

	g, gCtx := errgroup.WithContext(ctx)

	// Fetch current balance sheet.
	g.Go(func() error {
		var err error
		currentRows, err = s.queries.GetBalanceSheet(gCtx, toDate(asOfDate))
		return err
	})

	// Fetch previous balance sheet.
	g.Go(func() error {
		var err error
		prevRows, err = s.queries.GetBalanceSheet(gCtx, toDate(compareDate))
		return err
	})

	// Fetch current period P&L for "Laba Periode Berjalan" (Jan 1 to as_of_date).
	fyStart := time.Date(asOfDate.Year(), 1, 1, 0, 0, 0, 0, asOfDate.Location())
	g.Go(func() error {
		var err error
		currentPLRows, err = s.queries.GetIncomeStatement(gCtx, db.GetIncomeStatementParams{
			StartDate: toDate(fyStart),
			EndDate:   toDate(asOfDate),
		})
		return err
	})

	// Fetch previous period P&L for "Laba Periode Berjalan".
	prevFYStart := time.Date(compareDate.Year(), 1, 1, 0, 0, 0, 0, compareDate.Location())
	g.Go(func() error {
		var err error
		prevPLRows, err = s.queries.GetIncomeStatement(gCtx, db.GetIncomeStatementParams{
			StartDate: toDate(prevFYStart),
			EndDate:   toDate(compareDate),
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("get balance sheet: %w", err)
	}

	// Compute net income for current and previous periods.
	currentNetIncome := computeNetIncome(currentPLRows)
	prevNetIncome := computeNetIncome(prevPLRows)

	// Index previous rows.
	prevMap := make(map[int64]db.GetBalanceSheetRow, len(prevRows))
	for _, r := range prevRows {
		prevMap[r.AccountID] = r
	}

	seenCurrent := make(map[int64]bool, len(currentRows))

	var assets, liabilities, equity []ComparativeLine
	var totalAssetsCurr, totalAssetsPrev float64
	var totalLiabCurr, totalLiabPrev float64
	var totalEqCurr, totalEqPrev float64

	for _, cur := range currentRows {
		seenCurrent[cur.AccountID] = true
		prev := prevMap[cur.AccountID]

		normalBal := cur.NormalBalance
		curBal := computeBalance(normalBal, cur.DebitTotal, cur.CreditTotal)
		prevBal := computeBalance(normalBal, prev.DebitTotal, prev.CreditTotal)

		selisih, pct := computeComparative(curBal, prevBal)

		line := ComparativeLine{
			AccountID:      cur.AccountID,
			Code:           cur.Code,
			Name:           cur.Name,
			Type:           cur.Type,
			ParentID:       cur.ParentID,
			Depth:          cur.Depth,
			CurrentAmount:  floatToString(curBal),
			PreviousAmount: floatToString(prevBal),
			Selisih:        selisih,
			Percentage:     pct,
		}

		switch cur.Type {
		case "asset":
			assets = append(assets, line)
			totalAssetsCurr += curBal
			totalAssetsPrev += prevBal
		case "liability":
			liabilities = append(liabilities, line)
			totalLiabCurr += curBal
			totalLiabPrev += prevBal
		case "equity":
			equity = append(equity, line)
			totalEqCurr += curBal
			totalEqPrev += prevBal
		}
	}

	// Add accounts only in previous period.
	for _, prev := range prevRows {
		if seenCurrent[prev.AccountID] {
			continue
		}
		normalBal := prev.NormalBalance
		prevBal := computeBalance(normalBal, prev.DebitTotal, prev.CreditTotal)
		if prevBal == 0 {
			continue
		}
		selisih, pct := computeComparative(0, prevBal)

		line := ComparativeLine{
			AccountID:      prev.AccountID,
			Code:           prev.Code,
			Name:           prev.Name,
			Type:           prev.Type,
			ParentID:       prev.ParentID,
			Depth:          prev.Depth,
			CurrentAmount:  "0.00",
			PreviousAmount: floatToString(prevBal),
			Selisih:        selisih,
			Percentage:     pct,
		}

		switch prev.Type {
		case "asset":
			assets = append(assets, line)
			totalAssetsPrev += prevBal
		case "liability":
			liabilities = append(liabilities, line)
			totalLiabPrev += prevBal
		case "equity":
			equity = append(equity, line)
			totalEqPrev += prevBal
		}
	}

	// Add "Laba Periode Berjalan" synthetic equity line.
	niSelisih, niPct := computeComparative(currentNetIncome, prevNetIncome)
	equity = append(equity, ComparativeLine{
		AccountID:      0, // synthetic
		Code:           "",
		Name:           "Laba Periode Berjalan",
		Type:           "equity",
		ParentID:       nil,
		Depth:          2,
		CurrentAmount:  floatToString(currentNetIncome),
		PreviousAmount: floatToString(prevNetIncome),
		Selisih:        niSelisih,
		Percentage:     niPct,
	})
	totalEqCurr += currentNetIncome
	totalEqPrev += prevNetIncome

	assetSelisih, assetPct := computeComparative(totalAssetsCurr, totalAssetsPrev)
	liabSelisih, liabPct := computeComparative(totalLiabCurr, totalLiabPrev)
	eqSelisih, eqPct := computeComparative(totalEqCurr, totalEqPrev)

	// Check: total_assets == total_liabilities + total_equity (with tolerance for float rounding).
	liabPlusEq := totalLiabCurr + totalEqCurr
	isBalanced := math.Abs(totalAssetsCurr-liabPlusEq) < 0.01

	return &BalanceSheetResponse{
		AsOfDate:    asOfDate.Format("2006-01-02"),
		CompareDate: compareDate.Format("2006-01-02"),
		Assets:      assets,
		Liabilities: liabilities,
		Equity:      equity,
		TotalAssets: ComparativeSummary{
			CurrentAmount:  floatToString(totalAssetsCurr),
			PreviousAmount: floatToString(totalAssetsPrev),
			Selisih:        assetSelisih,
			Percentage:     assetPct,
		},
		TotalLiabilities: ComparativeSummary{
			CurrentAmount:  floatToString(totalLiabCurr),
			PreviousAmount: floatToString(totalLiabPrev),
			Selisih:        liabSelisih,
			Percentage:     liabPct,
		},
		TotalEquity: ComparativeSummary{
			CurrentAmount:  floatToString(totalEqCurr),
			PreviousAmount: floatToString(totalEqPrev),
			Selisih:        eqSelisih,
			Percentage:     eqPct,
		},
		IsBalanced: isBalanced,
	}, nil
}

// computeNetIncome sums revenue - expenses from income statement rows.
func computeNetIncome(rows []db.GetIncomeStatementRow) float64 {
	var totalRev, totalExp float64
	for _, r := range rows {
		bal := computeBalance(r.NormalBalance, r.DebitTotal, r.CreditTotal)
		if r.Type == "revenue" {
			totalRev += bal
		} else {
			totalExp += bal
		}
	}
	return totalRev - totalExp
}

// --- Trial Balance (Neraca Saldo) ---

// GetTrialBalance returns trial balance for a date range.
func (s *Service) GetTrialBalance(ctx context.Context, start, end time.Time) (*TrialBalanceResponse, error) {
	rows, err := s.queries.GetTrialBalance(ctx, db.GetTrialBalanceParams{
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("get trial balance: %w", err)
	}

	lines := make([]TrialBalanceLine, 0, len(rows))
	var grandDebit, grandCredit float64

	for _, r := range rows {
		d := numericToFloat64(r.TotalDebit)
		c := numericToFloat64(r.TotalCredit)

		lines = append(lines, TrialBalanceLine{
			AccountID:     r.AccountID,
			Code:          r.Code,
			Name:          r.Name,
			Type:          r.Type,
			NormalBalance: r.NormalBalance,
			ParentID:      r.ParentID,
			Depth:         r.Depth,
			TotalDebit:    floatToString(d),
			TotalCredit:   floatToString(c),
		})

		grandDebit += d
		grandCredit += c
	}

	return &TrialBalanceResponse{
		PeriodStart: start.Format("2006-01-02"),
		PeriodEnd:   end.Format("2006-01-02"),
		Lines:       lines,
		TotalDebit:  floatToString(grandDebit),
		TotalCredit: floatToString(grandCredit),
		IsBalanced:  math.Abs(grandDebit-grandCredit) < 0.01,
	}, nil
}

// --- Cash Flow Direct ---

// classifyByAccountCode provides default cash flow classification based on CoA code prefixes.
func classifyByAccountCode(code string) string {
	switch {
	case strings.HasPrefix(code, "10"):
		return "operating"
	case strings.HasPrefix(code, "11"):
		return "investing"
	case strings.HasPrefix(code, "20"):
		return "operating"
	case strings.HasPrefix(code, "21"):
		return "financing"
	case strings.HasPrefix(code, "30"):
		return "financing"
	default:
		return "operating"
	}
}

// GetCashFlowDirect returns direct method cash flow statement.
func (s *Service) GetCashFlowDirect(ctx context.Context, start, end, prevStart, prevEnd time.Time) (*CashFlowResponse, error) {
	rows, err := s.queries.GetCashFlowDirect(ctx, db.GetCashFlowDirectParams{
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("get cash flow direct: %w", err)
	}

	// Group by category, applying default classification where SQL returned 'operating' as COALESCE default.
	categoryMap := map[string]*CashFlowCategory{
		"operating":  {Category: "operating"},
		"investing":  {Category: "investing"},
		"financing":  {Category: "financing"},
	}

	for _, r := range rows {
		cat := r.CashFlowCategory
		// If the SQL defaulted to 'operating' (no override), re-classify by code.
		if cat == "operating" {
			cat = classifyByAccountCode(r.Code)
		}

		d := numericToFloat64(r.DebitTotal)
		c := numericToFloat64(r.CreditTotal)
		// Net cash effect from counterparty perspective:
		// When cash account is debited (cash in), the counterparty is credited -> credit_total.
		// When cash account is credited (cash out), the counterparty is debited -> debit_total.
		// So cash effect = credit - debit of the counterparty.
		amount := c - d

		bucket, ok := categoryMap[cat]
		if !ok {
			bucket = categoryMap["operating"]
		}
		bucket.Lines = append(bucket.Lines, CashFlowLine{
			AccountID: r.AccountID,
			Code:      r.Code,
			Name:      r.Name,
			Amount:    floatToString(amount),
		})
	}

	// Build categories in standard order, compute subtotals.
	var categories []CashFlowCategory
	var netCash float64
	for _, catName := range []string{"operating", "investing", "financing"} {
		bucket := categoryMap[catName]
		var subtotal float64
		for _, l := range bucket.Lines {
			var f float64
			fmt.Sscanf(l.Amount, "%f", &f)
			subtotal += f
		}
		bucket.Subtotal = floatToString(subtotal)
		netCash += subtotal
		categories = append(categories, *bucket)
	}

	// Compute begin/end cash balance from the balance sheet query.
	beginBal, endBal := s.computeCashBalances(ctx, start, end)

	return &CashFlowResponse{
		PeriodStart:  start.Format("2006-01-02"),
		PeriodEnd:    end.Format("2006-01-02"),
		CompareStart: prevStart.Format("2006-01-02"),
		CompareEnd:   prevEnd.Format("2006-01-02"),
		Method:       "direct",
		Categories:   categories,
		NetCashChange: ComparativeSummary{
			CurrentAmount:  floatToString(netCash),
			PreviousAmount: "0.00", // For simplicity; full comparative would need a second direct query.
			Selisih:        floatToString(netCash),
			Percentage:     nil,
		},
		BeginBalance: floatToString(beginBal),
		EndBalance:   floatToString(endBal),
	}, nil
}

// computeCashBalances fetches total cash account balances at start and end of period.
func (s *Service) computeCashBalances(ctx context.Context, start, end time.Time) (beginBal, endBal float64) {
	// begin balance = cumulative balance of cash accounts (code prefix '10') as of day before start
	dayBefore := start.AddDate(0, 0, -1)

	bsBegin, err := s.queries.GetBalanceSheet(ctx, toDate(dayBefore))
	if err == nil {
		for _, r := range bsBegin {
			if strings.HasPrefix(r.Code, "10") {
				beginBal += computeBalance(r.NormalBalance, r.DebitTotal, r.CreditTotal)
			}
		}
	}

	bsEnd, err := s.queries.GetBalanceSheet(ctx, toDate(end))
	if err == nil {
		for _, r := range bsEnd {
			if strings.HasPrefix(r.Code, "10") {
				endBal += computeBalance(r.NormalBalance, r.DebitTotal, r.CreditTotal)
			}
		}
	}

	return
}

// --- Cash Flow Indirect ---

// GetCashFlowIndirect returns indirect method cash flow statement.
// Executes in 4 sequential steps:
// Step 1: Get net income
// Step 2: Get working capital changes
// Step 3: Build operating section
// Step 4: Get investing and financing from direct method
func (s *Service) GetCashFlowIndirect(ctx context.Context, start, end, prevStart, prevEnd time.Time) (*CashFlowResponse, error) {
	// Step 1: Get net income from income statement query.
	plRows, err := s.queries.GetIncomeStatement(ctx, db.GetIncomeStatementParams{
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("cash flow indirect step 1 (net income): %w", err)
	}
	netIncome := computeNetIncome(plRows)

	// Step 2: Get working capital changes.
	wcRows, err := s.queries.GetWorkingCapitalChanges(ctx, db.GetWorkingCapitalChangesParams{
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("cash flow indirect step 2 (working capital): %w", err)
	}

	// Step 3: Build operating section.
	operatingLines := []CashFlowLine{
		{
			AccountID: 0,
			Code:      "",
			Name:      "Laba Bersih",
			Amount:    floatToString(netIncome),
		},
	}

	var wcTotal float64
	for _, wc := range wcRows {
		balStart := numericToFloat64(wc.BalanceStart)
		balEnd := numericToFloat64(wc.BalanceEnd)
		change := balEnd - balStart

		// Sign convention:
		// For asset accounts: positive change = cash USED (subtract) -> multiply by -1
		// For liability accounts: positive change = cash PRESERVED (add) -> multiply by +1
		var cashEffect float64
		if wc.Type == "asset" {
			cashEffect = -change
		} else {
			cashEffect = change
		}

		if cashEffect == 0 {
			continue
		}

		operatingLines = append(operatingLines, CashFlowLine{
			AccountID: wc.AccountID,
			Code:      wc.Code,
			Name:      wc.Name,
			Amount:    floatToString(cashEffect),
		})
		wcTotal += cashEffect
	}

	operatingSubtotal := netIncome + wcTotal

	// Step 4: Get investing and financing from direct method.
	directRows, err := s.queries.GetCashFlowDirect(ctx, db.GetCashFlowDirectParams{
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("cash flow indirect step 4 (investing/financing): %w", err)
	}

	investingCat := CashFlowCategory{Category: "investing"}
	financingCat := CashFlowCategory{Category: "financing"}
	var investingTotal, financingTotal float64

	for _, r := range directRows {
		cat := r.CashFlowCategory
		if cat == "operating" {
			cat = classifyByAccountCode(r.Code)
		}

		d := numericToFloat64(r.DebitTotal)
		c := numericToFloat64(r.CreditTotal)
		amount := c - d

		switch cat {
		case "investing":
			investingCat.Lines = append(investingCat.Lines, CashFlowLine{
				AccountID: r.AccountID,
				Code:      r.Code,
				Name:      r.Name,
				Amount:    floatToString(amount),
			})
			investingTotal += amount
		case "financing":
			financingCat.Lines = append(financingCat.Lines, CashFlowLine{
				AccountID: r.AccountID,
				Code:      r.Code,
				Name:      r.Name,
				Amount:    floatToString(amount),
			})
			financingTotal += amount
		}
	}
	investingCat.Subtotal = floatToString(investingTotal)
	financingCat.Subtotal = floatToString(financingTotal)

	netCash := operatingSubtotal + investingTotal + financingTotal

	categories := []CashFlowCategory{
		{
			Category: "operating",
			Lines:    operatingLines,
			Subtotal: floatToString(operatingSubtotal),
		},
		investingCat,
		financingCat,
	}

	beginBal, endBal := s.computeCashBalances(ctx, start, end)

	return &CashFlowResponse{
		PeriodStart:  start.Format("2006-01-02"),
		PeriodEnd:    end.Format("2006-01-02"),
		CompareStart: prevStart.Format("2006-01-02"),
		CompareEnd:   prevEnd.Format("2006-01-02"),
		Method:       "indirect",
		Categories:   categories,
		NetCashChange: ComparativeSummary{
			CurrentAmount:  floatToString(netCash),
			PreviousAmount: "0.00",
			Selisih:        floatToString(netCash),
			Percentage:     nil,
		},
		BeginBalance: floatToString(beginBal),
		EndBalance:   floatToString(endBal),
	}, nil
}

// --- Drill-Down ---

// GetDrillDown returns journal entries that compose a specific account balance.
func (s *Service) GetDrillDown(ctx context.Context, accountID int64, start, end time.Time) (*DrillDownResponse, error) {
	// Fetch account info.
	account, err := s.queries.GetAccountByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Fetch journal entries.
	rows, err := s.queries.GetJournalEntriesForAccount(ctx, db.GetJournalEntriesForAccountParams{
		AccountID: accountID,
		StartDate: toDate(start),
		EndDate:   toDate(end),
	})
	if err != nil {
		return nil, fmt.Errorf("get drill down entries: %w", err)
	}

	entries := make([]DrillDownEntry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, DrillDownEntry{
			ID:               r.ID,
			EntryNumber:      r.EntryNumber,
			EntryDate:        r.EntryDate.Time.Format("2006-01-02"),
			EntryDescription: r.EntryDescription,
			Source:           r.Source,
			Amount:           numericToString(r.Amount),
			Side:             r.Side,
			LineDescription:  r.LineDescription,
		})
	}

	return &DrillDownResponse{
		AccountID:   account.ID,
		AccountCode: account.Code,
		AccountName: account.Name,
		PeriodStart: start.Format("2006-01-02"),
		PeriodEnd:   end.Format("2006-01-02"),
		Entries:     entries,
	}, nil
}
