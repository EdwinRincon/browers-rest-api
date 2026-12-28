package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"github.com/EdwinRincon/browersfc-api/pkg/seed"
	"github.com/EdwinRincon/browersfc-api/server"
	"github.com/joho/godotenv"
)

// @BasePath	/api
// @title BrowersFC API
// @version 1.0
// @description API para la gestión de la liga de fútbol BrowersFC
func main() {
	// Only seed the database if the flag is set
	// dev only
	seedDB := flag.Bool("seed", false, "Seed the database with initial data")
	resetLeague := flag.Bool("reset-league-data", false, "Permanently delete the league data, but not the accounts (development only)")
	inviteAdmin := flag.String("invite-admin", "", "Print an invitation link for the administrator with this email")
	removeLegacy := flag.Bool("remove-legacy-accounts", false, "Report the accounts of the previous Google login")
	confirm := flag.Bool("confirm", false, "With -remove-legacy-accounts, delete them permanently")
	flag.Parse()

	// Load the local development settings. .env holds the production settings and is
	// read only by Docker Compose, so a local run never reaches the production database.
	if os.Getenv("GIN_MODE") != "release" {
		if err := godotenv.Load(".env.development"); err != nil {
			slog.Warn("Could not load .env.development, relying on environment variables", "error", err)
		}
	}

	// Initialize configurations
	config.InitLogConfig()
	config.InitSecurityConfig()

	// Setup centralized logger
	logger.Setup(logger.LogConfig{
		Level:   config.AppLogConfig.Level,
		Format:  logger.LogFormat(config.AppLogConfig.Format),
		Output:  os.Stdout,
		IsDebug: config.IsDevelopment(),
	})

	if *resetLeague {
		if err := orm.ResetLeagueData(); err != nil {
			slog.Error("Failed to reset the league data", "error", err)
			os.Exit(1)
		}
		slog.Info("League data deleted; the accounts are intact")
		return
	}

	// Seed database if requested
	if *seedDB {
		slog.Info("Seeding database...")
		err := seed.SeedDatabase()
		if errors.Is(err, seed.ErrAlreadySeeded) {
			slog.Info("The database already has league data, nothing to seed")
			return
		}
		if err != nil {
			slog.Error("Failed to seed database", slog.String("error", err.Error()))
			os.Exit(1)
		}
		slog.Info("Database seeded successfully")
		return
	}

	if *inviteAdmin != "" {
		if err := server.RunInviteAdmin(context.Background(), *inviteAdmin); err != nil {
			slog.Error("Failed to invite the administrator", "error", err)
			os.Exit(1)
		}
		return
	}
	if *removeLegacy {
		if err := server.RunRemoveLegacyAccounts(*confirm); err != nil {
			slog.Error("Failed to remove the legacy accounts", "error", err)
			os.Exit(1)
		}
		return
	}

	server.NewServer().Start()
}
