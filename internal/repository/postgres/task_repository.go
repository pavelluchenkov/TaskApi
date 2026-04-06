package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
func (r *Repository) CreateTask(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.ScheduledAt,
		task.ParentID, nil, // recurrence_rule_id пока nil, для дочерних
		task.CreatedAt, task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}
	return created, nil
}
func (r *Repository) CreateRecurrenceRule(ctx context.Context, rule *taskdomain.RecurrenceRule) (int64, error) {
	const query = `
		INSERT INTO recurrence_rules (type, interval_days, month_day, specific_dates, parity, end_date, repeat_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`
	var id int64
	err := r.pool.QueryRow(ctx, query,
		rule.Type, rule.IntervalDays, rule.MonthDay, rule.SpecificDates, rule.Parity,
		rule.EndDate, rule.RepeatCount, rule.CreatedAt,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
func (r *Repository) GetRecurrenceRuleByID(ctx context.Context, id int64) (*taskdomain.RecurrenceRule, error) {
	const query = `
		SELECT id, type, interval_days, month_day, specific_dates, parity, end_date, repeat_count, created_at
		FROM recurrence_rules
		WHERE id = $1
	`
	var rule taskdomain.RecurrenceRule
	var intervalDays, monthDay sql.NullInt64
	var specificDates []string
	var parity sql.NullString
	var endDate sql.NullTime
	var repeatCount sql.NullInt64

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&rule.ID, &rule.Type, &intervalDays, &monthDay, &specificDates, &parity, &endDate, &repeatCount, &rule.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	if intervalDays.Valid {
		val := int(intervalDays.Int64)
		rule.IntervalDays = &val
	}
	if monthDay.Valid {
		val := int(monthDay.Int64)
		rule.MonthDay = &val
	}
	if parity.Valid {
		rule.Parity = &parity.String
	}
	if endDate.Valid {
		rule.EndDate = &endDate.Time
	}
	if repeatCount.Valid {
		val := int(repeatCount.Int64)
		rule.RepeatCount = &val
	}
	rule.SpecificDates = specificDates
	return &rule, nil
}

func (r *Repository) CreateParentTask(ctx context.Context, task *taskdomain.Task, ruleID int64) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.ScheduledAt,
		task.ParentID, ruleID, task.CreatedAt, task.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			scheduled_at = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.ScheduledAt, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, parent_id, recurrence_rule_id, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task     taskdomain.Task
		status   string
		parentID sql.NullInt64
		ruleID   sql.NullInt64
	)
	err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduledAt,
		&parentID,
		&ruleID,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	task.Status = taskdomain.Status(status)
	if parentID.Valid {
		task.ParentID = &parentID.Int64
	}
	return &task, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

