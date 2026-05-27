package main

import (
	"fmt"
	"log"

	"github.com/urfave/cli/v3"
	tempClient "go.temporal.io/sdk/client"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func bootstrapFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "db-url",
			Usage:   "Full database connection URL (overrides individual DB settings)",
			Sources: cli.EnvVars("DB_URL"),
		},
		&cli.StringFlag{
			Name:    "db-host",
			Usage:   "Database host address",
			Value:   "localhost",
			Sources: cli.EnvVars("DB_HOST"),
		},
		&cli.StringFlag{
			Name:    "db-port",
			Usage:   "Database port",
			Value:   "5432",
			Sources: cli.EnvVars("DB_PORT"),
		},
		&cli.StringFlag{
			Name:    "db-user",
			Usage:   "Database username",
			Sources: cli.EnvVars("DB_USER"),
		},
		&cli.StringFlag{
			Name:    "db-password",
			Usage:   "Database password",
			Sources: cli.EnvVars("DB_PASSWORD"),
		},
		&cli.StringFlag{
			Name:    "db-name",
			Usage:   "Database name",
			Value:   "instant_payout",
			Sources: cli.EnvVars("DB_NAME"),
		},
		&cli.StringFlag{
			Name:    "temporal-host",
			Usage:   "Temporal server host and port",
			Value:   "localhost:7233",
			Sources: cli.EnvVars("TEMPORAL_HOST"),
		},
	}
}

func bootstrap(cmd *cli.Command) (*gorm.DB, tempClient.Client, error) {
	// 1. Establish DB Connection
	db, err := initDB(cmd)
	if err != nil {
		return nil, nil, fmt.Errorf("database connection failed: %w", err)
	}

	// 2. Establish Temporal Client
	temporalHost := cmd.String("temporal-host")
	temporalCl, err := tempClient.Dial(tempClient.Options{
		HostPort: temporalHost,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("temporal client connection failed: %w", err)
	}

	return db, temporalCl, nil
}

func initDB(cmd *cli.Command) (*gorm.DB, error) {
	dbURL := cmd.String("db-url")
	if dbURL == "" {
		host := cmd.String("db-host")
		port := cmd.String("db-port")
		user := cmd.String("db-user")
		password := cmd.String("db-password")
		dbname := cmd.String("db-name")
		dbURL = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC", host, user, password, dbname, port)
	}

	log.Printf("Connecting to database...")
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
