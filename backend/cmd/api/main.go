package main

import (
	"log"
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/routes"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Izinkan Next.js
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Untuk preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := routes.RegisterRoutes()

	log.Println("Server running on :8080")

	err := http.ListenAndServe(":8080", enableCORS(mux))
	if err != nil {
		log.Fatal(err)
	}
}
