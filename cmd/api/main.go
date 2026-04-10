package main

import (
	"BlogManagement/internal/handlers"
	"BlogManagement/internal/middleware"
	"BlogManagement/internal/services"
	"BlogManagement/internal/storage/postgres_repo"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/gorilla/mux"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db, err := postgres_repo.NewDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	runMigrations(db)

	if err := runServer(db); err != nil {
		log.Fatal(err)
	}
}

func runServer(db *sql.DB) error {
	userRepo, err := postgres_repo.NewPostgresUserRepository(db)
	if err != nil {
		return err
	}
	postRepo, err := postgres_repo.NewPostgresPostRepository(db)
	if err != nil {
		return err
	}
	commentRepo, err := postgres_repo.NewPostgresCommentRepository(db)
	if err != nil {
		return err
	}
	userService := services.NewUserService(userRepo)
	postService := services.NewPostService(postRepo)
	commentService := services.NewCommentService(commentRepo)

	router := setupRouter(userService, postService, commentService)

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	serverPort := "8080"
	log.Printf("🚀 Server starting on port %s", serverPort)
	log.Printf("📝 Health Check: GET http://localhost:%s/api/health", serverPort)
	log.Printf("📝 Register: POST http://localhost:%s/api/register", serverPort)
	log.Printf("📝 Login: POST http://localhost:%s/api/login", serverPort)
	log.Printf("📝 View User Profile: GET http://localhost:%s/api/profile", serverPort)
	log.Printf("📝 Create Post: POST http://localhost:%s/api/posts", serverPort)
	log.Printf("📝 Get Posts with Pagination: GET http://localhost:%s/api/posts", serverPort)
	log.Printf("📝 Get Post by ID: GET http://localhost:%s/api/posts/{post_id}", serverPort)
	log.Printf("📝 Update Post: PUT http://localhost:%s/api/posts/{post_id}", serverPort)
	log.Printf("📝 Delete Post: DELETE http://localhost:%s/api/posts/{post_id}", serverPort)
	log.Printf("📝 Get Comments by Post ID: GET http://localhost:%s/api/posts/{post_id}/comments", serverPort)
	log.Printf("📝 Create Comment: POST http://localhost:%s/api/posts/{post_id}/comments", serverPort)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	postService.StartPublicationScheduler(ctx, &wg)

	log.Println("Starting HTTP server...")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("HTTP server error: %v", err)
		cancel()
		return err
	}
	return nil
}

func setupRouter(userService *services.UserService, postService *services.PostService, commentService *services.CommentService) *mux.Router {
	notAllowedHandler := handlers.NewNotAllowedHandler()
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(userService)
	postHandler := handlers.NewPostHandler(postService, userService)
	commentHandler := handlers.NewCommentHandler(commentService, postService, userService)

	router := mux.NewRouter()

	router.Use(middleware.LoggingMiddleware)

	router.HandleFunc("/api/health", healthHandler.HealthCheck).Methods("GET")
	router.HandleFunc("/api/health", notAllowedHandler.MethodNotAllowed).Methods("POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS")

	router.HandleFunc("/api/register", authHandler.RegisterHandler).Methods("POST")
	router.HandleFunc("/api/register", notAllowedHandler.MethodNotAllowed).Methods("GET", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS")

	router.HandleFunc("/api/login", authHandler.LoginHandler).Methods("POST")
	router.HandleFunc("/api/login", notAllowedHandler.MethodNotAllowed).Methods("GET", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS")

	router.HandleFunc("/api/profile", middleware.AuthMiddleware(userService, authHandler.ProfileHandler)).Methods("GET")
	router.HandleFunc("/api/profile", notAllowedHandler.MethodNotAllowed).Methods("POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS")

	router.HandleFunc("/api/posts", middleware.AuthMiddleware(userService, postHandler.Create)).Methods("POST")
	router.HandleFunc("/api/posts", middleware.AuthMiddleware(userService, postHandler.GetAllPaginated)).Methods("GET")
	router.HandleFunc("/api/posts/{post_id}", middleware.AuthMiddleware(userService, postHandler.GetById)).Methods("GET")
	router.HandleFunc("/api/posts/{post_id}", middleware.AuthMiddleware(userService, postHandler.Delete)).Methods("DELETE")
	router.HandleFunc("/api/posts/{post_id}", middleware.AuthMiddleware(userService, postHandler.Update)).Methods("PUT")
	router.HandleFunc("/api/posts", notAllowedHandler.MethodNotAllowed).Methods("PATCH", "HEAD", "OPTIONS")

	router.HandleFunc("/api/posts/{post_id}/comments", middleware.AuthMiddleware(userService, commentHandler.GetByPostId)).Methods("GET")
	router.HandleFunc("/api/posts/{post_id}/comments", middleware.AuthMiddleware(userService, commentHandler.Create)).Methods("POST")
	router.HandleFunc("/api/posts/{post_id}/comments", notAllowedHandler.MethodNotAllowed).Methods("PUT", "DELETE", "PATCH", "HEAD", "OPTIONS")

	return router
}

func runMigrations(db *sql.DB) error {
	dir := "./migrations"

	files, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read migrations dir: %w", err)
	}

	var sqlFiles []string
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".sql" {
			sqlFiles = append(sqlFiles, filepath.Join(dir, f.Name()))
		}
	}

	for _, path := range sqlFiles {
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		fmt.Printf("Applying migration: %s\n", path)
		_, err = db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute %s: %w", path, err)
		}
	}
	fmt.Println("All migrations applied successfully!")
	return nil
}
