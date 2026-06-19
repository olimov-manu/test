//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"awesomeProject2/internal/cache"
	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
	"awesomeProject2/internal/service"
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS teams (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_by BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS team_members (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    team_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    role ENUM('owner','admin','member') NOT NULL DEFAULT 'member',
    joined_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE KEY uk_team_user (team_id, user_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS tasks (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status ENUM('todo','in_progress','review','done') NOT NULL DEFAULT 'todo',
    priority ENUM('low','medium','high','critical') NOT NULL DEFAULT 'medium',
    assignee_id BIGINT UNSIGNED,
    team_id BIGINT UNSIGNED NOT NULL,
    created_by BIGINT UNSIGNED NOT NULL,
    due_date TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (assignee_id) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE,
    FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS task_history (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    task_id BIGINT UNSIGNED NOT NULL,
    changed_by BIGINT UNSIGNED NOT NULL,
    field_name VARCHAR(100) NOT NULL,
    old_value TEXT,
    new_value TEXT,
    changed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (changed_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS task_comments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    task_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;
`

func setupContainers(t *testing.T) (*sqlx.DB, *redis.Client) {
	t.Helper()
	ctx := context.Background()

	mysqlC, err := tcmysql.Run(ctx, "mysql:8.0",
		tcmysql.WithDatabase("testdb"),
		tcmysql.WithUsername("test"),
		tcmysql.WithPassword("test"),
	)
	if err != nil {
		t.Fatalf("start mysql container: %v", err)
	}
	t.Cleanup(func() { testcontainers.CleanupContainer(t, mysqlC) })

	mysqlHost, _ := mysqlC.Host(ctx)
	mysqlPort, _ := mysqlC.MappedPort(ctx, "3306/tcp")
	dsn := fmt.Sprintf("test:test@tcp(%s:%s)/testdb?parseTime=true", mysqlHost, mysqlPort.Port())

	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		t.Fatalf("connect mysql: %v", err)
	}
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("apply schema: %v", err)
	}

	redisC, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis container: %v", err)
	}
	t.Cleanup(func() { testcontainers.CleanupContainer(t, redisC) })

	redisHost, _ := redisC.Host(ctx)
	redisPort, _ := redisC.MappedPort(ctx, "6379/tcp")
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
	})

	t.Cleanup(func() {
		db.Close()
		rdb.Close()
	})

	return db, rdb
}

func TestFullWorkflow(t *testing.T) {
	db, rdb := setupContainers(t)
	ctx := context.Background()

	redisCache := cache.NewRedisCache(rdb)
	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	analyticsRepo := repository.NewAnalyticsRepository(db)

	authSvc := service.NewAuthService(userRepo, "test-secret", 15*time.Minute, 720*time.Hour)
	emailSvc := service.NewEmailService()
	teamSvc := service.NewTeamService(teamRepo, userRepo, emailSvc)
	taskSvc := service.NewTaskService(taskRepo, teamRepo, redisCache)

	// Register users
	alice, err := authSvc.Register(ctx, "alice@test.com", "alice", "password123")
	if err != nil {
		t.Fatalf("register alice: %v", err)
	}
	bob, err := authSvc.Register(ctx, "bob@test.com", "bob", "password123")
	if err != nil {
		t.Fatalf("register bob: %v", err)
	}

	// Login
	tokens, err := authSvc.Login(ctx, "alice@test.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if tokens.AccessToken == "" {
		t.Fatal("expected access token")
	}

	// Create team
	team, err := teamSvc.Create(ctx, "Alpha", "Main team", alice.ID)
	if err != nil {
		t.Fatalf("create team: %v", err)
	}

	// Invite bob
	if err := teamSvc.InviteUser(ctx, team.ID, alice.ID, "bob@test.com", domain.RoleMember); err != nil {
		t.Fatalf("invite: %v", err)
	}

	// Create tasks
	for i := 0; i < 5; i++ {
		task := &domain.Task{
			Title:    fmt.Sprintf("Task %d", i+1),
			TeamID:   team.ID,
			CreatedBy: alice.ID,
		}
		if err := taskSvc.Create(ctx, task); err != nil {
			t.Fatalf("create task: %v", err)
		}

		if i < 3 {
			_, err := taskSvc.Update(ctx, task.ID, alice.ID, map[string]interface{}{
				"status": "done",
			})
			if err != nil {
				t.Fatalf("update task: %v", err)
			}
		}
	}

	// List with filter
	status := domain.StatusDone
	teamID := team.ID
	result, err := taskSvc.List(ctx, domain.TaskFilter{
		TeamID: &teamID,
		Status: &status,
		Page:   1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if result.Total != 3 {
		t.Fatalf("expected 3 done tasks, got %d", result.Total)
	}

	// Assign bob to a task, then remove bob from team → orphaned assignment test
	task6 := &domain.Task{
		Title:      "Assigned to Bob",
		TeamID:     team.ID,
		CreatedBy:  alice.ID,
		AssigneeID: &bob.ID,
	}
	if err := taskSvc.Create(ctx, task6); err != nil {
		t.Fatalf("create task6: %v", err)
	}

	// Remove bob from team to create orphaned assignment
	db.MustExec("DELETE FROM team_members WHERE team_id = ? AND user_id = ?", team.ID, bob.ID)

	orphaned, err := analyticsRepo.OrphanedAssignments(ctx)
	if err != nil {
		t.Fatalf("orphaned: %v", err)
	}
	if len(orphaned) != 1 {
		t.Fatalf("expected 1 orphaned task, got %d", len(orphaned))
	}
	if orphaned[0].AssigneeName != "bob" {
		t.Fatalf("expected assignee 'bob', got '%s'", orphaned[0].AssigneeName)
	}

	// Team stats
	stats, err := analyticsRepo.TeamStats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if len(stats) == 0 {
		t.Fatal("expected at least 1 team stat")
	}
	if stats[0].DoneLast7d != 3 {
		t.Fatalf("expected 3 done last 7d, got %d", stats[0].DoneLast7d)
	}

	// Top creators
	creators, err := analyticsRepo.TopCreatorsByTeam(ctx)
	if err != nil {
		t.Fatalf("top creators: %v", err)
	}
	if len(creators) == 0 {
		t.Fatal("expected at least 1 creator")
	}
}

func TestCacheInvalidation(t *testing.T) {
	db, rdb := setupContainers(t)
	ctx := context.Background()

	redisCache := cache.NewRedisCache(rdb)
	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	authSvc := service.NewAuthService(userRepo, "test", 15*time.Minute, 720*time.Hour)
	emailSvc := service.NewEmailService()
	teamSvc := service.NewTeamService(teamRepo, userRepo, emailSvc)
	taskSvc := service.NewTaskService(taskRepo, teamRepo, redisCache)

	user, _ := authSvc.Register(ctx, "cache@test.com", "cacheuser", "pass123")
	team, _ := teamSvc.Create(ctx, "CacheTeam", "", user.ID)

	task := &domain.Task{Title: "Cached", TeamID: team.ID, CreatedBy: user.ID}
	_ = taskSvc.Create(ctx, task)

	teamID := team.ID
	_, _ = taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 1, PageSize: 10})

	// Second call should hit cache
	result, err := taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("cached list: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("expected 1 task, got %d", result.Total)
	}

	// Create another task — cache should be invalidated
	task2 := &domain.Task{Title: "New", TeamID: team.ID, CreatedBy: user.ID}
	_ = taskSvc.Create(ctx, task2)

	result, _ = taskSvc.List(ctx, domain.TaskFilter{TeamID: &teamID, Page: 1, PageSize: 10})
	if result.Total != 2 {
		t.Fatalf("expected 2 tasks after invalidation, got %d", result.Total)
	}
}
