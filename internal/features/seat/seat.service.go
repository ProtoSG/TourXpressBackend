package seat

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo}
}

func (s *Service) ReadByIdBus(ctx context.Context, id int) ([]*Seat, error) {
	return s.repo.ReadByIdBus(ctx, id)
}
