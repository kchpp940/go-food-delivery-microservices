package dtosV1

import uuid "github.com/satori/go.uuid"

type ShopItemReadDto struct {
	ProductId   uuid.UUID `json:"productId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Quantity    uint64    `json:"quantity"`
	Price       float64   `json:"price"`
}
