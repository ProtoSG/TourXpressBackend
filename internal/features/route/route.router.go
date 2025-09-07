package route

import "github.com/gin-gonic/gin"

func NewRouter(r *gin.RouterGroup, svc *Service) {
	controller := NewController(svc)

	r.GET("/route/origins-city", controller.GetCitiesOrigin)
	r.GET("/route/destinations-city/:id", controller.GetCitiesDestination)
}
