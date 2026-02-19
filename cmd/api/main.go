package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"gassbooks/internal/auth"
	"gassbooks/internal/bank"
	"gassbooks/internal/categorization"
	"gassbooks/internal/coa"
	"gassbooks/internal/dashboard"
	"gassbooks/internal/db"
	dbsqlc "gassbooks/internal/db/sqlc"
	importpkg "gassbooks/internal/import"
	"gassbooks/internal/journal"
	"gassbooks/internal/middleware"
	"gassbooks/internal/period"
	"gassbooks/internal/reconciliation"
	"gassbooks/internal/report"
	"gassbooks/internal/rule"
	"gassbooks/internal/transaction"
	"gassbooks/migrations"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	// goose needs *sql.DB — use stdlib adapter to share the pool
	sqlDB := stdlib.OpenDBFromPool(pool)
	if err := runMigrations(sqlDB); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Create upload directory
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("create upload dir: %v", err)
	}

	// Asynq (Redis-backed async job queue)
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	defer asynqClient.Close()

	queries := dbsqlc.New(pool)

	// Register Asynq task handlers before starting the server.
	asynqMux := asynq.NewServeMux()
	importWorker := importpkg.NewWorker(queries, uploadDir)
	asynqMux.HandleFunc(importpkg.TaskParseImport, importWorker.HandleParseTask)

	asynqSrv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: 2,
			Queues:      map[string]int{"default": 1},
		},
	)
	go func() {
		if err := asynqSrv.Run(asynqMux); err != nil {
			log.Printf("asynq worker stopped: %v", err)
		}
	}()
	defer asynqSrv.Shutdown()

	authService := auth.NewService(queries, jwtSecret)
	authHandler := auth.NewHandler(authService, queries)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuditLogger(queries))
	auth.RegisterRoutes(v1, authHandler, auth.RequireAuth(authService))

	coaService := coa.NewService(queries)
	coaHandler := coa.NewHandler(coaService)
	coa.RegisterRoutes(v1, coaHandler, auth.RequireAuth(authService))

	bankService := bank.NewService(queries)
	bankHandler := bank.NewHandler(bankService)
	bank.RegisterRoutes(v1, bankHandler, auth.RequireAuth(authService))

	importService := importpkg.NewService(queries, pool)
	importHandler := importpkg.NewHandler(importService, asynqClient, uploadDir)
	importpkg.RegisterRoutes(v1, importHandler, auth.RequireAuth(authService))

	transactionService := transaction.NewService(queries)
	transactionHandler := transaction.NewHandler(transactionService)
	transaction.RegisterRoutes(v1, transactionHandler, auth.RequireAuth(authService))

	ruleService := rule.NewService(queries)
	ruleHandler := rule.NewHandler(ruleService)
	rule.RegisterRoutes(v1, ruleHandler, auth.RequireAuth(authService))

	periodService := period.NewService(queries, pool)
	periodHandler := period.NewHandler(periodService)
	period.RegisterRoutes(v1, periodHandler, auth.RequireAuth(authService))

	journalService := journal.NewService(queries, pool, periodService)
	journalHandler := journal.NewHandler(journalService)
	journal.RegisterRoutes(v1, journalHandler, auth.RequireAuth(authService))

	reportService := report.NewService(queries)
	reportHandler := report.NewHandler(reportService)
	report.RegisterRoutes(v1, reportHandler, auth.RequireAuth(authService))

	reconService := reconciliation.NewService(queries, pool)
	reconHandler := reconciliation.NewHandler(reconService)
	reconciliation.RegisterRoutes(v1, reconHandler, auth.RequireAuth(authService))

	dashboardService := dashboard.NewService(queries)
	dashboardHandler := dashboard.NewHandler(dashboardService)
	dashboard.RegisterRoutes(v1, dashboardHandler, auth.RequireAuth(authService))

	// AI categorization (ANTHROPIC_API_KEY is optional -- AI features fail gracefully without it)
	anthropicKey := os.Getenv("ANTHROPIC_API_KEY")
	categorizationService := categorization.NewService(queries, pool, anthropicKey)
	categorizationHandler := categorization.NewHandler(categorizationService)
	categorization.RegisterRoutes(v1, categorizationHandler, auth.RequireAuth(authService))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func runMigrations(sqlDB *sql.DB) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(sqlDB, ".")
}
