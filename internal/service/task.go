package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"awesomeProject2/internal/cache"
	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
)

type TaskService struct {
	taskRepo *repository.TaskRepository
	teamRepo *repository.TeamRepository
	cache    *cache.RedisCache
}

func NewTaskService(tr *repository.TaskRepository, tmr *repository.TeamRepository, c *cache.RedisCache) *TaskService {
	return &TaskService{taskRepo: tr, teamRepo: tmr, cache: c}
}

func (s *TaskService) Create(ctx context.Context, t *domain.Task) error {
	if _, err := s.teamRepo.GetMember(ctx, t.TeamID, t.CreatedBy); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotTeamMember
		}
		return err
	}
	if t.Status == "" {
		t.Status = domain.StatusTodo
	}
	if t.Priority == "" {
		t.Priority = domain.PriorityMedium
	}
	if err := s.taskRepo.Create(ctx, t); err != nil {
		return err
	}
	s.invalidateCache(ctx, t.TeamID)
	return nil
}

func (s *TaskService) GetByID(ctx context.Context, id uint64) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

func (s *TaskService) Update(ctx context.Context, taskID, userID uint64, updates map[string]interface{}) (*domain.Task, error) {
	existing, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if _, err := s.teamRepo.GetMember(ctx, existing.TeamID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrNotTeamMember
		}
		return nil, err
	}

	var changes []domain.TaskHistory

	if v, ok := updates["title"].(string); ok && v != existing.Title {
		old := existing.Title
		existing.Title = v
		changes = append(changes, domain.TaskHistory{
			TaskID: taskID, ChangedBy: userID, FieldName: "title",
			OldValue: &old, NewValue: &v,
		})
	}
	if v, ok := updates["description"].(string); ok {
		old := ""
		if existing.Description != nil {
			old = *existing.Description
		}
		if v != old {
			existing.Description = &v
			changes = append(changes, domain.TaskHistory{
				TaskID: taskID, ChangedBy: userID, FieldName: "description",
				OldValue: &old, NewValue: &v,
			})
		}
	}
	if v, ok := updates["status"].(string); ok {
		ts := domain.TaskStatus(v)
		if ts != existing.Status {
			old := string(existing.Status)
			existing.Status = ts
			changes = append(changes, domain.TaskHistory{
				TaskID: taskID, ChangedBy: userID, FieldName: "status",
				OldValue: &old, NewValue: &v,
			})
		}
	}
	if v, ok := updates["priority"].(string); ok {
		tp := domain.TaskPriority(v)
		if tp != existing.Priority {
			old := string(existing.Priority)
			existing.Priority = tp
			changes = append(changes, domain.TaskHistory{
				TaskID: taskID, ChangedBy: userID, FieldName: "priority",
				OldValue: &old, NewValue: &v,
			})
		}
	}
	if v, ok := updates["assignee_id"]; ok {
		var newID *uint64
		switch av := v.(type) {
		case float64:
			uid := uint64(av)
			newID = &uid
		case nil:
			newID = nil
		}
		oldStr := "null"
		if existing.AssigneeID != nil {
			oldStr = fmt.Sprintf("%d", *existing.AssigneeID)
		}
		newStr := "null"
		if newID != nil {
			newStr = fmt.Sprintf("%d", *newID)
		}
		if oldStr != newStr {
			existing.AssigneeID = newID
			changes = append(changes, domain.TaskHistory{
				TaskID: taskID, ChangedBy: userID, FieldName: "assignee_id",
				OldValue: &oldStr, NewValue: &newStr,
			})
		}
	}

	if err := s.taskRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	for i := range changes {
		if err := s.taskRepo.AddHistory(ctx, &changes[i]); err != nil {
			slog.Error("failed to record task history", "error", err)
		}
	}

	s.invalidateCache(ctx, existing.TeamID)
	return existing, nil
}

func (s *TaskService) List(ctx context.Context, f domain.TaskFilter) (*domain.PaginatedResult[domain.Task], error) {
	if f.TeamID != nil {
		cached, err := s.cache.GetTaskList(ctx, *f.TeamID, f.Page, f.PageSize)
		if err == nil {
			var result domain.PaginatedResult[domain.Task]
			if json.Unmarshal(cached, &result) == nil {
				return &result, nil
			}
		}
	}

	result, err := s.taskRepo.List(ctx, f)
	if err != nil {
		return nil, err
	}

	if f.TeamID != nil && f.Status == nil && f.AssigneeID == nil {
		_ = s.cache.SetTaskList(ctx, *f.TeamID, f.Page, f.PageSize, result)
	}
	return result, nil
}

func (s *TaskService) GetHistory(ctx context.Context, taskID uint64) ([]domain.TaskHistory, error) {
	return s.taskRepo.GetHistory(ctx, taskID)
}

func (s *TaskService) AddComment(ctx context.Context, c *domain.TaskComment) error {
	task, err := s.taskRepo.GetByID(ctx, c.TaskID)
	if err != nil {
		return err
	}
	if _, err := s.teamRepo.GetMember(ctx, task.TeamID, c.UserID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotTeamMember
		}
		return err
	}
	return s.taskRepo.AddComment(ctx, c)
}

func (s *TaskService) GetComments(ctx context.Context, taskID uint64) ([]domain.TaskComment, error) {
	return s.taskRepo.GetComments(ctx, taskID)
}

func (s *TaskService) invalidateCache(ctx context.Context, teamID uint64) {
	if err := s.cache.InvalidateTeamTasks(ctx, teamID); err != nil {
		slog.Error("failed to invalidate task cache", "error", err)
	}
}
