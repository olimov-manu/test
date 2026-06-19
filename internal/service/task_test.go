package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"awesomeProject2/internal/cache"
	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
	"awesomeProject2/internal/service"
)

func setupTaskTest(t *testing.T) (*service.TaskService, *service.TeamService, *service.AuthService) {
	t.Helper()
	db := setupTestDB(t)

	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		rdb = redis.NewClient(&redis.Options{Addr: "invalid:6379"})
	}
	t.Cleanup(func() { rdb.Close() })

	redisCache := cache.NewRedisCache(rdb)

	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	authSvc := service.NewAuthService(userRepo, "test", 15*time.Minute, 720*time.Hour)
	emailSvc := service.NewEmailService()
	teamSvc := service.NewTeamService(teamRepo, userRepo, emailSvc)
	taskSvc := service.NewTaskService(taskRepo, teamRepo, redisCache)

	return taskSvc, teamSvc, authSvc
}

func TestTaskService_CreateAndList(t *testing.T) {
	taskSvc, teamSvc, authSvc := setupTaskTest(t)
	ctx := context.Background()

	user, _ := authSvc.Register(ctx, "user@example.com", "user", "password123")
	team, _ := teamSvc.Create(ctx, "Team", "", user.ID)

	task := &domain.Task{
		Title:    "Test Task",
		TeamID:   team.ID,
		CreatedBy: user.ID,
	}
	err := taskSvc.Create(ctx, task)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if task.ID == 0 {
		t.Fatal("expected task ID > 0")
	}
	if task.Status != domain.StatusTodo {
		t.Fatalf("expected status 'todo', got '%s'", task.Status)
	}

	teamID := team.ID
	result, err := taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("expected total 1, got %d", result.Total)
	}
}

func TestTaskService_CreateNotMember(t *testing.T) {
	taskSvc, teamSvc, authSvc := setupTaskTest(t)
	ctx := context.Background()

	owner, _ := authSvc.Register(ctx, "owner@example.com", "owner", "password123")
	outsider, _ := authSvc.Register(ctx, "outsider@example.com", "outsider", "password123")
	team, _ := teamSvc.Create(ctx, "Team", "", owner.ID)

	task := &domain.Task{
		Title:    "Test Task",
		TeamID:   team.ID,
		CreatedBy: outsider.ID,
	}
	err := taskSvc.Create(ctx, task)
	if err != domain.ErrNotTeamMember {
		t.Fatalf("expected ErrNotTeamMember, got %v", err)
	}
}

func TestTaskService_UpdateWithHistory(t *testing.T) {
	taskSvc, teamSvc, authSvc := setupTaskTest(t)
	ctx := context.Background()

	user, _ := authSvc.Register(ctx, "user@example.com", "user", "password123")
	team, _ := teamSvc.Create(ctx, "Team", "", user.ID)

	task := &domain.Task{
		Title:    "Original Title",
		TeamID:   team.ID,
		CreatedBy: user.ID,
	}
	_ = taskSvc.Create(ctx, task)

	updated, err := taskSvc.Update(ctx, task.ID, user.ID, map[string]interface{}{
		"title":  "Updated Title",
		"status": "in_progress",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != "Updated Title" {
		t.Fatalf("expected 'Updated Title', got '%s'", updated.Title)
	}
	if updated.Status != domain.StatusInProgress {
		t.Fatalf("expected 'in_progress', got '%s'", updated.Status)
	}

	history, err := taskSvc.GetHistory(ctx, task.ID)
	if err != nil {
		t.Fatalf("get history: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(history))
	}
}

func TestTaskService_Comments(t *testing.T) {
	taskSvc, teamSvc, authSvc := setupTaskTest(t)
	ctx := context.Background()

	user, _ := authSvc.Register(ctx, "user@example.com", "user", "password123")
	team, _ := teamSvc.Create(ctx, "Team", "", user.ID)

	task := &domain.Task{Title: "Task", TeamID: team.ID, CreatedBy: user.ID}
	_ = taskSvc.Create(ctx, task)

	comment := &domain.TaskComment{TaskID: task.ID, UserID: user.ID, Content: "Hello!"}
	if err := taskSvc.AddComment(ctx, comment); err != nil {
		t.Fatalf("add comment: %v", err)
	}

	comments, err := taskSvc.GetComments(ctx, task.ID)
	if err != nil {
		t.Fatalf("get comments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}
	if comments[0].Content != "Hello!" {
		t.Fatalf("expected 'Hello!', got '%s'", comments[0].Content)
	}
}

func TestTaskService_Pagination(t *testing.T) {
	taskSvc, teamSvc, authSvc := setupTaskTest(t)
	ctx := context.Background()

	user, _ := authSvc.Register(ctx, "user@example.com", "user", "password123")
	team, _ := teamSvc.Create(ctx, "Team", "", user.ID)

	for i := 0; i < 15; i++ {
		task := &domain.Task{Title: "Task", TeamID: team.ID, CreatedBy: user.ID}
		_ = taskSvc.Create(ctx, task)
	}

	teamID := team.ID
	result, _ := taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 1, PageSize: 5})
	if result.Total != 15 {
		t.Fatalf("expected total 15, got %d", result.Total)
	}
	if len(result.Data) != 5 {
		t.Fatalf("expected 5 items, got %d", len(result.Data))
	}
	if result.TotalPages != 3 {
		t.Fatalf("expected 3 pages, got %d", result.TotalPages)
	}

	result2, _ := taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 3, PageSize: 5})
	if len(result2.Data) != 5 {
		t.Fatalf("expected 5 items on last page, got %d", len(result2.Data))
	}
}
