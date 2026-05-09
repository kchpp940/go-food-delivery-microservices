package read_models

import uuid "github.com/satori/go.uuid"

type ShopItemReadModel struct {
	ProductId   uuid.UUID `json:"productId,omitempty" bson:"productId,omitempty"`
	Title       string    `json:"title,omitempty"       bson:"title,omitempty"`
	Description string    `json:"description,omitempty" bson:"description,omitempty"`
	Quantity    uint64    `json:"quantity,omitempty"    bson:"quantity,omitempty"`
	Price       float64   `json:"price,omitempty"       bson:"price,omitempty"`
}

func NewShopItemReadModel(productId uuid.UUID, title string, description string, quantity uint64, price float64) *ShopItemReadModel {
	return &ShopItemReadModel{ProductId: productId, Title: title, Description: description, Quantity: quantity, Price: price}
}
