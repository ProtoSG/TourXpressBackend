package route

import (
	"context"

	"github.com/ProtoSG/TourXpressBackend/internal/features/city"
	"github.com/ProtoSG/TourXpressBackend/internal/utils"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo}
}

func (r *Service) ReadCitiesOrigin(c context.Context) ([]*city.City, error) {
	return r.repo.ReadCitiesOrigin(c)
}

func (r *Service) ReadCitiesDestination(c context.Context, idCityOrigin int) ([]*city.City, error) {
	cities, err := r.repo.ReadCitiesDestination(c, idCityOrigin)
	if err != nil {
		return nil, err
	}

	if len(cities) == 0 {
		return nil, utils.NewEntityNotFound(idCityOrigin, "ID", "Ruta")
	}

	return cities, nil
}
