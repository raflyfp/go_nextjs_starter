package routes

import (
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/controllers"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", controllers.Ping)

	return mux
}
