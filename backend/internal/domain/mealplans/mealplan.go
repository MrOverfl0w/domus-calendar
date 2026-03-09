package mealplans

type MealPlan struct {
	ID        string   `bson:"id" json:"id"`
	Date      string   `bson:"date" json:"date"`
	Breakfast []string `bson:"breakfast" json:"breakfast"`
	Lunch     []string `bson:"lunch" json:"lunch"`
	Dinner    []string `bson:"dinner" json:"dinner"`
	Snack     []string `bson:"snack" json:"snack"`
}
