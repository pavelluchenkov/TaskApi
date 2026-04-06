package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	CreateTask(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	CreateParentTask(ctx context.Context, task *taskdomain.Task, ruleID int64) (*taskdomain.Task, error)
	CreateRecurrenceRule(ctx context.Context, rule *taskdomain.RecurrenceRule) (int64, error)
	GetRecurrenceRuleByID(ctx context.Context, id int64) (*taskdomain.RecurrenceRule, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) ([]taskdomain.Task, error) // теперь возвращает массив
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt time.Time
	Recurrence  *taskdomain.RecurrenceRule // опционально
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt time.Time
}
