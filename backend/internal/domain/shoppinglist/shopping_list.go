package shoppinglist

type ShoppingList struct {
	ID          string   `bson:"id" json:"id"`
	ProductIDs  []string `bson:"productIds" json:"productIds"`
	ManualAdded []string `bson:"manualAdded" json:"manualAdded"`
}
