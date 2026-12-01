package models

type Categories struct {
	Base
	Name string `json:"name"`
}

type CategoriesOutput interface {
	BaseOutput[Categories]
}

type CategoriesInput interface {
	BaseInput[Categories]
}
