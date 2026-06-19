package service

import (
	"context"
	"errors"

	"awesomeProject2/internal/domain"
	"awesomeProject2/internal/repository"
)

type TeamService struct {
	teamRepo *repository.TeamRepository
	userRepo *repository.UserRepository
	emailSvc *EmailService
}

func NewTeamService(tr *repository.TeamRepository, ur *repository.UserRepository, es *EmailService) *TeamService {
	return &TeamService{teamRepo: tr, userRepo: ur, emailSvc: es}
}

func (s *TeamService) Create(ctx context.Context, name, description string, ownerID uint64) (*domain.Team, error) {
	desc := &description
	if description == "" {
		desc = nil
	}
	team := &domain.Team{
		Name:        name,
		Description: desc,
		CreatedBy:   ownerID,
	}
	if err := s.teamRepo.Create(ctx, team); err != nil {
		return nil, err
	}

	member := &domain.TeamMember{
		TeamID: team.ID,
		UserID: ownerID,
		Role:   domain.RoleOwner,
	}
	if err := s.teamRepo.AddMember(ctx, member); err != nil {
		return nil, err
	}
	return team, nil
}

func (s *TeamService) ListByUser(ctx context.Context, userID uint64) ([]domain.Team, error) {
	return s.teamRepo.ListByUser(ctx, userID)
}

func (s *TeamService) InviteUser(ctx context.Context, teamID, inviterID uint64, inviteeEmail string, role domain.Role) error {
	inviter, err := s.teamRepo.GetMember(ctx, teamID, inviterID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotTeamMember
		}
		return err
	}
	if inviter.Role != domain.RoleOwner && inviter.Role != domain.RoleAdmin {
		return domain.ErrInsufficientRole
	}
	if role == domain.RoleOwner {
		return domain.ErrInsufficientRole
	}

	invitee, err := s.userRepo.GetByEmail(ctx, inviteeEmail)
	if err != nil {
		return err
	}

	member := &domain.TeamMember{
		TeamID: teamID,
		UserID: invitee.ID,
		Role:   role,
	}
	if err := s.teamRepo.AddMember(ctx, member); err != nil {
		return err
	}

	team, _ := s.teamRepo.GetByID(ctx, teamID)
	teamName := "team"
	if team != nil {
		teamName = team.Name
	}
	_ = s.emailSvc.SendInvitation(ctx, invitee.Email, teamName)

	return nil
}

func (s *TeamService) GetMembers(ctx context.Context, teamID, requesterID uint64) ([]domain.TeamMember, error) {
	if _, err := s.teamRepo.GetMember(ctx, teamID, requesterID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrNotTeamMember
		}
		return nil, err
	}
	return s.teamRepo.GetMembers(ctx, teamID)
}
