package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/redis/go-redis/v9"
	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/sigmacards/backend/internal/config"
	grpcclient "github.com/sigmacards/backend/internal/grpc"
	"github.com/sigmacards/backend/internal/handler"
	"github.com/sigmacards/backend/internal/kafka"
	"github.com/sigmacards/backend/internal/repository"
	"github.com/sigmacards/backend/internal/service"
	jwtpkg "github.com/sigmacards/backend/pkg/jwt"
	pb "github.com/sigmacards/backend/proto/gen"
)

func main() {
	// ─── Logger ───────────────────────────────────────────────────────────────
	logger, _ := zap.NewDevelopment()
	defer logger.Sync() //nolint:errcheck

	// ─── Config ───────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	gin.SetMode(cfg.Server.Mode)

	// ─── Database ─────────────────────────────────────────────────────────────
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		logger.Fatal("failed to connect to postgres", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Run migrations.
	m, err := migrate.New("file://migrations", cfg.Database.DSN)
	if err != nil {
		logger.Warn("migrate init failed (continuing)", zap.Error(err))
	} else {
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			logger.Warn("migrate up failed (continuing)", zap.Error(err))
		} else {
			logger.Info("database migrations applied")
		}
	}

	// ─── Redis ────────────────────────────────────────────────────────────────
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logger.Warn("redis ping failed (continuing)", zap.Error(err))
	}

	// ─── MinIO ────────────────────────────────────────────────────────────────
	minioClient, err := minio.New(cfg.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIO.AccessKeyID, cfg.MinIO.SecretAccessKey, ""),
		Secure: cfg.MinIO.UseSSL,
	})
	if err != nil {
		logger.Fatal("failed to create minio client", zap.Error(err))
	}

	// Ensure bucket exists.
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, cfg.MinIO.Bucket)
	if err != nil {
		logger.Warn("minio bucket check failed (continuing)", zap.Error(err))
	} else if !exists {
		if err := minioClient.MakeBucket(ctx, cfg.MinIO.Bucket, minio.MakeBucketOptions{}); err != nil {
			logger.Warn("minio bucket creation failed (continuing)", zap.Error(err))
		} else {
			logger.Info("minio bucket created", zap.String("bucket", cfg.MinIO.Bucket))
		}
	}

	// ─── Kafka Producer ───────────────────────────────────────────────────────
	kafkaProducer := kafka.NewProducer(cfg.Kafka.Brokers, logger)

	// ─── Repositories ─────────────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewRefreshSessionRepository(db)
	deckRepo := repository.NewDeckRepository(db)
	cardRepo := repository.NewCardRepository(db)
	userCardRepo := repository.NewUserCardRepository(db)
	reviewLogRepo := repository.NewReviewLogRepository(db)
	genRepo := repository.NewGenerationRepository(db)
	imageRepo := repository.NewImageRepository(db)

	// ─── JWT ──────────────────────────────────────────────────────────────────
	jwtMgr := jwtpkg.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenTTLMin,
		cfg.JWT.RefreshTokenTTLDays,
	)

	// ─── gRPC ML client ───────────────────────────────────────────────────────
	mlClient, err := grpcclient.NewClient(cfg.GRPC.MLServiceAddr, logger)
	if err != nil {
		logger.Warn("grpc ml client init failed (continuing without ML)", zap.Error(err))
		mlClient = nil
	}

	// ─── Services ─────────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(userRepo, sessionRepo, jwtMgr)
	deckSvc := service.NewDeckService(deckRepo)
	cardSvc := service.NewCardService(cardRepo, deckRepo, userCardRepo)
	studySvc := service.NewStudyService(userCardRepo, cardRepo, reviewLogRepo)
	imageSvc := service.NewImageService(imageRepo, minioClient, cfg.MinIO.Bucket, cfg.MinIO.PresignExpirySec)
	genSvc := service.NewGenerationService(
		genRepo, cardRepo, userCardRepo, deckRepo,
		kafkaProducer, minioClient, cfg.MinIO.Bucket,
		cfg.Kafka.GenerateRequestTopic,
		cfg.Kafka.ExtractRequestTopic,
		cfg.Kafka.GenerateResponseTopic,
		logger,
	)

	// ─── Handlers ─────────────────────────────────────────────────────────────
	handlers := &handler.Handlers{
		Auth:       handler.NewAuthHandler(authSvc),
		User:       handler.NewUserHandler(userRepo),
		Deck:       handler.NewDeckHandler(deckSvc),
		Card:       handler.NewCardHandler(cardSvc),
		Review:     handler.NewReviewHandler(studySvc),
		Generation: handler.NewGenerationHandler(genSvc, cardSvc),
		Image:      handler.NewImageHandler(imageSvc),
	}

	// ─── Router ───────────────────────────────────────────────────────────────
	router := handler.SetupRouter(handlers, jwtMgr, rdb, logger)

	// ─── Kafka Consumer (generate response) ───────────────────────────────────
	generateConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GenerateResponseTopic,
		cfg.Kafka.ConsumerGroupID+"-generate",
		logger,
		func(ctx context.Context, msg kafkago.Message) error {
			payload, err := kafka.ParseGenerateResponse(msg)
			if err != nil {
				logger.Error("parse generate response", zap.Error(err))
				return nil // don't retry parse errors
			}
			return genSvc.HandleGenerateResponse(ctx, payload)
		},
	)

	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	go generateConsumer.Run(consumerCtx)

	// ─── gRPC Server (Flutter → Go) ───────────────────────────────────────────
	var grpcServer *googlegrpc.Server
	if mlClient != nil {
		grpcServer = googlegrpc.NewServer()
		grpcSrv := grpcclient.NewServer(mlClient, jwtMgr, logger)
		pb.RegisterCardGenerationServiceServer(grpcServer, grpcSrv)

		lis, err := net.Listen("tcp", cfg.GRPC.ServerPort)
		if err != nil {
			logger.Warn("grpc server listen failed (continuing without gRPC)",
				zap.String("port", cfg.GRPC.ServerPort), zap.Error(err))
			grpcServer = nil
		} else {
			go func() {
				logger.Info("starting gRPC server", zap.String("addr", cfg.GRPC.ServerPort))
				if err := grpcServer.Serve(lis); err != nil {
					logger.Error("grpc server error", zap.Error(err))
				}
			}()
		}
	} else {
		logger.Warn("skipping gRPC server startup (ML client unavailable)")
	}

	// ─── HTTP Server ──────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP server", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// ─── Graceful Shutdown ────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")

	consumerCancel()

	if grpcServer != nil {
		grpcServer.GracefulStop()
		logger.Info("grpc server stopped")
	}
	if mlClient != nil {
		if err := mlClient.Close(); err != nil {
			logger.Error("grpc ml client close error", zap.Error(err))
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}

	if err := kafkaProducer.Close(); err != nil {
		logger.Error("kafka producer close error", zap.Error(err))
	}
	if err := generateConsumer.Close(); err != nil {
		logger.Error("kafka consumer close error", zap.Error(err))
	}
	if err := rdb.Close(); err != nil {
		logger.Error("redis close error", zap.Error(err))
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}

	logger.Info("shutdown complete")
}
