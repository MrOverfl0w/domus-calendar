package products

type Product struct {
	ID                string `bson:"id" json:"id"`
	Name              string `bson:"name" json:"name"`
	Quantity          int    `bson:"quantity" json:"quantity"`
	ExpirationDate    string `bson:"expirationDate,omitempty" json:"expirationDate,omitempty"`
	RecurrentShopping bool   `bson:"recurrentShopping" json:"recurrentShopping"`
	InStock           bool   `bson:"inStock" json:"inStock"`
}
