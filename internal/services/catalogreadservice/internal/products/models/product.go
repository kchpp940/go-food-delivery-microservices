package models

import (
	"time"
)

type Product struct {
	// we generate id ourselves because auto generate mongo string id column with type _id is not an uuid
	Id          string    `json:"id"                    bson:"_id,omitempty"`
	ProductId   string    `json:"productId"             bson:"productId"`
	Name        string    `json:"name,omitempty"        bson:"name,omitempty"`
	Description string    `json:"description,omitempty" bson:"description,omitempty"`
	Price       float64   `json:"price,omitempty"       bson:"price,omitempty"`
	IsAvailable bool      `json:"isAvailable,omitempty" bson:"isAvailable,omitempty"`
	ImageUrl    string    `json:"imageUrl,omitempty"    bson:"imageUrl,omitempty"`
	ShopId      string    `json:"shopId,omitempty"      bson:"shopId,omitempty"`
	ShopName    string    `json:"shopName,omitempty"    bson:"shopName,omitempty"`
	CreatedAt   time.Time `json:"createdAt,omitempty"   bson:"createdAt,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty"   bson:"updatedAt,omitempty"`
}

type ProductsList struct {
	TotalCount int64      `json:"totalCount" bson:"totalCount"`
	TotalPages int64      `json:"totalPages" bson:"totalPages"`
	Page       int64      `json:"page"       bson:"page"`
	Size       int64      `json:"size"       bson:"size"`
	Products   []*Product `json:"products"   bson:"products"`
}
