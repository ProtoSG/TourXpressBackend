package api

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/ProtoSG/TourXpressBackend/internal/router"
	"github.com/ProtoSG/TourXpressBackend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type APIServer struct {
	addr      string
	db        *sql.DB
	originUrl string
}

func NewAPIServer(addr string, db *sql.DB, originUrl string) *APIServer {
	return &APIServer{
		addr:      addr,
		db:        db,
		originUrl: originUrl,
	}
}

func (s *APIServer) Run() error {
	serviceContainer := services.NewServiceContainer(s.db)

	r := gin.Default()
	r.Use(gin.Recovery())
	s.setupCORS(r)

	r.GET("/", s.checkHandler)

	api := r.Group("/api")
	router.NewRouterContainer(api, serviceContainer)

	log.Printf("Listening on: http://localhost%s", s.addr)
	return r.Run(s.addr)
}

func (s *APIServer) setupCORS(r *gin.Engine) {
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{s.originUrl},
		AllowMethods:     []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}

func (s *APIServer) checkHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Server active",
		"status":  "ok",
	})
}
