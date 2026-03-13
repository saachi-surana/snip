package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-redis/redis/v8"

	"github.com/saachisurana/snip/db"
	"github.com/saachisurana/snip/handlers"
	mw "github.com/saachisurana/snip/middleware"
)

func main() {
	// Database
	database, err := db.Connect()
	if err != nil {
		log.Fatalf("connecting to database: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.Fatalf("running migrations: %v", err)
	}
	log.Println("migrations applied")

	// Redis
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("parsing redis url: %v", err)
	}
	rdb := redis.NewClient(opts)

	// Handlers
	authHandler := &handlers.AuthHandler{DB: database}
	linksHandler := &handlers.LinksHandler{DB: database, Redis: rdb}
	redirectHandler := &handlers.RedirectHandler{DB: database, Redis: rdb}
	qrHandler := &handlers.QRHandler{DB: database, Redis: rdb}

	// Rate limiters
	createLinkRL := mw.NewRateLimiter(10) // 10/min per user
	redirectRL := mw.NewRateLimiter(100)  // 100/min per IP

	// Router
	r := chi.NewRouter()

	r.Use(mw.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key"},
		AllowCredentials: true,
	}))

	// Auth routes (public)
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)

	// Redirect route (public, rate limited by IP)
	r.With(
		redirectRL.Middleware(func(req *http.Request) string {
			return "redirect:" + mw.GetIP(req)
		}),
	).Get("/{code}", redirectHandler.Redirect)

	// Protected API routes
	r.Route("/api", func(r chi.Router) {
		r.Use(mw.Auth(database))

		r.With(
			createLinkRL.Middleware(func(req *http.Request) string {
				userID := req.Context().Value(mw.UserIDKey)
				return fmt.Sprintf("create:%v", userID)
			}),
		).Post("/links", linksHandler.Create)

		r.Get("/links", linksHandler.List)
		r.Delete("/links/{code}", linksHandler.Delete)
		r.Get("/links/{code}/analytics", linksHandler.Analytics)
		r.Get("/links/{code}/qr", qrHandler.Generate)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("snip backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
