package main

import (
	"context"
	"financial-tracker/internal/auth"
	"financial-tracker/internal/handlers"
	"financial-tracker/internal/middleware"
	"financial-tracker/internal/repository"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "financial-tracker/docs"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Financial Tracker API
// @version 1.0
// @description API для учёта личных финансов
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	ctx := context.Background()

	envCheck := godotenv.Load(".env")

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	var validate = validator.New()

	if err := envCheck; err != nil {
		log.Fatal(err)
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}

	if os.Getenv("JWT_PHRASE") == "" {
		log.Fatal("JWT_PHRASE environment variable is not set")
	}

	cfg, err := pgxpool.ParseConfig(dbUrl)
	pool, err := repository.NewDB(ctx, cfg)
	if err != nil {
		fmt.Println("Error connecting to database:", err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Database connected and pinged successfully")

	var repo = repository.NewPostgresRepo(pool, logger)

	handler := handlers.NewTransactionHandler(repo, logger, validate)

	mux := http.NewServeMux()
	handlerWithCORS := middleware.CORS(mux)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /swagger/{any}", httpSwagger.WrapHandler)

	mux.HandleFunc("POST /transactions", auth.AuthMiddleware(handler.Create()))
	mux.HandleFunc("GET /transactions", auth.AuthMiddleware(handler.GetAll()))
	mux.HandleFunc("GET /transactions/{id}", auth.AuthMiddleware(handler.GetByID()))
	mux.HandleFunc("PUT /transactions/{id}", auth.AuthMiddleware(handler.Update()))
	mux.HandleFunc("DELETE /transactions/{id}", auth.AuthMiddleware(handler.Delete()))
	mux.HandleFunc("GET /balance", auth.AuthMiddleware(handler.GetBalance()))
	mux.HandleFunc("GET /stats/categories", auth.AuthMiddleware(handler.GetCategoryStats()))
	mux.HandleFunc("POST /registration", handler.CreateUser())
	mux.HandleFunc("POST /login", handler.LoginHandler())

	srv := http.Server{Addr: ":8080", Handler: handlerWithCORS}

	go func() {
		log.Println("Listening on port 8080")

		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}

	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
	<-ch
	log.Println("Shutting down gracefully...")
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
