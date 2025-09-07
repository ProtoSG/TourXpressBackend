package trip

import "github.com/gin-gonic/gin"

func NewRouter(r *gin.RouterGroup, svc *Service) {
	controller := NewController(svc)

	r.GET("/trip", controller.GetByOriginDestinationAndDate)
}
