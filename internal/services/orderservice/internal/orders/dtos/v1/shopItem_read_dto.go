package dtosV1

type ShopItemReadDto struct {
	ProductId   string  `json:"productId"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Quantity    uint64  `json:"quantity"`
	Price       float64 `json:"price"`
	ImageUrl    string  `json:"imageUrl"`
	ShopId      string  `json:"shopId"`
	ShopName    string  `json:"shopName"`
}
