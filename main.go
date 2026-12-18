package main

import (
	"fmt"
	"log"
	"net/http"

	"linkedin/internal/handler"
	"linkedin/internal/repository/memory"
	"linkedin/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize in-memory repositories
	userRepo := memory.NewUserRepository()
	connRepo := memory.NewConnectionRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	feedRepo := memory.NewTimelineFeedRepository()

	// Initialize services
	userService := service.NewUserService(userRepo)
	connService := service.NewConnectionService(connRepo, userRepo)
	timelineService := service.NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	postService := service.NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineService)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	connHandler := handler.NewConnectionHandler(connService, userService)
	postHandler := handler.NewPostHandler(postService)
	timelineHandler := handler.NewTimelineHandler(timelineService)

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Routes
	r.Mount("/users", userHandler.Routes())
	r.Get("/users/{id}/connections", connHandler.GetConnections)
	r.Get("/users/{id}/timeline", timelineHandler.GetTimeline)
	r.Mount("/connections", connHandler.Routes())
	r.Mount("/posts", postHandler.Routes())

	// Start server
	port := ":8080"
	fmt.Printf("🚀 LinkedIn Backend running on http://localhost%s\n", port)
	fmt.Println("\nAvailable endpoints:")
	fmt.Println("  POST   /users                  - Create a user")
	fmt.Println("  GET    /users                  - List all users")
	fmt.Println("  GET    /users/{id}             - Get a user")
	fmt.Println("  GET    /users/{id}/connections - Get user's connections")
	fmt.Println("  GET    /users/{id}/timeline    - Get user's timeline (?page=0&size=10)")
	fmt.Println("  POST   /connections            - Connect two users")
	fmt.Println("  POST   /posts                  - Create a post")
	fmt.Println("  GET    /posts/{id}             - Get post detail (likes, comments)")
	fmt.Println("  POST   /posts/{id}/like        - Like a post")
	fmt.Println("  DELETE /posts/{id}/like        - Unlike a post")
	fmt.Println("  POST   /posts/{id}/comments   - Comment on a post")

	log.Fatal(http.ListenAndServe(port, r))
}