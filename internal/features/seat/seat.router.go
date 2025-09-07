package seat

import "github.com/gin-gonic/gin"

func NewRouter(r *gin.RouterGroup, svc *Service) {
	controller := NewController(svc)

	r.GET("/seat/bus/:id", controller.GetByIdBus)
}
