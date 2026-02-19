package categorization

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for AI categorization.
type Handler struct {
	service *Service
}

// NewHandler creates a new categorization handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// TriggerCategorization handles POST /categorization/trigger.
func (h *Handler) TriggerCategorization(c *gin.Context) {
	result, err := h.service.CategorizeBatch(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// ListSuggestions handles GET /categorization/suggestions.
func (h *Handler) ListSuggestions(c *gin.Context) {
	thresholdStr := c.Query("threshold")
	if thresholdStr != "" {
		threshold, err := strconv.Atoi(thresholdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid threshold"})
			return
		}
		suggestions, err := h.service.GetSuggestionsAboveThreshold(c.Request.Context(), threshold)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, suggestions)
		return
	}

	suggestions, err := h.service.GetSuggestions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, suggestions)
}

// AcceptSuggestion handles PATCH /categorization/suggestions/:id/accept.
func (h *Handler) AcceptSuggestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userID := c.GetInt64("userID")

	if err := h.service.AcceptSuggestion(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "suggestion accepted"})
}

// CorrectSuggestion handles PATCH /categorization/suggestions/:id/correct.
func (h *Handler) CorrectSuggestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req CorrectSuggestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("userID")
	ruleSuggestion, err := h.service.CorrectSuggestion(c.Request.Context(), id, req.CoaID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "correction saved",
		"rule_suggestion": ruleSuggestion,
	})
}

// BatchAcceptSuggestions handles POST /categorization/suggestions/batch-accept.
func (h *Handler) BatchAcceptSuggestions(c *gin.Context) {
	var req BatchApproveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64("userID")

	// If confidence threshold provided and no IDs: fetch transactions above threshold
	if req.ConfidenceThreshold != nil && len(req.IDs) == 0 {
		suggestions, err := h.service.GetSuggestionsAboveThreshold(c.Request.Context(), *req.ConfidenceThreshold)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ids := make([]int64, 0, len(suggestions))
		for _, s := range suggestions {
			ids = append(ids, s.TransactionID)
		}
		if len(ids) == 0 {
			c.JSON(http.StatusOK, gin.H{"accepted": 0})
			return
		}
		if err := h.service.BatchAcceptSuggestions(c.Request.Context(), ids, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"accepted": len(ids)})
		return
	}

	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ids or confidence_threshold required"})
		return
	}

	if err := h.service.BatchAcceptSuggestions(c.Request.Context(), req.IDs, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": len(req.IDs)})
}

// ListRuleSuggestions handles GET /categorization/rule-suggestions.
func (h *Handler) ListRuleSuggestions(c *gin.Context) {
	suggestions, err := h.service.ListRuleSuggestions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, suggestions)
}

// AcceptRuleSuggestion handles PATCH /categorization/rule-suggestions/:id/accept.
func (h *Handler) AcceptRuleSuggestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userID := c.GetInt64("userID")

	if err := h.service.AcceptRuleSuggestion(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rule suggestion accepted"})
}

// DismissRuleSuggestion handles PATCH /categorization/rule-suggestions/:id/dismiss.
func (h *Handler) DismissRuleSuggestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userID := c.GetInt64("userID")

	if err := h.service.DismissRuleSuggestion(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rule suggestion dismissed"})
}

// RegisterRoutes registers all AI categorization routes.
func RegisterRoutes(r *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	g := r.Group("/categorization")
	g.Use(authMiddleware)
	{
		g.POST("/trigger", h.TriggerCategorization)
		g.GET("/suggestions", h.ListSuggestions)
		g.PATCH("/suggestions/:id/accept", h.AcceptSuggestion)
		g.PATCH("/suggestions/:id/correct", h.CorrectSuggestion)
		g.POST("/suggestions/batch-accept", h.BatchAcceptSuggestions)
		g.GET("/rule-suggestions", h.ListRuleSuggestions)
		g.PATCH("/rule-suggestions/:id/accept", h.AcceptRuleSuggestion)
		g.PATCH("/rule-suggestions/:id/dismiss", h.DismissRuleSuggestion)
	}
}
