package main

import (
	"context"
	"crm-obi/internal/config"
	"crm-obi/internal/database"
	"crm-obi/internal/handler"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("config error")
	}

	db, err := database.New(cfg.DatabaseDSN())
	if err != nil {
		log.Fatal().Err(err).Msg("database error")
	}
	defer db.Close()

	if err := goose.Up(db, "db/migrations"); err != nil {
		log.Fatal().Err(err).Msg("migrations error")
	}
	log.Info().Msg("migrations applied")

	if err := ensureAdminExists(db, cfg); err != nil {
		log.Fatal().Err(err).Msg("create admin error")
	}

	router := handler.NewRouter(db, cfg)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("server started")
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("shutdown error")
	}
}

func ensureAdminExists(db *sql.DB, cfg *config.Config) error {
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count)
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = db.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES ($1, $2, 'admin')`,
		cfg.AdminUsername, string(hash),
	)
	return err
}
