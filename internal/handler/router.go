package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"awesomeProject2/internal/cache"
	"awesomeProject2/internal/middleware"
	"awesomeProject2/internal/service"
)

func NewRouter(
	authSvc *service.AuthService,
	teamSvc *service.TeamService,
	taskSvc *service.TaskService,
	redisCache *cache.RedisCache,
	analyticsH *AnalyticsHandler,
	rateLimit int,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logging)
	r.Use(middleware.Metrics)
	r.Use(chimw.Recoverer)

	auth := NewAuthHandler(authSvc)
	team := NewTeamHandler(teamSvc)
	task := NewTaskHandler(taskSvc)

	r.Handle("/metrics", promhttp.Handler())
	r.Get("/health", healthCheck)

	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/register", auth.Register)
		api.Post("/login", auth.Login)
		api.Post("/refresh", auth.Refresh)

		api.Group(func(secured chi.Router) {
			secured.Use(middleware.Auth(authSvc))
			secured.Use(middleware.RateLimit(redisCache, rateLimit))

			secured.Post("/teams", team.Create)
			secured.Get("/teams", team.List)
			secured.Post("/teams/{id}/invite", team.Invite)
			secured.Get("/teams/{id}/members", team.Members)

			secured.Post("/tasks", task.Create)
			secured.Get("/tasks", task.List)
			secured.Put("/tasks/{id}", task.Update)
			secured.Get("/tasks/{id}/history", task.History)
			secured.Post("/tasks/{id}/comments", task.AddComment)
			secured.Get("/tasks/{id}/comments", task.GetComments)

			secured.Get("/analytics/team-stats", analyticsH.TeamStats)
			secured.Get("/analytics/top-creators", analyticsH.TopCreators)
			secured.Get("/analytics/orphaned-assignments", analyticsH.OrphanedAssignments)
		})
	})

	return r
}

func healthCheck(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
