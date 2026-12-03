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

type CategoriesHandler struct {
	service models.CategoriesOutput
}

func NewCategoriesHandler(service models.CategoriesInput) *CategoriesHandler {
	return &CategoriesHandler{
		service: service,
	}
}

func RegisterCategoriesRoutes(router *chi.Mux, handler *CategoriesHandler) {
	router.Get("/categories", handler.GetAll)
	router.Post("/categories", handler.Create)
	router.Put("/categories/:id", handler.Update)
	router.Delete("/categories/:id", handler.Delete)
}

func (h *CategoriesHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	category, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Categories fetched correctly!", category)
}

func (h *CategoriesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var category models.Categories
	if err := customjson.Read(r, &category); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	insertedId, err := h.service.Create(r.Context(), &category)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusCreated, "Category created successfully!", map[string]int64{"id": insertedId})
}

func (h *CategoriesHandler) Update(w http.ResponseWriter, r *http.Request) {
	stringCategoryId := r.PathValue("id")
	convertedCategoryId, status, err := utils.ConvertParamsIdToInt(stringCategoryId)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), status)
		return
	}

	var categoryUpdated models.Categories
	if err := customjson.Read(r, &categoryUpdated); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	category, err := h.service.Update(r.Context(), &categoryUpdated, int32(convertedCategoryId))
	if err != nil {
		log.Println(err)

		if err == sql.ErrNoRows {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Category updated successfully!", category)
}

func (h *CategoriesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	stringCategoryId := r.PathValue("id")
	convertedCategoryId, status, err := utils.ConvertParamsIdToInt(stringCategoryId)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), status)
		return
	}

	err = h.service.Delete(r.Context(), int32(convertedCategoryId))
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusNoContent, "Category deleted successfully!", map[string]int{"id": convertedCategoryId})
}
