package v1

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type ProductDto struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	IsAvailable bool      `json:"isAvailable"`
	ImageUrl    string    `json:"imageUrl"`
	ShopId      uuid.UUID `json:"shopId"`
	ShopName    string    `json:"shopName"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
