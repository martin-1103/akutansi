package report

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const dateFormat = "2006-01-02"

// Handler provides HTTP handlers for report endpoints.
type Handler struct {
	service *Service
}

// NewHandler creates a new report handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers report endpoints on the router group.
func RegisterRoutes(r *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	reports := r.Group("/reports")
	reports.Use(authMiddleware)
	reports.GET("/laba-rugi", h.GetLabaRugi)
	reports.GET("/neraca", h.GetNeraca)
	reports.GET("/arus-kas", h.GetArusKas)
	reports.GET("/trial-balance", h.GetTrialBalance)
	reports.GET("/drill-down", h.GetDrillDown)
	reports.GET("/laba-rugi/export", h.ExportLabaRugi)
	reports.GET("/neraca/export", h.ExportNeraca)
	reports.GET("/arus-kas/export", h.ExportArusKas)
	reports.GET("/trial-balance/export", h.ExportTrialBalance)
}

// --- Date parsing helpers ---

// parseDate parses a date string in ISO format (2006-01-02).
func parseDate(s string) (time.Time, error) {
	return time.Parse(dateFormat, s)
}

// parseDateRequired parses a required date query parameter.
func parseDateRequired(c *gin.Context, param string) (time.Time, bool) {
	raw := c.Query(param)
	if raw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s is required", param)})
		return time.Time{}, false
	}
	t, err := parseDate(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid %s format, expected YYYY-MM-DD", param)})
		return time.Time{}, false
	}
	return t, true
}

// parseDateOptional parses an optional date query parameter, returning the fallback if not provided.
func parseDateOptional(c *gin.Context, param string, fallback time.Time) (time.Time, bool) {
	raw := c.Query(param)
	if raw == "" {
		return fallback, true
	}
	t, err := parseDate(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid %s format, expected YYYY-MM-DD", param)})
		return time.Time{}, false
	}
	return t, true
}

// defaultCompareDates computes default comparison period by shifting back by the same duration.
func defaultCompareDates(start, end time.Time) (time.Time, time.Time) {
	duration := end.Sub(start)
	prevEnd := start.AddDate(0, 0, -1)
	prevStart := prevEnd.Add(-duration)
	return prevStart, prevEnd
}

// --- Report Handlers ---

// GetLabaRugi returns the income statement (Laporan Laba Rugi).
func (h *Handler) GetLabaRugi(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	defPrevStart, defPrevEnd := defaultCompareDates(startDate, endDate)
	compareStart, ok := parseDateOptional(c, "compare_start", defPrevStart)
	if !ok {
		return
	}
	compareEnd, ok := parseDateOptional(c, "compare_end", defPrevEnd)
	if !ok {
		return
	}

	report, err := h.service.GetIncomeStatement(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate income statement"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetNeraca returns the balance sheet (Neraca).
func (h *Handler) GetNeraca(c *gin.Context) {
	asOfDate, ok := parseDateRequired(c, "as_of_date")
	if !ok {
		return
	}

	// Default compare: one month prior.
	defCompare := asOfDate.AddDate(0, -1, 0)
	compareDate, ok := parseDateOptional(c, "compare_as_of", defCompare)
	if !ok {
		return
	}

	report, err := h.service.GetBalanceSheet(c.Request.Context(), asOfDate, compareDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate balance sheet"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetArusKas returns the cash flow statement (Laporan Arus Kas).
func (h *Handler) GetArusKas(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	defPrevStart, defPrevEnd := defaultCompareDates(startDate, endDate)
	compareStart, ok := parseDateOptional(c, "compare_start", defPrevStart)
	if !ok {
		return
	}
	compareEnd, ok := parseDateOptional(c, "compare_end", defPrevEnd)
	if !ok {
		return
	}

	method := c.DefaultQuery("method", "direct")

	var report *CashFlowResponse
	var err error
	if method == "indirect" {
		report, err = h.service.GetCashFlowIndirect(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	} else {
		report, err = h.service.GetCashFlowDirect(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate cash flow statement"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetTrialBalance returns the trial balance (Neraca Saldo).
func (h *Handler) GetTrialBalance(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	report, err := h.service.GetTrialBalance(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate trial balance"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetDrillDown returns journal entries composing a specific account balance.
func (h *Handler) GetDrillDown(c *gin.Context) {
	accountIDStr := c.Query("account_id")
	if accountIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "account_id is required"})
		return
	}
	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}

	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	report, err := h.service.GetDrillDown(c.Request.Context(), accountID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get drill-down data"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// --- Excel Export Handlers ---

// ExportLabaRugi exports income statement to Excel.
func (h *Handler) ExportLabaRugi(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	defPrevStart, defPrevEnd := defaultCompareDates(startDate, endDate)
	compareStart, ok := parseDateOptional(c, "compare_start", defPrevStart)
	if !ok {
		return
	}
	compareEnd, ok := parseDateOptional(c, "compare_end", defPrevEnd)
	if !ok {
		return
	}

	report, err := h.service.GetIncomeStatement(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate income statement"})
		return
	}

	f, err := ExportIncomeStatementToExcel(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate Excel file"})
		return
	}
	defer f.Close()

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-laba-rugi-%s.xlsx", endDate.Format(dateFormat)))
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write Excel file"})
	}
}

// ExportNeraca exports balance sheet to Excel.
func (h *Handler) ExportNeraca(c *gin.Context) {
	asOfDate, ok := parseDateRequired(c, "as_of_date")
	if !ok {
		return
	}

	defCompare := asOfDate.AddDate(0, -1, 0)
	compareDate, ok := parseDateOptional(c, "compare_as_of", defCompare)
	if !ok {
		return
	}

	report, err := h.service.GetBalanceSheet(c.Request.Context(), asOfDate, compareDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate balance sheet"})
		return
	}

	f, err := ExportBalanceSheetToExcel(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate Excel file"})
		return
	}
	defer f.Close()

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-neraca-%s.xlsx", asOfDate.Format(dateFormat)))
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write Excel file"})
	}
}

// ExportArusKas exports cash flow statement to Excel.
func (h *Handler) ExportArusKas(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	defPrevStart, defPrevEnd := defaultCompareDates(startDate, endDate)
	compareStart, ok := parseDateOptional(c, "compare_start", defPrevStart)
	if !ok {
		return
	}
	compareEnd, ok := parseDateOptional(c, "compare_end", defPrevEnd)
	if !ok {
		return
	}

	method := c.DefaultQuery("method", "direct")

	var report *CashFlowResponse
	var err error
	if method == "indirect" {
		report, err = h.service.GetCashFlowIndirect(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	} else {
		report, err = h.service.GetCashFlowDirect(c.Request.Context(), startDate, endDate, compareStart, compareEnd)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate cash flow statement"})
		return
	}

	f, err := ExportCashFlowToExcel(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate Excel file"})
		return
	}
	defer f.Close()

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-arus-kas-%s.xlsx", endDate.Format(dateFormat)))
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write Excel file"})
	}
}

// ExportTrialBalance exports trial balance to Excel.
func (h *Handler) ExportTrialBalance(c *gin.Context) {
	startDate, ok := parseDateRequired(c, "start_date")
	if !ok {
		return
	}
	endDate, ok := parseDateRequired(c, "end_date")
	if !ok {
		return
	}

	report, err := h.service.GetTrialBalance(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate trial balance"})
		return
	}

	f, err := ExportTrialBalanceToExcel(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate Excel file"})
		return
	}
	defer f.Close()

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-neraca-saldo-%s.xlsx", endDate.Format(dateFormat)))
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write Excel file"})
	}
}
