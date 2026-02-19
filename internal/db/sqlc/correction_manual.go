// Manual query functions for pg_trgm similarity-based queries.
// These use the similarity() function which sqlc cannot parse,
// so they are written by hand instead of generated.
package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const findSimilarCorrections = `
SELECT
    c.id,
    c.original_description,
    c.amount::text AS amount,
    c.direction,
    c.corrected_coa_id,
    a.code AS corrected_coa_code,
    a.name AS corrected_coa_name,
    similarity(c.original_description, $1) AS text_sim
FROM ai_corrections c
JOIN accounts a ON a.id = c.corrected_coa_id
WHERE c.bank_account_id = $2
  AND c.direction = $3
  AND c.amount BETWEEN $4 * 0.5 AND $4 * 2.0
  AND similarity(c.original_description, $1) > 0.3
ORDER BY text_sim DESC
LIMIT 5
`

// FindSimilarCorrectionsRow holds the result of FindSimilarCorrections.
type FindSimilarCorrectionsRow struct {
	ID                  int64   `json:"id"`
	OriginalDescription string  `json:"original_description"`
	Amount              string  `json:"amount"`
	Direction           string  `json:"direction"`
	CorrectedCoaID      int64   `json:"corrected_coa_id"`
	CorrectedCoaCode   string  `json:"corrected_coa_code"`
	CorrectedCoaName   string  `json:"corrected_coa_name"`
	TextSim            float64 `json:"text_sim"`
}

// FindSimilarCorrectionsParams holds the parameters for FindSimilarCorrections.
type FindSimilarCorrectionsParams struct {
	Description   string         `json:"description"`
	BankAccountID int64          `json:"bank_account_id"`
	Direction     string         `json:"direction"`
	Amount        pgtype.Numeric `json:"amount"`
}

// FindSimilarCorrections retrieves corrections similar to the given transaction
// using multi-signal matching: same bank + direction + amount range + text similarity.
func (q *Queries) FindSimilarCorrections(ctx context.Context, arg FindSimilarCorrectionsParams) ([]FindSimilarCorrectionsRow, error) {
	rows, err := q.db.Query(ctx, findSimilarCorrections,
		arg.Description,
		arg.BankAccountID,
		arg.Direction,
		arg.Amount,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []FindSimilarCorrectionsRow
	for rows.Next() {
		var i FindSimilarCorrectionsRow
		if err := rows.Scan(
			&i.ID,
			&i.OriginalDescription,
			&i.Amount,
			&i.Direction,
			&i.CorrectedCoaID,
			&i.CorrectedCoaCode,
			&i.CorrectedCoaName,
			&i.TextSim,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const countSimilarCorrections = `
SELECT COUNT(*) AS correction_count
FROM ai_corrections
WHERE bank_account_id = $1
  AND direction = $2
  AND corrected_coa_id = $3
  AND similarity(original_description, $4) > 0.3
`

// CountSimilarCorrectionsParams holds the parameters for CountSimilarCorrections.
type CountSimilarCorrectionsParams struct {
	BankAccountID  int64  `json:"bank_account_id"`
	Direction      string `json:"direction"`
	CorrectedCoaID int64  `json:"corrected_coa_id"`
	Description    string `json:"description"`
}

// CountSimilarCorrections counts corrections with same bank + direction + target CoA + similar description.
// Used for rule suggestion threshold detection.
func (q *Queries) CountSimilarCorrections(ctx context.Context, arg CountSimilarCorrectionsParams) (int64, error) {
	row := q.db.QueryRow(ctx, countSimilarCorrections,
		arg.BankAccountID,
		arg.Direction,
		arg.CorrectedCoaID,
		arg.Description,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}
