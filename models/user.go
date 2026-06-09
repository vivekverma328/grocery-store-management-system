package models

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name" validate:"required,min=2"`
	Age  int    `json:"age" validate:"required,gt=0,lte=120"`
}
