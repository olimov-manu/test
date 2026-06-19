package repository

import (
	"context"

	"github.com/jmoiron/sqlx"

	"awesomeProject2/internal/domain"
)

type AnalyticsRepository struct {
	db *sqlx.DB
}

func NewAnalyticsRepository(db *sqlx.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

// JOIN 3+ таблиц + агрегация:
// Для каждой команды: название, кол-во участников, кол-во done-задач за 7 дней
func (r *AnalyticsRepository) TeamStats(ctx context.Context) ([]domain.TeamStats, error) {
	var stats []domain.TeamStats
	err := r.db.SelectContext(ctx, &stats, `
		SELECT
			t.id                                          AS team_id,
			t.name                                        AS team_name,
			COUNT(DISTINCT tm.user_id)                    AS member_count,
			COUNT(DISTINCT CASE
				WHEN tk.status = 'done'
				 AND tk.updated_at >= NOW() - INTERVAL 7 DAY
				THEN tk.id
			END)                                          AS done_last_7d
		FROM teams t
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks tk        ON tk.team_id = t.id
		GROUP BY t.id, t.name
		ORDER BY done_last_7d DESC
	`)
	return stats, err
}

// Оконная функция: топ-3 пользователя по созданным задачам в каждой команде за месяц
func (r *AnalyticsRepository) TopCreatorsByTeam(ctx context.Context) ([]domain.TopCreator, error) {
	var creators []domain.TopCreator
	err := r.db.SelectContext(ctx, &creators, `
		SELECT team_id, team_name, user_id, username, task_count, rnk
		FROM (
			SELECT
				t.id                          AS team_id,
				t.name                        AS team_name,
				u.id                          AS user_id,
				u.username                    AS username,
				COUNT(tk.id)                  AS task_count,
				ROW_NUMBER() OVER (
					PARTITION BY t.id
					ORDER BY COUNT(tk.id) DESC
				)                             AS rnk
			FROM teams t
			JOIN tasks tk ON tk.team_id = t.id
				AND tk.created_at >= NOW() - INTERVAL 1 MONTH
			JOIN users u ON u.id = tk.created_by
			GROUP BY t.id, t.name, u.id, u.username
		) ranked
		WHERE rnk <= 3
		ORDER BY team_id, rnk
	`)
	return creators, err
}

// Задачи, где assignee не является членом команды задачи
func (r *AnalyticsRepository) OrphanedAssignments(ctx context.Context) ([]domain.OrphanedTask, error) {
	var tasks []domain.OrphanedTask
	err := r.db.SelectContext(ctx, &tasks, `
		SELECT
			tk.id          AS task_id,
			tk.title       AS task_title,
			tk.assignee_id AS assignee_id,
			u.username     AS assignee_name,
			tk.team_id     AS team_id,
			t.name         AS team_name
		FROM tasks tk
		JOIN users u ON u.id = tk.assignee_id
		JOIN teams t ON t.id = tk.team_id
		WHERE tk.assignee_id IS NOT NULL
		  AND NOT EXISTS (
			SELECT 1 FROM team_members tm
			WHERE tm.team_id = tk.team_id
			  AND tm.user_id = tk.assignee_id
		  )
		ORDER BY tk.team_id, tk.id
	`)
	return tasks, err
}
