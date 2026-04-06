package task

import (
	"errors"
	"time"
	taskdomain "example.com/taskservice/internal/domain/task"
)

func GenerateSeries(startDate time.Time, rule taskdomain.RecurrenceRule) ([]time.Time, error) {
	var dates []time.Time
	endDate := rule.EndDate
	maxCount := rule.RepeatCount

	switch rule.Type {
	case taskdomain.RecurrenceDaily:
		interval := 1
		if rule.IntervalDays != nil {
			interval = *rule.IntervalDays
		}
		cur := startDate
		for {
			if endDate != nil && cur.After(*endDate) {
				break
			}
			if maxCount != nil && len(dates) >= *maxCount {
				break
			}
			dates = append(dates, cur)
			cur = cur.AddDate(0, 0, interval)
		}

	case taskdomain.RecurrenceMonthly:
		if rule.MonthDay == nil {
			return nil, errors.New("month_day required for monthly recurrence")
		}
		day := *rule.MonthDay
		cur := startDate
		for {
			if endDate != nil && cur.After(*endDate) {
				break
			}
			if maxCount != nil && len(dates) >= *maxCount {
				break
			}
			firstOfMonth := time.Date(cur.Year(), cur.Month(), 1, cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), cur.Location())
			target := firstOfMonth.AddDate(0, 0, day-1)
			if target.Day() != day {
				target = target.AddDate(0, 1, 0)
				target = time.Date(target.Year(), target.Month(), day, target.Hour(), target.Minute(), target.Second(), target.Nanosecond(), target.Location())
			}
			if !target.Before(cur) {
				dates = append(dates, target)
			}
			cur = cur.AddDate(0, 1, 0)
		}

	case taskdomain.RecurrenceSpecificDates:
		for _, ds := range rule.SpecificDates {
			t, err := time.Parse("2006-01-02", ds)
			if err != nil {
				continue
			}
			final := time.Date(t.Year(), t.Month(), t.Day(), startDate.Hour(), startDate.Minute(), startDate.Second(), startDate.Nanosecond(), startDate.Location())
			dates = append(dates, final)
		}

	case taskdomain.RecurrenceParity:
		if rule.Parity == nil {
			return nil, errors.New("parity required for parity recurrence")
		}
		isEven := *rule.Parity == "even"
		cur := startDate
		for {
			if endDate != nil && cur.After(*endDate) {
				break
			}
			if maxCount != nil && len(dates) >= *maxCount {
				break
			}
			day := cur.Day()
			if (isEven && day%2 == 0) || (!isEven && day%2 == 1) {
				dates = append(dates, cur)
			}
			cur = cur.AddDate(0, 0, 1)
		}
	}
	return dates, nil
}