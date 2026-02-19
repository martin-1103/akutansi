package importpkg

import (
	"errors"
	"crypto/rand"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
)

// Handler handles HTTP requests for imports.
type Handler struct {
	service    *Service
	asynqClient *asynq.Client
	uploadDir  string
}

// NewHandler creates a new import handler.
func NewHandler(service *Service, asynqClient *asynq.Client, uploadDir string) *Handler {
	return &Handler{service: service, asynqClient: asynqClient, uploadDir: uploadDir}
}

// Upload handles POST /api/v1/imports/upload.
func (h *Handler) Upload(c *gin.Context) {
	bankAccountIDStr := c.PostForm("bank_account_id")
	if bankAccountIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bank_account_id is required"})
		return
	}
	bankAccountID, err := strconv.ParseInt(bankAccountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bank_account_id"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	if !strings.HasSuffix(strings.ToLower(file.Filename), ".pdf") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are accepted"})
		return
	}

	const maxSize = 10 << 20 // 10MB
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file size exceeds 10MB limit"})
		return
	}

	// Generate unique filename.
	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate filename failed"})
		return
	}
	uuid := fmt.Sprintf("%x", randBytes)
	savePath := filepath.Join(h.uploadDir, uuid+".pdf")

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save file failed"})
		return
	}

	userID := c.GetInt64("userID")

	imp, err := h.service.CreateImport(c.Request.Context(), bankAccountID, userID, file.Filename, savePath, file.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create import failed"})
		return
	}

	task, err := NewParseImportTask(imp.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create task failed"})
		return
	}
	if _, err := h.asynqClient.Enqueue(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "enqueue task failed"})
		return
	}

	c.JSON(http.StatusAccepted, UploadResponse{
		ImportID: imp.ID,
		Status:   string(StatusProcessing),
	})
}

// List handles GET /api/v1/imports.
func (h *Handler) List(c *gin.Context) {
	userID := c.GetInt64("userID")
	imports, err := h.service.ListImports(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list imports failed"})
		return
	}
	c.JSON(http.StatusOK, imports)
}

// GetStatus handles GET /api/v1/imports/:id.
func (h *Handler) GetStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	imp, err := h.service.GetImport(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrImportNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "import not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "get import failed"})
		return
	}
	c.JSON(http.StatusOK, imp)
}

// Preview handles GET /api/v1/imports/:id/preview.
func (h *Handler) Preview(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	preview, err := h.service.GetPreview(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrImportNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "import not found"})
			return
		}
		if errors.Is(err, ErrInvalidStatus) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "get preview failed"})
		return
	}
	c.JSON(http.StatusOK, preview)
}

// Confirm handles POST /api/v1/imports/:id/confirm.
func (h *Handler) Confirm(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.SelectedIndices) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "selected_indices cannot be empty"})
		return
	}

	userID := c.GetInt64("userID")
	if err := h.service.ConfirmImport(c.Request.Context(), id, req.SelectedIndices, userID); err != nil {
		if errors.Is(err, ErrImportNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "import not found"})
			return
		}
		if errors.Is(err, ErrInvalidStatus) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "confirm failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "confirmed",
		"count":  len(req.SelectedIndices),
	})
}

// Retry handles POST /api/v1/imports/:id/retry.
func (h *Handler) Retry(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.RetryImport(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrImportNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "import not found"})
			return
		}
		if errors.Is(err, ErrInvalidStatus) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "retry failed"})
		return
	}

	// Re-enqueue parse task.
	task, err := NewParseImportTask(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create task failed"})
		return
	}
	if _, err := h.asynqClient.Enqueue(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "enqueue task failed"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"status": "processing",
	})
}

// ListStaging handles GET /api/v1/transactions/staging.
func (h *Handler) ListStaging(c *gin.Context) {
	var bankAccountID *int64
	if baStr := c.Query("bank_account_id"); baStr != "" {
		id, err := strconv.ParseInt(baStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bank_account_id"})
			return
		}
		bankAccountID = &id
	}

	var dateFrom, dateTo *time.Time
	if df := c.Query("date_from"); df != "" {
		t, err := time.Parse("2006-01-02", df)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date_from format, use YYYY-MM-DD"})
			return
		}
		dateFrom = &t
	}
	if dt := c.Query("date_to"); dt != "" {
		t, err := time.Parse("2006-01-02", dt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date_to format, use YYYY-MM-DD"})
			return
		}
		dateTo = &t
	}

	search := c.Query("search")

	staging, err := h.service.ListStaging(c.Request.Context(), bankAccountID, dateFrom, dateTo, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list staging failed"})
		return
	}
	c.JSON(http.StatusOK, staging)
}

// RegisterRoutes registers import and staging routes on the router group.
func RegisterRoutes(r *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	imports := r.Group("/imports")
	imports.Use(authMiddleware)
	imports.POST("/upload", h.Upload)
	imports.GET("", h.List)
	imports.GET("/:id", h.GetStatus)
	imports.GET("/:id/preview", h.Preview)
	imports.POST("/:id/confirm", h.Confirm)
	imports.POST("/:id/retry", h.Retry)

	transactions := r.Group("/transactions")
	transactions.Use(authMiddleware)
	transactions.GET("/staging", h.ListStaging)
}
