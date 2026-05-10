package read_models

type ShopItemReadModel struct {
	ProductId   string  `json:"productId,omitempty"   bson:"productId,omitempty"`
	Title       string  `json:"title,omitempty"       bson:"title,omitempty"`
	Description string  `json:"description,omitempty" bson:"description,omitempty"`
	Quantity    uint64  `json:"quantity,omitempty"    bson:"quantity,omitempty"`
	Price       float64 `json:"price,omitempty"       bson:"price,omitempty"`
	ImageUrl    string  `json:"imageUrl,omitempty"    bson:"imageUrl,omitempty"`
	ShopId      string  `json:"shopId,omitempty"      bson:"shopId,omitempty"`
	ShopName    string  `json:"shopName,omitempty"    bson:"shopName,omitempty"`
}

func NewShopItemReadModel(
	productId string,
	title string,
	description string,
	quantity uint64,
	price float64,
	imageUrl string,
	shopId string,
	shopName string,
) *ShopItemReadModel {
	return &ShopItemReadModel{
		ProductId:   productId,
		Title:       title,
		Description: description,
		Quantity:    quantity,
		Price:       price,
		ImageUrl:    imageUrl,
		ShopId:      shopId,
		ShopName:    shopName,
	}
}
