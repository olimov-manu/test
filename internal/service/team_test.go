package service_test

import (
	"context"
	"testing"
	"time"

	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
	"awesomeProject2/internal/service"
)

func setupTeamTest(t *testing.T) (*service.TeamService, *service.AuthService) {
	t.Helper()
	db := setupTestDB(t)
	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	emailSvc := service.NewEmailService()
	authSvc := service.NewAuthService(userRepo, "test-secret", 15*time.Minute, 720*time.Hour)
	teamSvc := service.NewTeamService(teamRepo, userRepo, emailSvc)
	return teamSvc, authSvc
}

func TestTeamService_CreateAndList(t *testing.T) {
	teamSvc, authSvc := setupTeamTest(t)
	ctx := context.Background()

	user, err := authSvc.Register(ctx, "owner@example.com", "owner", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	team, err := teamSvc.Create(ctx, "My Team", "A test team", user.ID)
	if err != nil {
		t.Fatalf("create team: %v", err)
	}
	if team.ID == 0 {
		t.Fatal("expected team ID > 0")
	}
	if team.Name != "My Team" {
		t.Fatalf("expected team name 'My Team', got '%s'", team.Name)
	}

	teams, err := teamSvc.ListByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(teams) != 1 {
		t.Fatalf("expected 1 team, got %d", len(teams))
	}
}

func TestTeamService_InviteUser(t *testing.T) {
	teamSvc, authSvc := setupTeamTest(t)
	ctx := context.Background()

	owner, _ := authSvc.Register(ctx, "owner@example.com", "owner", "password123")
	invitee, _ := authSvc.Register(ctx, "member@example.com", "member", "password123")

	team, _ := teamSvc.Create(ctx, "Team", "", owner.ID)

	err := teamSvc.InviteUser(ctx, team.ID, owner.ID, invitee.Email, domain.RoleMember)
	if err != nil {
		t.Fatalf("invite: %v", err)
	}

	members, err := teamSvc.GetMembers(ctx, team.ID, owner.ID)
	if err != nil {
		t.Fatalf("get members: %v", err)
	}
	if len(members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(members))
	}
}

func TestTeamService_InviteForbidden(t *testing.T) {
	teamSvc, authSvc := setupTeamTest(t)
	ctx := context.Background()

	owner, _ := authSvc.Register(ctx, "owner@example.com", "owner", "password123")
	member, _ := authSvc.Register(ctx, "member@example.com", "member", "password123")
	outsider, _ := authSvc.Register(ctx, "outsider@example.com", "outsider", "password123")

	team, _ := teamSvc.Create(ctx, "Team", "", owner.ID)
	_ = teamSvc.InviteUser(ctx, team.ID, owner.ID, member.Email, domain.RoleMember)

	err := teamSvc.InviteUser(ctx, team.ID, member.ID, outsider.Email, domain.RoleMember)
	if err != domain.ErrInsufficientRole {
		t.Fatalf("expected ErrInsufficientRole, got %v", err)
	}
}

func TestTeamService_InviteDuplicate(t *testing.T) {
	teamSvc, authSvc := setupTeamTest(t)
	ctx := context.Background()

	owner, _ := authSvc.Register(ctx, "owner@example.com", "owner", "password123")
	member, _ := authSvc.Register(ctx, "member@example.com", "member", "password123")

	team, _ := teamSvc.Create(ctx, "Team", "", owner.ID)
	_ = teamSvc.InviteUser(ctx, team.ID, owner.ID, member.Email, domain.RoleMember)

	err := teamSvc.InviteUser(ctx, team.ID, owner.ID, member.Email, domain.RoleMember)
	if err != domain.ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}
