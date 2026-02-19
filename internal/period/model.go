package period

import "errors"

var ErrPeriodClosed = errors.New("fiscal period is closed")

type PeriodResponse struct {
	ID        int64   `json:"id"`
	Year      int32   `json:"year"`
	Month     int32   `json:"month"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Status    string  `json:"status"`
	ClosedBy  *int64  `json:"closed_by,omitempty"`
	ClosedAt  *string `json:"closed_at,omitempty"`
}
