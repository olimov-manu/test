package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sony/gobreaker/v2"
)

type EmailService struct {
	cb *gobreaker.CircuitBreaker[bool]
}

func NewEmailService() *EmailService {
	settings := gobreaker.Settings{
		Name:        "email-service",
		MaxRequests: 3,
		Interval:    10 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			slog.Warn("circuit breaker state change",
				"name", name,
				"from", from.String(),
				"to", to.String(),
			)
		},
	}
	return &EmailService{
		cb: gobreaker.NewCircuitBreaker[bool](settings),
	}
}

func (s *EmailService) SendInvitation(ctx context.Context, email, teamName string) error {
	_, err := s.cb.Execute(func() (bool, error) {
		return s.doSend(ctx, email, teamName)
	})
	return err
}

func (s *EmailService) doSend(_ context.Context, email, teamName string) (bool, error) {
	slog.Info("sending invitation email",
		"to", email,
		"team", teamName,
		"message", fmt.Sprintf("You have been invited to team %q", teamName),
	)
	return true, nil
}

func (s *EmailService) State() string {
	return s.cb.State().String()
}
