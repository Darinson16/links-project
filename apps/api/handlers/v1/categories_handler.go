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

type CategoriesHandler struct {
	service models.CategoryOutput
}

func NewCategoriesHandler(service models.CategoryOutput) *CategoriesHandler {
	return &CategoriesHandler{
		service: service,
	}
}

func RegisterCategoriesRoutes(router chi.Router, handler *CategoriesHandler) {
	router.Get("/categories", handler.GetAll)
	router.Post("/categories", handler.Create)
	router.Put("/categories/{id}", handler.Update)
	router.Delete("/categories/{id}", handler.Delete)
}

func (h *CategoriesHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categoriesArray := []models.Category{}
	categories, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong bringing the categories from the database.", err.Error())
		return
	}

	if len(*categories) > 0 {
		categoriesArray = *categories
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Categories fetched correctly!", categoriesArray)
}

func (h *CategoriesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var categoryRequest models.CreateOrUpdateCategoryRequest
	if err := customjson.ReadBodyRequest(r, &categoryRequest); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	category := &models.Category{
		Name: categoryRequest.Name,
	}

	insertedId, err := h.service.Create(r.Context(), category)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong creating the category. Try again later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusCreated, "Category created successfully!", map[string]int64{"id": insertedId})
}

func (h *CategoriesHandler) Update(w http.ResponseWriter, r *http.Request) {
	stringCategoryId := r.PathValue("id")
	convertedCategoryId, status, err := utils.ConvertParamsIdToInt(stringCategoryId)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, status, "There was something wrong converting the id.", err.Error())
		return
	}

	var categoryUpdatedRequest models.CreateOrUpdateCategoryRequest
	if err := customjson.ReadBodyRequest(r, &categoryUpdatedRequest); err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusBadRequest, "There was something wrong reading the body", err.Error())
		return
	}

	categoryUpdated := &models.Category{
		Name: categoryUpdatedRequest.Name,
	}

	category, err := h.service.Update(r.Context(), categoryUpdated, int32(convertedCategoryId))
	if err != nil {
		log.Println(err)

		if err == sql.ErrNoRows {
			customjson.WriteErrorResponse(w, r, http.StatusNotFound, "This category does not exist in the database.", err.Error())
			return
		}

		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was something wrong updating this category. Try later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Category updated successfully!", category)
}

func (h *CategoriesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	stringCategoryId := r.PathValue("id")
	convertedCategoryId, status, err := utils.ConvertParamsIdToInt(stringCategoryId)
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, status, "There was something wrong converting the id.", err.Error())
		return
	}

	err = h.service.Delete(r.Context(), int32(convertedCategoryId))
	if err != nil {
		log.Println(err)
		customjson.WriteErrorResponse(w, r, http.StatusInternalServerError, "There was someting wrong deleting this link. Try again later!", err.Error())
		return
	}

	customjson.WriteSuccessResponse(w, r, http.StatusOK, "Category deleted successfully!", map[string]int{"CategoryId": convertedCategoryId})
}
