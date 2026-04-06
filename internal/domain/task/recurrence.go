package task

import "time"

type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceParity        RecurrenceType = "parity"
)

type RecurrenceRule struct {
	ID            int64            `json:"id"`
	Type          RecurrenceType   `json:"type"`
	IntervalDays  *int             `json:"interval_days,omitempty"`   
	MonthDay      *int             `json:"month_day,omitempty"`       
	SpecificDates []string         `json:"specific_dates,omitempty"`  
	Parity        *string          `json:"parity,omitempty"`          
	EndDate       *time.Time       `json:"end_date,omitempty"`
	RepeatCount   *int             `json:"repeat_count,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
}