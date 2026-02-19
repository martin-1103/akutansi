-- name: EnsureFiscalPeriod :exec
INSERT INTO fiscal_periods (year, month, start_date, end_date)
VALUES ($1, $2,
        make_date($1::int, $2::int, 1),
        (make_date($1::int, $2::int, 1) + interval '1 month' - interval '1 day')::date)
ON CONFLICT (year, month) DO NOTHING;

-- name: GetFiscalPeriodByYearMonth :one
SELECT * FROM fiscal_periods WHERE year = $1 AND month = $2;

-- name: GetFiscalPeriodByID :one
SELECT * FROM fiscal_periods WHERE id = $1;

-- name: ListFiscalPeriods :many
SELECT * FROM fiscal_periods ORDER BY year DESC, month DESC;

-- name: CloseFiscalPeriod :exec
UPDATE fiscal_periods
SET status = 'closed', closed_by = $2, closed_at = NOW()
WHERE id = $1 AND status = 'open';

-- name: ReopenFiscalPeriod :exec
UPDATE fiscal_periods
SET status = 'open', closed_by = NULL, closed_at = NULL
WHERE id = $1 AND status = 'closed';
