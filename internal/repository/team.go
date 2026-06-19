package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"awesomeProject2/internal/domain"
)

type TeamRepository struct {
	db *sqlx.DB
}

func NewTeamRepository(db *sqlx.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(ctx context.Context, t *domain.Team) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO teams (name, description, created_by) VALUES (?, ?, ?)`,
		t.Name, t.Description, t.CreatedBy,
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	t.ID = uint64(id)
	return nil
}

func (r *TeamRepository) GetByID(ctx context.Context, id uint64) (*domain.Team, error) {
	var t domain.Team
	if err := r.db.GetContext(ctx, &t, `SELECT * FROM teams WHERE id = ?`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *TeamRepository) ListByUser(ctx context.Context, userID uint64) ([]domain.Team, error) {
	var teams []domain.Team
	err := r.db.SelectContext(ctx, &teams,
		`SELECT t.* FROM teams t
		 JOIN team_members tm ON tm.team_id = t.id
		 WHERE tm.user_id = ?
		 ORDER BY t.created_at DESC`, userID,
	)
	return teams, err
}

func (r *TeamRepository) AddMember(ctx context.Context, m *domain.TeamMember) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`,
		m.TeamID, m.UserID, m.Role,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			return domain.ErrConflict
		}
		return err
	}
	id, _ := res.LastInsertId()
	m.ID = uint64(id)
	return nil
}

func (r *TeamRepository) GetMember(ctx context.Context, teamID, userID uint64) (*domain.TeamMember, error) {
	var m domain.TeamMember
	err := r.db.GetContext(ctx, &m,
		`SELECT * FROM team_members WHERE team_id = ? AND user_id = ?`,
		teamID, userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *TeamRepository) GetMembers(ctx context.Context, teamID uint64) ([]domain.TeamMember, error) {
	var members []domain.TeamMember
	err := r.db.SelectContext(ctx, &members,
		`SELECT tm.*, u.username, u.email
		 FROM team_members tm
		 JOIN users u ON u.id = tm.user_id
		 WHERE tm.team_id = ?
		 ORDER BY tm.joined_at`, teamID,
	)
	return members, err
}
