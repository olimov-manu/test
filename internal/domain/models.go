package domain

import "time"

type User struct {
	ID           uint64    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Team struct {
	ID          uint64    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description,omitempty" db:"description"`
	CreatedBy   uint64    `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type TeamMember struct {
	ID       uint64    `json:"id" db:"id"`
	TeamID   uint64    `json:"team_id" db:"team_id"`
	UserID   uint64    `json:"user_id" db:"user_id"`
	Role     Role      `json:"role" db:"role"`
	JoinedAt time.Time `json:"joined_at" db:"joined_at"`
	Username string    `json:"username,omitempty" db:"username"`
	Email    string    `json:"email,omitempty" db:"email"`
}

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusReview     TaskStatus = "review"
	StatusDone       TaskStatus = "done"
)

type TaskPriority string

const (
	PriorityLow      TaskPriority = "low"
	PriorityMedium   TaskPriority = "medium"
	PriorityHigh     TaskPriority = "high"
	PriorityCritical TaskPriority = "critical"
)

type Task struct {
	ID          uint64       `json:"id" db:"id"`
	Title       string       `json:"title" db:"title"`
	Description *string      `json:"description,omitempty" db:"description"`
	Status      TaskStatus   `json:"status" db:"status"`
	Priority    TaskPriority `json:"priority" db:"priority"`
	AssigneeID  *uint64      `json:"assignee_id,omitempty" db:"assignee_id"`
	TeamID      uint64       `json:"team_id" db:"team_id"`
	CreatedBy   uint64       `json:"created_by" db:"created_by"`
	DueDate     *time.Time   `json:"due_date,omitempty" db:"due_date"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
}

type TaskHistory struct {
	ID        uint64    `json:"id" db:"id"`
	TaskID    uint64    `json:"task_id" db:"task_id"`
	ChangedBy uint64    `json:"changed_by" db:"changed_by"`
	FieldName string    `json:"field_name" db:"field_name"`
	OldValue  *string   `json:"old_value,omitempty" db:"old_value"`
	NewValue  *string   `json:"new_value,omitempty" db:"new_value"`
	ChangedAt time.Time `json:"changed_at" db:"changed_at"`
	Username  string    `json:"username,omitempty" db:"username"`
}

type TaskComment struct {
	ID        uint64    `json:"id" db:"id"`
	TaskID    uint64    `json:"task_id" db:"task_id"`
	UserID    uint64    `json:"user_id" db:"user_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	Username  string    `json:"username,omitempty" db:"username"`
}

type TaskFilter struct {
	TeamID     *uint64     `json:"team_id"`
	Status     *TaskStatus `json:"status"`
	AssigneeID *uint64     `json:"assignee_id"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
}

type PaginatedResult[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}

type TeamStats struct {
	TeamID       uint64 `json:"team_id" db:"team_id"`
	TeamName     string `json:"team_name" db:"team_name"`
	MemberCount  int    `json:"member_count" db:"member_count"`
	DoneLast7d   int    `json:"done_last_7d" db:"done_last_7d"`
}

type TopCreator struct {
	TeamID    uint64 `json:"team_id" db:"team_id"`
	TeamName  string `json:"team_name" db:"team_name"`
	UserID    uint64 `json:"user_id" db:"user_id"`
	Username  string `json:"username" db:"username"`
	TaskCount int    `json:"task_count" db:"task_count"`
	Rank      int    `json:"rank" db:"rnk"`
}

type OrphanedTask struct {
	TaskID       uint64 `json:"task_id" db:"task_id"`
	TaskTitle    string `json:"task_title" db:"task_title"`
	AssigneeID   uint64 `json:"assignee_id" db:"assignee_id"`
	AssigneeName string `json:"assignee_name" db:"assignee_name"`
	TeamID       uint64 `json:"team_id" db:"team_id"`
	TeamName     string `json:"team_name" db:"team_name"`
}
