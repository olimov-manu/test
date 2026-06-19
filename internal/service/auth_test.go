package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
	"awesomeProject2/internal/service"
)

func setupAuthTest(t *testing.T, db *sqlx.DB) *service.AuthService {
	t.Helper()
	userRepo := repository.NewUserRepository(db)
	return service.NewAuthService(userRepo, "test-secret", 15*time.Minute, 720*time.Hour)
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)
	ctx := context.Background()

	user, err := authSvc.Register(ctx, "test@example.com", "testuser", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("expected user ID > 0")
	}
	if user.Email != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", user.Email)
	}

	tokens, err := authSvc.Login(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatal("expected non-empty tokens")
	}

	claims, err := authSvc.ParseToken(tokens.AccessToken)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("expected user ID %d, got %d", user.ID, claims.UserID)
	}
}

func TestAuthService_RegisterDuplicate(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)
	ctx := context.Background()

	_, err := authSvc.Register(ctx, "dup@example.com", "dupuser", "password123")
	if err != nil {
		t.Fatalf("first register: %v", err)
	}

	_, err = authSvc.Register(ctx, "dup@example.com", "dupuser2", "password123")
	if err != domain.ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestAuthService_LoginWrongPassword(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)
	ctx := context.Background()

	_, _ = authSvc.Register(ctx, "user@example.com", "user1", "password123")

	_, err := authSvc.Login(ctx, "user@example.com", "wrongpassword")
	if err != domain.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestAuthService_LoginNonexistent(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)

	_, err := authSvc.Login(context.Background(), "noone@example.com", "password")
	if err != domain.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestAuthService_ParseInvalidToken(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)

	_, err := authSvc.ParseToken("invalid.token.here")
	if err != domain.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestAuthService_RefreshTokens(t *testing.T) {
	db := setupTestDB(t)
	authSvc := setupAuthTest(t, db)
	ctx := context.Background()

	_, _ = authSvc.Register(ctx, "refresh@example.com", "refreshuser", "password123")
	tokens, _ := authSvc.Login(ctx, "refresh@example.com", "password123")

	newTokens, err := authSvc.RefreshTokens(tokens.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if newTokens.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}
}
