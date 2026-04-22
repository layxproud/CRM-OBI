package main

import (
	"crm-obi/internal/config"
	"crm-obi/internal/database"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog/log"
)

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

	log.Info().Msg("database connected")

	if err := goose.Up(db, "db/migrations"); err != nil {
		log.Fatal().Err(err).Msg("migrations error")
	}

	log.Info().Msg("migrations applied")
}
