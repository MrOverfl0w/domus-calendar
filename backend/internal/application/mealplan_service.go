package application

import (
	"fmt"

	"domus-calendar/backend/internal/domain/mealplans"
	"domus-calendar/backend/internal/domain/recipes"
)

type MealPlanService struct {
	repo       mealplans.Repository
	recipeRepo recipes.Repository
}

func NewMealPlanService(repo mealplans.Repository, recipeRepo recipes.Repository) *MealPlanService {
	return &MealPlanService{repo: repo, recipeRepo: recipeRepo}
}

func (s *MealPlanService) Create(input *mealplans.MealPlan) error {
	allRecipeIDs := append([]string{}, input.Breakfast...)
	allRecipeIDs = append(allRecipeIDs, input.Lunch...)
	allRecipeIDs = append(allRecipeIDs, input.Dinner...)
	allRecipeIDs = append(allRecipeIDs, input.Snack...)

	for _, recipeID := range allRecipeIDs {
		r, err := s.recipeRepo.FindByID(recipeID)
		if err != nil {
			return err
		}
		if r == nil {
			return fmt.Errorf("recipe %s not found", recipeID)
		}
	}

	return s.repo.Create(input)
}

func (s *MealPlanService) Update(input *mealplans.MealPlan) error {
	allRecipeIDs := append([]string{}, input.Breakfast...)
	allRecipeIDs = append(allRecipeIDs, input.Lunch...)
	allRecipeIDs = append(allRecipeIDs, input.Dinner...)
	allRecipeIDs = append(allRecipeIDs, input.Snack...)

	for _, recipeID := range allRecipeIDs {
		r, err := s.recipeRepo.FindByID(recipeID)
		if err != nil {
			return err
		}
		if r == nil {
			return fmt.Errorf("recipe %s not found", recipeID)
		}
	}

	return s.repo.Update(input)
}

func (s *MealPlanService) FindAll() ([]*mealplans.MealPlan, error) { return s.repo.FindAll() }
func (s *MealPlanService) Delete(id string) error                  { return s.repo.Delete(id) }
