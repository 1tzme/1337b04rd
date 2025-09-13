package main

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"1337b04rd/internal/adapter/api"
	storage "1337b04rd/internal/adapter/aws"
	"1337b04rd/internal/adapter/database"
	"1337b04rd/internal/core/config"
	"1337b04rd/internal/core/handlers"
	"1337b04rd/internal/core/middleware"
	"1337b04rd/internal/core/service"

	// Import the PostgreSQL driver
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.NewConfig()
	if err != nil {
		slog.Error("Failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Set up context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling for graceful shutdown
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)

	// Initialize database
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	// Set up template functions first
	utcPlus5 := time.FixedZone("UTC+5", 5*60*60)
	templateFuncs := template.FuncMap{
		"formatDate": func(t time.Time) string {
			return t.In(utcPlus5).Format("Jan 02, 2006 at 15:04")
		},
	}

	// Load templates with functions
	templates, err := template.New("").Funcs(templateFuncs).ParseGlob(fmt.Sprintf("%s/*.html", cfg.TemplatesDir))
	if err != nil {
		slog.Error("Failed to load templates", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Initialize dependencies
	repo := database.NewPostgresRepository(db)
	s3Client, err := storage.NewS3Storage(cfg.S3Endpoint, cfg.S3Bucket, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3UseSSL)
	if err != nil {
		slog.Error("Failed to initialize S3 storage", slog.String("error", err.Error()))
		os.Exit(1)
	}
	rickAndMortyClient := api.NewRickAndMortyAPIClient(cfg.RickAndMortyAPI)

	// Initialize services
	userService := service.NewUserService(repo, rickAndMortyClient)
	sessionService := service.NewSessionService(repo, userService)
	postService := service.NewPostService(repo, s3Client)
	commentService := service.NewCommentService(repo, s3Client)
	cleanupService := service.NewCleanupService(repo, postService)

	// Initialize handlers and middleware
	postHandler := handlers.NewPostHandler(postService, commentService, templates)
	userHandler := handlers.NewUserHandler(userService)
	sessionMiddleware := middleware.NewSessionMiddleware(sessionService, userService)

	// Set up HTTP routes
	mux := http.NewServeMux()
	mux.HandleFunc("/", postHandler.GetCatalog)
	mux.HandleFunc("/archive", postHandler.GetArchive)
	mux.HandleFunc("/post/", postHandler.GetPost)
	mux.HandleFunc("/archived-post/", postHandler.GetArchivedPost)
	mux.HandleFunc("/create-post", postHandler.GetCreatePostPage)
	mux.HandleFunc("/profile", postHandler.GetProfilePage)
	mux.HandleFunc("/archive/", postHandler.HandleArchivePost)
	mux.HandleFunc("/delete/", postHandler.HandleDeletePost)
	mux.HandleFunc("/api/posts", postHandler.CreatePost)
	mux.HandleFunc("/api/comments", postHandler.CreateComment)
	mux.HandleFunc("/api/user/name", userHandler.UpdateUserName)

	// Start the cleanup service
	go cleanupService.Start(ctx)

	// Start the HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: sessionMiddleware.Middleware(mux),
	}

	go func() {
		slog.Info("Server starting", slog.Int("port", cfg.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", slog.String("error", err.Error()))
			cancel()
		}
	}()

	// Wait for a signal to shut down
	sig := <-signalCh
	slog.Info("Received signal, shutting down", slog.String("signal", sig.String()))

	// Gracefully shut down the server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server shutdown failed", slog.String("error", err.Error()))
	}

	// Stop the cleanup service
	cleanupService.Stop()

	slog.Info("Server stopped")
}
