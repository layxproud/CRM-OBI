package handler

import (
	_ "crm-obi/docs"
	"crm-obi/internal/config"
	"crm-obi/internal/repository"
	"crm-obi/internal/service"
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(db *sql.DB, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.RequestID)

	deviceRepo := repository.NewDeviceRepository(db)
	deviceSvc := service.NewDeviceService(deviceRepo)
	deviceHandler := NewDeviceHandler(deviceSvc)

	if cfg.Env != "production" {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Get("/api/devices", deviceHandler.GetDevice)

	return r
}
