package router

import (
	"github.com/ProtoSG/TourXpressBackend/internal/features/route"
	"github.com/ProtoSG/TourXpressBackend/internal/features/seat"
	"github.com/ProtoSG/TourXpressBackend/internal/features/trip"
	"github.com/ProtoSG/TourXpressBackend/internal/services"
	"github.com/gin-gonic/gin"
)

func NewRouterContainer(r *gin.RouterGroup, svc *services.ServiceContainer) {
	route.NewRouter(r, svc.Route)
	trip.NewRouter(r, svc.Trip)
	seat.NewRouter(r, svc.Seat)
}
