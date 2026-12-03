package route

import (
	"net/http"

	customjson "github.com/Darinson16/links_project/apps/api/custom/json"
	v1_handlers "github.com/Darinson16/links_project/apps/api/handlers/v1"
	"github.com/go-chi/chi/v5"
)

type ContainerHandlers struct {
	CategoriesHandler *v1_handlers.CategoriesHandler
	LinksHandler      *v1_handlers.LinksHandler
}

var containerHandlers *ContainerHandlers

func RegisterRoutes(router *chi.Mux, handlers *ContainerHandlers) {
	containerHandlers = handlers
	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthCheck)
		registerV1Handlers(r)
	})
}

func registerV1Handlers(router chi.Router) {
	v1_handlers.RegisterCategoriesRoutes(router, containerHandlers.CategoriesHandler)
	v1_handlers.RegisterLinksRoutes(router, containerHandlers.LinksHandler)
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	customjson.WriteSuccessResponse(w, r, http.StatusOK, "This is a test api to verify everything is working", "all good!")
}
