package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	hexsql "github.com/king-glitch/hexag/framework/sql"
	"github.com/rs/zerolog"

	domaincontext "{{MODULE_PATH}}/internal/core/domain/context"
	"{{MODULE_PATH}}/migrations"
)

func main() {
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()

	if err := godotenv.Load(); err != nil {
		logger.Info().Msg("no .env file found, reading config from process environment")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config, err := domaincontext.LoadConfigFromEnv()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load config")
	}

	pool, err := hexsql.OpenPostgres(ctx, config.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer pool.Close()

	if err := hexsql.Migrate(ctx, pool, migrations.Files); err != nil {
		logger.Fatal().Err(err).Msg("failed to migrate")
	}

	logger.Info().Msg("migrations up to date")
}
