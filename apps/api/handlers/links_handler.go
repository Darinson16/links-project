package api

import (
	"database/sql"
	"log"
	"net/http"

	customjson "github.com/Darinson16/links_project/apps/api/custom/json"
	"github.com/Darinson16/links_project/apps/api/models"
	"github.com/Darinson16/links_project/apps/api/utils"
	"github.com/go-chi/chi/v5"
)

type LinksHandler struct {
	service models.LinksOutput
}

func NewLinksHandler(service models.LinksInput) *LinksHandler {
	return &LinksHandler{
		service: service,
	}
}

func RegisterLinksRoutes(router *chi.Mux, handler *LinksHandler) {
	router.Get("/links", handler.GetAll)
	router.Post("/links", handler.Create)
	router.Put("/links/:id", handler.Update)
	router.Delete("/links/:id", handler.Delete)
}

func (h *LinksHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	links, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Links fetched correctly!", links)
}

func (h *LinksHandler) Create(w http.ResponseWriter, r *http.Request) {
	var link models.Links
	if err := customjson.Read(r, &link); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	insertedId, err := h.service.Create(r.Context(), &link)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusCreated, "Link created successfully!", map[string]int64{"id": insertedId})
}

func (h *LinksHandler) Update(w http.ResponseWriter, r *http.Request) {
	stringLinkId := r.PathValue("id")
	convertedLinkId, status, err := utils.ConvertParamsIdToInt(stringLinkId)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), status)
		return
	}

	var linkUpdated models.Links
	if err := customjson.Read(r, &linkUpdated); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	link, err := h.service.Update(r.Context(), &linkUpdated, int32(convertedLinkId))
	if err != nil {
		log.Println(err)

		if err == sql.ErrNoRows {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Link updated successfully!", link)
}

func (h *LinksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	stringLinkId := r.PathValue("id")
	convertedLinkId, status, err := utils.ConvertParamsIdToInt(stringLinkId)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), status)
		return
	}

	err = h.service.Delete(r.Context(), int32(convertedLinkId))
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusNoContent, "Link deleted successfully!", map[string]int{"id": convertedLinkId})
}
