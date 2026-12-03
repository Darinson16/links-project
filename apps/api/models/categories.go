package models

type Category struct {
	Base
	Name string `json:"name"`
}

type CreateOrUpdateCategoryRequest struct {
	Name string `json:"name"`
}

type CategoryOutput interface {
	BaseOutput[Category]
}

type CategoryInput interface {
	BaseInput[Category]
}
