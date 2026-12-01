package models

type Links struct {
	Base
	Name       string `json:"name"`
	LinkUrl    string `json:"linkUrl"`
	CategoryId int64  `json:"categoryId"`
}

type LinksOutput interface {
	BaseOutput[Links]
}

type LinksInput interface {
	BaseInput[Links]
}
