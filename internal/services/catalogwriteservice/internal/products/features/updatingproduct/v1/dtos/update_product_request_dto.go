package dtos

import uuid "github.com/satori/go.uuid"

// https://echo.labstack.com/guide/binding/

type UpdateProductRequestDto struct {
	ProductID   uuid.UUID `json:"-"           param:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	IsAvailable bool      `json:"isAvailable"`
	ImageUrl    string    `json:"imageUrl"`
	ShopId      string    `json:"shopId"`
	ShopName    string    `json:"shopName"`
}
