package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/saintbyte/home-ctrl/internal/auth"
	"github.com/saintbyte/home-ctrl/internal/config"
	"github.com/saintbyte/home-ctrl/internal/database"
	"github.com/saintbyte/home-ctrl/internal/scheduler"
	"github.com/saintbyte/home-ctrl/internal/server/v1/handlers"
	"github.com/saintbyte/home-ctrl/internal/weather"
)

// Router represents the v1 API router
type Router struct {
	config   *config.Config
	auth     *auth.Auth
	database *database.Database
	router   *gin.Engine
	sched    *scheduler.Scheduler
	weather  *weather.YandexWeather
}

// NewRouter creates a new v1 router
func NewRouter(cfg *config.Config, authService *auth.Auth, db *database.Database, sched *scheduler.Scheduler, weatherService *weather.YandexWeather) *Router {
	return &Router{
		config:   cfg,
		auth:     authService,
		database: db,
		router:   gin.Default(),
		sched:    sched,
		weather:  weatherService,
	}
}

// SetupRoutes sets up all v1 routes
func (r *Router) SetupRoutes() {
	// Public routes (no authentication required)
	r.setupPublicRoutes()

	// Auth routes
	r.setupAuthRoutes()

	r.setupPublicWeatherRoutes()

	// Protected routes (require authentication)
	r.setupProtectedRoutes()

	// 404 handler
	r.router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error": "Not found",
			"path":  c.Request.URL.Path,
		})
	})
}

// setupPublicRoutes sets up routes that don't require authentication
func (r *Router) setupPublicRoutes() {
	publicGroup := r.router.Group("/api/v1")

	healthHandler := NewHealthHandler()
	healthHandler.SetupRoutes(publicGroup)

	versionHandler := NewVersionHandler()
	versionHandler.SetupRoutes(publicGroup)

	certHandler := NewCertificateHandler(r.config)
	certHandler.SetupRoutes(publicGroup)
}

func (r *Router) setupPublicWeatherRoutes() {
	publicWeatherGroup := r.router.Group("/api/v1")

	weatherHandler := handlers.NewWeatherHandler(r.weather)
	weatherHandler.SetupRoutes(publicWeatherGroup)
}

// setupAuthRoutes sets up authentication-related routes
func (r *Router) setupAuthRoutes() {
	authGroup := r.router.Group("/api/v1/auth")
	{
		// Login endpoint
		authGroup.POST("/login", r.auth.LoginHandler())

		// Logout endpoint (requires authentication)
		authGroup.POST("/logout", r.auth.AuthMiddleware(), r.auth.LogoutHandler())
	}
}

// setupProtectedRoutes sets up routes that require authentication
func (r *Router) setupProtectedRoutes() {
	protectedGroup := r.router.Group("/api/v1")
	protectedGroup.Use(r.auth.AuthMiddleware())

	exampleHandler := NewExampleHandler(r.config)
	exampleHandler.SetupRoutes(protectedGroup)

	keyValueHandler := handlers.NewKeyValueHandler(r.database)
	keyValueHandler.SetupRoutes(protectedGroup)

	mainViewHandler := handlers.NewMainViewHandler(r.config)
	mainViewHandler.SetupRoutes(protectedGroup)

	taskHandler := handlers.NewTaskHandler(r.config, r.sched)
	taskHandler.SetupRoutes(protectedGroup)
}

// SetupRoutesOn sets up routes on a specific router
func (r *Router) SetupRoutesOn(router *gin.Engine) {
	r.router = router
	r.SetupRoutes()
}

// GetRouter returns the gin router
func (r *Router) GetRouter() *gin.Engine {
	return r.router
}

// Run starts the server
func (r *Router) Run(address string) error {
	return r.router.Run(address)
}
