package models

type Link struct {
	Base
	Name       string `json:"name"`
	LinkUrl    string `json:"linkUrl"`
	CategoryId int64  `json:"categoryId"`
}

type CreateOrUpdateLinkRequest struct {
	Name       string `json:"name"`
	LinkUrl    string `json:"linkUrl"`
	CategoryId int64  `json:"categoryId"`
}

type LinkOutput interface {
	BaseOutput[Link]
}

type LinkInput interface {
	BaseInput[Link]
}
