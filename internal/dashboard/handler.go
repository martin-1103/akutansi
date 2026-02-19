package dashboard

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// Handler provides HTTP endpoints for dashboard data.
type Handler struct {
	service *Service
}

// NewHandler creates a new dashboard handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetKPIs handles GET /dashboard/kpis
// Query params: start_date (YYYY-MM-DD), end_date (YYYY-MM-DD)
// Defaults to current month in Asia/Jakarta timezone.
func (h *Handler) GetKPIs(c *gin.Context) {
	var startDate, endDate pgtype.Date

	if s := c.Query("start_date"); s != "" {
		if err := startDate.Scan(s); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date, use YYYY-MM-DD"})
			return
		}
	}
	if e := c.Query("end_date"); e != "" {
		if err := endDate.Scan(e); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date, use YYYY-MM-DD"})
			return
		}
	}
	// Default to current month if not provided
	if !startDate.Valid || !endDate.Valid {
		startDate, endDate = defaultDateRange()
	}

	resp, err := h.service.GetKPIs(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memuat KPI"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetAuditLog handles GET /dashboard/audit-log
// Query params: limit (int, default 25), before_id (int), operation (INSERT|UPDATE|DELETE), start_date, end_date
func (h *Handler) GetAuditLog(c *gin.Context) {
	limit := int32(25)
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.ParseInt(l, 10, 32); err == nil {
			limit = int32(n)
		}
	}

	var beforeID *int64
	if b := c.Query("before_id"); b != "" {
		if n, err := strconv.ParseInt(b, 10, 64); err == nil {
			beforeID = &n
		}
	}

	var operation *string
	if op := c.Query("operation"); op != "" {
		operation = &op
	}

	var startDate, endDate pgtype.Date
	if s := c.Query("start_date"); s != "" {
		startDate.Scan(s)
	}
	if e := c.Query("end_date"); e != "" {
		endDate.Scan(e)
	}

	resp, err := h.service.GetAuditLog(c.Request.Context(), limit, beforeID, operation, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memuat audit log"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// RegisterRoutes registers dashboard endpoints under the given router group.
func RegisterRoutes(r *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	d := r.Group("/dashboard")
	d.Use(authMiddleware)
	d.GET("/kpis", h.GetKPIs)
	d.GET("/audit-log", h.GetAuditLog)
}
