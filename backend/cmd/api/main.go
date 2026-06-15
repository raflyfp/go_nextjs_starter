package main

import (
	"log"
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/config"
	"github.com/raflyfp/golang-nextjs-starter/backend/middleware"
	"github.com/raflyfp/golang-nextjs-starter/backend/routes"
)

func main() {
	config.ConnectDatabase()

	mux := routes.RegisterRoutes()

	// Chain middlewares: CORS -> Security -> RateLimit -> Logger (outermost)
	var handler http.Handler = mux
	handler = middleware.CORS(handler)
	handler = middleware.SecurityHeaders(handler)
	handler = middleware.RateLimit(handler)
	handler = middleware.Logger(handler)

	log.Println("Server running on :8080")

	log.Fatal(
		http.ListenAndServe(
			":8080",
			handler,
		),
	)
}
