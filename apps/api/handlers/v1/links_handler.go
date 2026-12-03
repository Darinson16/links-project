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
	service models.LinkOutput
}

func NewLinksHandler(service models.LinkOutput) *LinksHandler {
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
	linksArray := []models.Link{}
	links, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong bringing the links from the database.", err.Error())
		return
	}

	if len(*links) > 0 {
		linksArray = *links
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Links fetched correctly!", linksArray)
}

func (h *LinksHandler) Create(w http.ResponseWriter, r *http.Request) {
	var linkRequest models.CreateOrUpdateLinkRequest
	if err := customjson.ReadBodyRequest(r, &linkRequest); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	link := &models.Link{
		Name:       linkRequest.Name,
		LinkUrl:    linkRequest.LinkUrl,
		CategoryId: linkRequest.CategoryId,
	}

	insertedId, err := h.service.Create(r.Context(), link)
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

	var linkUpdatedRequest models.CreateOrUpdateLinkRequest
	if err := customjson.ReadBodyRequest(r, &linkUpdatedRequest); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	linkUpdated := &models.Link{
		Name:       linkUpdatedRequest.Name,
		LinkUrl:    linkUpdatedRequest.LinkUrl,
		CategoryId: linkUpdatedRequest.CategoryId,
	}

	link, err := h.service.Update(r.Context(), linkUpdated, int32(convertedLinkId))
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
