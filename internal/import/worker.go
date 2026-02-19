package importpkg

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hibiken/asynq"

	db "gassbooks/internal/db/sqlc"
	"gassbooks/internal/parser"
)

// TaskParseImport is the Asynq task type for PDF parsing.
const TaskParseImport = "import:parse"

// ParseImportPayload is the Asynq task payload.
type ParseImportPayload struct {
	ImportID int64 `json:"import_id"`
}

// NewParseImportTask creates an Asynq task for parsing an import.
func NewParseImportTask(importID int64) (*asynq.Task, error) {
	payload, err := json.Marshal(ParseImportPayload{ImportID: importID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskParseImport, payload,
		asynq.MaxRetry(0),
		asynq.Timeout(2*time.Minute),
	), nil
}

// Worker handles Asynq parse tasks.
type Worker struct {
	queries   *db.Queries
	uploadDir string
}

// NewWorker creates a new import worker.
func NewWorker(queries *db.Queries, uploadDir string) *Worker {
	return &Worker{queries: queries, uploadDir: uploadDir}
}

// HandleParseTask is the Asynq handler for import:parse tasks.
func (w *Worker) HandleParseTask(ctx context.Context, t *asynq.Task) error {
	var payload ParseImportPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w: %w", err, asynq.SkipRetry)
	}

	log.Printf("[import:parse] Processing import %d", payload.ImportID)

	// Get import record.
	imp, err := w.queries.GetImportByID(ctx, payload.ImportID)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("get import: %v", err))
	}

	// Get bank account to determine bank_name.
	bankAccount, err := w.queries.GetBankAccountByID(ctx, imp.BankAccountID)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("get bank account: %v", err))
	}

	// Read file from disk.
	fileBytes, err := os.ReadFile(imp.FilePath)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("read file: %v", err))
	}

	// Get parser for this bank.
	p, err := parser.GetParser(bankAccount.BankName)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("unsupported bank: %v", err))
	}

	// Parse PDF.
	result, err := p.Parse(fileBytes)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("parse failed: %v", err))
	}

	// Marshal transactions to JSON for storage.
	jsonBytes, err := json.Marshal(result.Transactions)
	if err != nil {
		return w.failImport(ctx, payload.ImportID, fmt.Sprintf("marshal transactions: %v", err))
	}

	// Update import: status=parsed, store parsed_data.
	count := int32(len(result.Transactions))
	_, err = w.queries.UpdateImportStatus(ctx, db.UpdateImportStatusParams{
		ID:               payload.ImportID,
		Status:           string(StatusParsed),
		TransactionCount: &count,
		ParsedData:       jsonBytes,
	})
	if err != nil {
		return fmt.Errorf("update import status: %w: %w", err, asynq.SkipRetry)
	}

	log.Printf("[import:parse] Import %d parsed: %d transactions", payload.ImportID, len(result.Transactions))
	return nil
}

func (w *Worker) failImport(ctx context.Context, importID int64, errMsg string) error {
	log.Printf("[import:parse] Import %d failed: %s", importID, errMsg)
	_, updateErr := w.queries.UpdateImportStatus(ctx, db.UpdateImportStatusParams{
		ID:           importID,
		Status:       string(StatusFailed),
		ErrorMessage: &errMsg,
	})
	if updateErr != nil {
		log.Printf("[import:parse] Failed to update import %d status: %v", importID, updateErr)
	}
	return fmt.Errorf("%s: %w", errMsg, asynq.SkipRetry)
}
