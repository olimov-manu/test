package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"awesomeProject2/internal/domain"
)

type TaskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, t *domain.Task) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tasks (title, description, status, priority, assignee_id, team_id, created_by, due_date)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Title, t.Description, t.Status, t.Priority, t.AssigneeID, t.TeamID, t.CreatedBy, t.DueDate,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	t.ID = uint64(id)
	return nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id uint64) (*domain.Task, error) {
	var t domain.Task
	if err := r.db.GetContext(ctx, &t, `SELECT * FROM tasks WHERE id = ?`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *TaskRepository) Update(ctx context.Context, t *domain.Task) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET title=?, description=?, status=?, priority=?, assignee_id=?, due_date=? WHERE id=?`,
		t.Title, t.Description, t.Status, t.Priority, t.AssigneeID, t.DueDate, t.ID,
	)
	return err
}

func (r *TaskRepository) List(ctx context.Context, f domain.TaskFilter) (*domain.PaginatedResult[domain.Task], error) {
	var conditions []string
	var args []interface{}

	if f.TeamID != nil {
		conditions = append(conditions, "team_id = ?")
		args = append(args, *f.TeamID)
	}
	if f.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, string(*f.Status))
	}
	if f.AssigneeID != nil {
		conditions = append(conditions, "assignee_id = ?")
		args = append(args, *f.AssigneeID)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tasks %s", where)
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, err
	}

	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	offset := (f.Page - 1) * f.PageSize
	totalPages := int((total + int64(f.PageSize) - 1) / int64(f.PageSize))

	dataQuery := fmt.Sprintf("SELECT * FROM tasks %s ORDER BY created_at DESC LIMIT ? OFFSET ?", where)
	args = append(args, f.PageSize, offset)

	var tasks []domain.Task
	if err := r.db.SelectContext(ctx, &tasks, dataQuery, args...); err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	return &domain.PaginatedResult[domain.Task]{
		Data:       tasks,
		Total:      total,
		Page:       f.Page,
		PageSize:   f.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *TaskRepository) AddHistory(ctx context.Context, h *domain.TaskHistory) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO task_history (task_id, changed_by, field_name, old_value, new_value) VALUES (?, ?, ?, ?, ?)`,
		h.TaskID, h.ChangedBy, h.FieldName, h.OldValue, h.NewValue,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	h.ID = uint64(id)
	return nil
}

func (r *TaskRepository) GetHistory(ctx context.Context, taskID uint64) ([]domain.TaskHistory, error) {
	var history []domain.TaskHistory
	err := r.db.SelectContext(ctx, &history,
		`SELECT th.*, u.username
		 FROM task_history th
		 JOIN users u ON u.id = th.changed_by
		 WHERE th.task_id = ?
		 ORDER BY th.changed_at DESC`, taskID,
	)
	if history == nil {
		history = []domain.TaskHistory{}
	}
	return history, err
}

func (r *TaskRepository) AddComment(ctx context.Context, c *domain.TaskComment) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO task_comments (task_id, user_id, content) VALUES (?, ?, ?)`,
		c.TaskID, c.UserID, c.Content,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	c.ID = uint64(id)
	return nil
}

func (r *TaskRepository) GetComments(ctx context.Context, taskID uint64) ([]domain.TaskComment, error) {
	var comments []domain.TaskComment
	err := r.db.SelectContext(ctx, &comments,
		`SELECT tc.*, u.username
		 FROM task_comments tc
		 JOIN users u ON u.id = tc.user_id
		 WHERE tc.task_id = ?
		 ORDER BY tc.created_at ASC`, taskID,
	)
	if comments == nil {
		comments = []domain.TaskComment{}
	}
	return comments, err
}
