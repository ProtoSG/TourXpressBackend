package services

import (
	"database/sql"

	"github.com/ProtoSG/TourXpressBackend/internal/features/route"
	"github.com/ProtoSG/TourXpressBackend/internal/features/seat"
	"github.com/ProtoSG/TourXpressBackend/internal/features/trip"
)

type ServiceContainer struct {
	Route *route.Service
	Trip  *trip.Service
	Seat  *seat.Service
}

func NewServiceContainer(db *sql.DB) *ServiceContainer {
	routeRepo := route.NewSqliteRepo(db)
	tripRepo := trip.NewSqliteRepo(db)
	seatRepo := seat.NewSqliteRepo(db)

	return &ServiceContainer{
		Route: route.NewService(routeRepo),
		Trip:  trip.NewService(tripRepo),
		Seat:  seat.NewService(seatRepo),
	}
}
