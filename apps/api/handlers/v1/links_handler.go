package v1_handlers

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

func NewLinksHandler(service models.LinksOutput) *LinksHandler {
	return &LinksHandler{
		service: service,
	}
}

func RegisterLinksRoutes(router chi.Router, handler *LinksHandler) {
	router.Get("/links", handler.GetAll)
	router.Post("/links", handler.Create)
	router.Put("/links/{id}", handler.Update)
	router.Delete("/links/{id}", handler.Delete)
}

func (h *LinksHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	links, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong bringing the links from the database.", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Links fetched correctly!", links)
}

func (h *LinksHandler) Create(w http.ResponseWriter, r *http.Request) {
	var link models.Links
	if err := customjson.ReadBodyRequest(r, &link); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	insertedId, err := h.service.Create(r.Context(), &link)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong adding the link. Try again later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusCreated, "Link created successfully!", map[string]int64{"id": insertedId})
}

func (h *LinksHandler) Update(w http.ResponseWriter, r *http.Request) {
	stringLinkId := r.PathValue("id")
	convertedLinkId, status, err := utils.ConvertParamsIdToInt(stringLinkId)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, status, "There was something wrong converting the id.", err.Error())
		return
	}

	var linkUpdated models.Links
	if err := customjson.ReadBodyRequest(r, &linkUpdated); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	link, err := h.service.Update(r.Context(), &linkUpdated, int32(convertedLinkId))
	if err != nil {
		log.Println(err, linkUpdated, link, convertedLinkId)

		if err == sql.ErrNoRows {
			customjson.WriteErrorResponse(w, r, http.StatusNotFound, "This link does not exist in the database.", err.Error())
			return
		}

		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong updating the link. Try later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Link updated successfully!", link)
}

func (h *LinksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	stringLinkId := r.PathValue("id")
	convertedLinkId, status, err := utils.ConvertParamsIdToInt(stringLinkId)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, status, "There was something wrong converting the id.", err.Error())
		return
	}

	err = h.service.Delete(r.Context(), int32(convertedLinkId))
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was someting wrong deleting the link. Try again later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Link deleted successfully!", map[string]int{"LinkId": convertedLinkId})
}
