package application

type IngredientAdjustment struct {
	ProductID      string `json:"productId"`
	ReduceBy       int    `json:"reduceBy"`
	MarkOutOfStock bool   `json:"markOutOfStock"`
	ApplyReduction bool   `json:"applyReduction"`
}

type PrepareRecipeRequest struct {
	Adjustments []IngredientAdjustment `json:"adjustments"`
}
