package models

type Links struct {
	Base
	Name       string `json:"name"`
	CategoryId int64  `json:"categoryId"`
}
