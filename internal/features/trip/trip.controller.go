package trip

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service}
}

func (c *Controller) GetByOriginDestinationAndDate(ctx *gin.Context) {
	originStr := ctx.Query("origin")
	destinationStr := ctx.Query("destination")
	dateStr := ctx.Query("date")

	if originStr == "" || destinationStr == "" || dateStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Los parámetros origin, destination y startDate son requeridos",
		})
		return
	}

	origin, err := strconv.Atoi(originStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "origin debe ser un número válido",
		})
		return
	}

	destination, err := strconv.Atoi(destinationStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "destination debe ser un número válido",
		})
		return
	}

	trips, err := c.service.ReadByOriginDestinationAndDate(ctx, origin, destination, dateStr)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, trips)
}
