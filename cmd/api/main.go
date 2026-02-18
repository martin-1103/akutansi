package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"gassbooks/internal/auth"
	"gassbooks/internal/bank"
	"gassbooks/internal/coa"
	"gassbooks/internal/db"
	dbsqlc "gassbooks/internal/db/sqlc"
	"gassbooks/internal/middleware"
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

	queries := dbsqlc.New(pool)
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
