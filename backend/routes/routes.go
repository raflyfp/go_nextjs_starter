package routes

import (
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/controllers"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", controllers.Ping)

	mux.HandleFunc("POST /users", controllers.CreateUser)
	mux.HandleFunc("GET /users", controllers.GetUsers)

	return mux
}
