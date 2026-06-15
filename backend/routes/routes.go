package routes

import (
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/controllers"
	"github.com/raflyfp/golang-nextjs-starter/backend/middleware"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", controllers.Ping)

	mux.HandleFunc("POST /register", controllers.Register)
	mux.HandleFunc("POST /login", controllers.Login)
	mux.HandleFunc("POST /logout", controllers.Logout)

	mux.HandleFunc(
		"GET /me",
		middleware.JWT(controllers.Me),
	)

	mux.HandleFunc("POST /users", controllers.CreateUser)
	mux.HandleFunc("GET /users", controllers.GetUsers)

	return mux
}
