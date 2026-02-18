package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	db "gassbooks/internal/db/sqlc"
)

// AuditLogger returns Gin middleware that logs write operations to audit_log.
// It captures the request body for POST/PUT/PATCH/DELETE and writes an audit
// record after the handler completes successfully (2xx status).
func AuditLogger(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		// Only audit write operations
		if method == "GET" || method == "OPTIONS" || method == "HEAD" {
			c.Next()
			return
		}

		// Capture request body for audit log
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// Process the request
		c.Next()

		// Only log if the response was successful (2xx)
		status := c.Writer.Status()
		if status < 200 || status >= 300 {
			return
		}

		// Determine table name from URL path
		tableName := inferTableName(c.Request.URL.Path)
		if tableName == "" {
			return
		}

		// Map HTTP method to SQL operation
		operation := methodToOperation(method)

		// Get user ID from context (set by auth middleware)
		userID := c.GetInt64("userID")

		// Build changed_data JSONB
		var changedData json.RawMessage
		if len(bodyBytes) > 0 {
			changedData = bodyBytes
		}

		// Fire-and-forget audit log with background context to avoid cancelled context
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
				TableName:   tableName,
				Operation:   operation,
				UserID:      &userID,
				ChangedData: changedData,
			})
		}()
	}
}

func inferTableName(path string) string {
	// Strip /api/v1/ prefix
	path = strings.TrimPrefix(path, "/api/v1/")
	// Get first segment
	parts := strings.SplitN(path, "/", 2)
	if len(parts) == 0 {
		return ""
	}
	segment := parts[0]
	switch segment {
	case "coa":
		return "accounts"
	case "bank-accounts":
		return "bank_accounts"
	case "auth":
		return "users"
	default:
		return segment
	}
}

func methodToOperation(method string) string {
	switch method {
	case "POST":
		return "INSERT"
	case "PUT", "PATCH":
		return "UPDATE"
	case "DELETE":
		return "DELETE"
	default:
		return method
	}
}
