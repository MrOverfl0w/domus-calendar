package recipes

type Ingredient struct {
	ProductID   string `bson:"productId" json:"productId"`
	RequiredQty int    `bson:"requiredQty" json:"requiredQty"`
}

type Recipe struct {
	ID           string       `bson:"id" json:"id"`
	Title        string       `bson:"title" json:"title"`
	Ingredients  []Ingredient `bson:"ingredients" json:"ingredients"`
	Instructions string       `bson:"instructions" json:"instructions"`
}
