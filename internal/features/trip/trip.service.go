package trip

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo}
}

func (s *Service) ReadByOriginDestinationAndDate(c context.Context, origin, destination int, date string) ([]*TripResponse, error) {
	return s.repo.GetByOriginDestinationAndDate(c, origin, destination, date)
}
