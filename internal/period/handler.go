package period

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	periods, err := h.service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, periods)
}

func (h *Handler) Close(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID := c.GetInt64("userID")
	if err := h.service.Close(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "period closed"})
}

func (h *Handler) Reopen(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.Reopen(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "period reopened"})
}

func (h *Handler) GetCloseChecklist(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	checklist, err := h.service.GetCloseChecklist(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrPeriodNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, checklist)
}

func (h *Handler) ClosePeriodHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID := c.GetInt64("userID")
	if err := h.service.ClosePeriod(c.Request.Context(), id, userID); err != nil {
		switch {
		case errors.Is(err, ErrPeriodClosed):
			c.JSON(http.StatusConflict, gin.H{"error": "Periode sudah ditutup"})
		case errors.Is(err, ErrPeriodNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, ErrNoRetainedEarnings):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Akun Laba Ditahan (302) tidak ditemukan"})
		case errors.Is(err, ErrUnbalancedClosing):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Jurnal penutup tidak seimbang"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Periode berhasil ditutup"})
}

func (h *Handler) ReopenPeriodHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID := c.GetInt64("userID")
	if err := h.service.ReopenPeriod(c.Request.Context(), id, userID); err != nil {
		switch {
		case errors.Is(err, ErrPeriodOpen):
			c.JSON(http.StatusConflict, gin.H{"error": "Periode sudah dalam keadaan terbuka"})
		case errors.Is(err, ErrPeriodNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Periode berhasil dibuka kembali"})
}

func RegisterRoutes(r *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	p := r.Group("/periods")
	p.Use(authMiddleware)
	p.GET("", h.List)
	p.PATCH("/:id/close", h.Close)
	p.PATCH("/:id/reopen", h.Reopen)
	// Phase 5 period close endpoints (with closing entry generation)
	p.GET("/:id/checklist", h.GetCloseChecklist)
	p.POST("/:id/close", h.ClosePeriodHandler)
	p.POST("/:id/reopen", h.ReopenPeriodHandler)
}
