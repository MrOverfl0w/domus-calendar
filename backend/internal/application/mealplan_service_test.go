package application

import (
	"testing"

	"domus-calendar/backend/internal/domain/mealplans"
	"domus-calendar/backend/internal/domain/recipes"
)

func TestMealPlanValidateRecipeIDs(t *testing.T) {
	recipeRepo := &fakeRecipeRepo{items: map[string]*recipes.Recipe{
		"r1": {ID: "r1", Title: "Soup"},
	}}
	mealRepo := &fakeMealPlanRepo{}
	svc := NewMealPlanService(mealRepo, recipeRepo)

	err := svc.Create(&mealplans.MealPlan{Date: "2026-03-08", Breakfast: []string{"r1"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = svc.Create(&mealplans.MealPlan{Date: "2026-03-09", Lunch: []string{"missing"}})
	if err == nil {
		t.Fatalf("expected validation error for missing recipe")
	}
}