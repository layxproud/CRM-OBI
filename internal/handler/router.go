package handler

import (
	_ "crm-obi/docs"
	"crm-obi/internal/config"
	"crm-obi/internal/middleware"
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

	auditRepo := repository.NewAuditRepository(db)
	auditSvc := service.NewAuditService(auditRepo)
	auditHandler := NewAuditHandler(auditSvc)

	authRepo := repository.NewAuthRepository(db)
	authSvc := service.NewAuthService(authRepo, cfg.JWTSecret)
	authHandler := NewAuthHandler(authSvc)

	portalRepo := repository.NewPortalRepository(db)
	portalSvc := service.NewPortalService(portalRepo)
	portalHandler := NewPortalHandler(portalSvc)

	dictRepo := repository.NewDictionaryRepository(db)
	dictSvc := service.NewDictionaryService(dictRepo)
	dictHandler := NewDictionaryHandler(dictSvc)

	employeeRepo := repository.NewEmployeeRepository(db)
	employeeSvc := service.NewEmployeeService(employeeRepo)
	employeeHandler := NewEmployeeHandler(employeeSvc)

	deptRepo := repository.NewDepartmentRepository(db)
	deptSvc := service.NewDepartmentService(deptRepo)
	deptHandler := NewDepartmentHandler(deptSvc)

	deviceRepo := repository.NewDeviceRepository(db)
	deviceSvc := service.NewDeviceService(deviceRepo, auditRepo, employeeRepo)
	deviceHandler := NewDeviceHandler(deviceSvc)

	journalRepo := repository.NewJournalRepository(db)
	journalSvc := service.NewJournalService(journalRepo)
	journalHandler := NewJournalHandler(journalSvc)

	adminRepo := repository.NewAdminRepository(db)
	adminSvc := service.NewAdminService(adminRepo)
	adminHandler := NewAdminHandler(adminSvc)

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := NewUserHandler(userSvc)

	if cfg.Env != "production" {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Post("/api/auth/login", authHandler.Login)
	r.Get("/api/devices", deviceHandler.GetDevices)

	r.Get("/api/portal/news", portalHandler.GetNews)

	r.Get("/api/portal/documents", portalHandler.GetDocuments)
	r.Get("/api/files/{file}", portalHandler.ServeDocument)
	r.Get("/api/download/{file}", portalHandler.DownloadDocument)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate(cfg.JWTSecret))
		r.Use(middleware.RequireAdmin)

		r.Get("/api/dictionaries", dictHandler.GetDictionaries)

		r.Get("/api/departments", deptHandler.GetDepartments)
		r.Post("/api/departments", deptHandler.PostDepartment)

		r.Get("/api/employees", employeeHandler.GetEmployees)
		r.Post("/api/employees", employeeHandler.PostEmployee)

		r.Get("/api/journals", journalHandler.GetJournals)
		r.Post("/api/journals", journalHandler.PostJournal)
		r.Get("/api/journals/{id}/entries", journalHandler.GetJournalEntries)

		r.Post("/api/devices", deviceHandler.PostDevice)

		r.Patch("/api/devices/{id}/status", deviceHandler.UpdateStatus)
		r.Patch("/api/devices/{id}/employee", deviceHandler.UpdateEmployee)
		r.Patch("/api/devices/{id}/sign", deviceHandler.Sign)
		r.Get("/api/devices/{id}/history", auditHandler.GetByDevice)

		r.Get("/api/admin/orphans", adminHandler.GetOrphans)
		r.Get("/api/admin/unsigned", adminHandler.GetUnsigned)
		r.Get("/api/admin/ready", adminHandler.GetReady)

		r.Post("/api/users", userHandler.PostUser)

		r.Post("/api/portal/news", portalHandler.PostNews)
		r.Patch("/api/portal/news/{id}", portalHandler.UpdateNews)
		r.Delete("/api/portal/news/{id}", portalHandler.DeleteNews)

		r.Post("/api/portal/documents", portalHandler.PostDocument)
		r.Patch("/api/portal/documents/{id}", portalHandler.UpdateDocument)
		r.Delete("/api/portal/documents/{id}", portalHandler.DeleteDocument)
	})

	return r
}
