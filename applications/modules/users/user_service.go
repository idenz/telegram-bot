package users

import (
	"context"
)

type Service struct {
	repo  *Repository
	cache map[string]bool
}

func NewService(r *Repository) *Service {
	return &Service{repo: r, cache: map[string]bool{}}
}

func (s *Service) Register(ctx context.Context, body Models) {
	_ = s.repo.Create(ctx, &body)
}

// Load into in-memory cache (call on startup)
func (s *Service) Load(ctx context.Context) error {

	list, err := s.repo.GetAll(ctx)
	if err != nil {
		return err
	}

	for _, it := range list {
		s.cache[string(it.ID.String())] = true
	}

	return nil
}

func (s *Service) IsMember(_id string) bool {
	_, ok := s.cache[_id]
	return ok
}

func (s *Service) Count() int { return len(s.cache) }
