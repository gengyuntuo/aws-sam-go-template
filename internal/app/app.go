package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"

	"aws-sam-gin/internal/cache"
	"aws-sam-gin/internal/cloud"
	"aws-sam-gin/internal/config"
	"aws-sam-gin/internal/database"
	"aws-sam-gin/internal/repository"
	"aws-sam-gin/internal/router"
	"aws-sam-gin/internal/service"
	"aws-sam-gin/internal/sms/downlink"

	"go.uber.org/zap"
)

func Run(cfg config.Config, logger *zap.Logger) (runErr error) {
	db, err := database.Open(cfg.Database)
	if err != nil {
		return err
	}
	if db != nil {
		defer func() {
			runErr = errors.Join(runErr, database.Close(db))
		}()
	}
	if err := database.Migrate(db); err != nil {
		return err
	}

	redisClient, err := cache.OpenRedis(cfg.Redis)
	if err != nil {
		return err
	}
	if redisClient != nil {
		defer func() {
			runErr = errors.Join(runErr, cache.CloseRedis(redisClient))
		}()
	}

	awsClients, err := cloud.NewClients(context.Background(), cfg.AWS)
	if err != nil {
		return fmt.Errorf("load AWS configuration: %w", err)
	}
	smsSender := service.NewSmsSend(
		repository.NewSmsDelivery(db),
		downlink.NewDynamoStore(awsClients.DynamoDB, cfg.AWS.SmsRequestsTable),
		downlink.NewSQSQueue(awsClients.SQS, cfg.AWS.SmsDownlinkQueueURL),
	)

	server := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           router.New(db, redisClient, smsSender, cfg.EnableSwaggerUI, logger),
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
	}

	if logger != nil {
		logger.Info("starting HTTP server",
			zap.String("addr", server.Addr),
			zap.Bool("swaggerUI", cfg.EnableSwaggerUI),
		)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		if logger != nil {
			logger.Info("HTTP server stopped")
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}

	if logger != nil {
		logger.Info("HTTP server shut down")
	}

	return nil
}
