package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yannamsellem/instant-payout-service/internal/application"
	"github.com/yannamsellem/instant-payout-service/internal/application/workflow"
	infraDb "github.com/yannamsellem/instant-payout-service/internal/infrastructure/db"
	infraPay "github.com/yannamsellem/instant-payout-service/internal/infrastructure/payment"
	infraTemp "github.com/yannamsellem/instant-payout-service/internal/infrastructure/temporal"
	interfaceHttp "github.com/yannamsellem/instant-payout-service/internal/interface/http"

	"github.com/urfave/cli/v3"
	tempClient "go.temporal.io/sdk/client"
	tempWorker "go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

func main() {
	app := &cli.Command{
		Name:  "instant-payout-cli",
		Usage: "CLI tool to run the Instant Payout server or worker",
		Flags: bootstrapFlags(),
		Commands: []*cli.Command{
			{
				Name:  "server",
				Usage: "Server-related commands",
				Commands: []*cli.Command{
					{
						Name:  "run",
						Usage: "Start the HTTP API server",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "port",
								Usage:   "Port number to listen on",
								Value:   "8080",
								Sources: cli.EnvVars("PORT"),
							},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							db, temporalCl, err := bootstrap(cmd)
							if err != nil {
								return err
							}
							defer temporalCl.Close()
							port := cmd.String("port")
							return runServer(ctx, db, temporalCl, port)
						},
					},
				},
			},
			{
				Name:  "worker",
				Usage: "Worker-related commands",
				Commands: []*cli.Command{
					{
						Name:  "start",
						Usage: "Start the Temporal worker",
						Action: func(ctx context.Context, cmd *cli.Command) error {
							db, temporalCl, err := bootstrap(cmd)
							if err != nil {
								return err
							}
							defer temporalCl.Close()
							return runWorker(ctx, db, temporalCl)
						},
					},
				},
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("Execution failed: %v", err)
	}
}

func runServer(ctx context.Context, db *gorm.DB, tempCl tempClient.Client, port string) error {
	log.Println("Starting Instant Payout HTTP Server...")

	repo := infraDb.NewGormPayoutRepository(db)
	useCase := application.NewPayoutUseCase(repo, tempCl)
	handler := interfaceHttp.NewPayoutHandler(useCase, repo)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Graceful shutdown channel
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("HTTP Server is listening on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	select {
	case <-stop:
		log.Println("Shutting down HTTP server gracefully...")
	case <-ctx.Done():
		log.Println("Context cancelled, shutting down HTTP server gracefully...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}
	log.Println("Server exited cleanly")
	return nil
}

func runWorker(ctx context.Context, db *gorm.DB, tempCl tempClient.Client) error {
	log.Println("Starting Temporal Worker...")

	repo := infraDb.NewGormPayoutRepository(db)
	bankProvider := infraPay.NewBankPaymentProvider(0.3)

	activities := infraTemp.NewPayoutActivities(repo, bankProvider)

	w := tempWorker.New(tempCl, "payout-task-queue", tempWorker.Options{})

	w.RegisterWorkflow(workflow.PayoutWorkflow)
	w.RegisterActivity(activities)

	log.Println("Worker is running and listening for tasks on queue 'payout-task-queue'...")

	runErrChan := make(chan error, 1)
	go func() {
		runErrChan <- w.Run(tempWorker.InterruptCh())
	}()

	select {
	case err := <-runErrChan:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
