package application

import (
	"errors"

	"domus-calendar/backend/internal/domain/products"
	"domus-calendar/backend/internal/domain/recipes"
)

type RecipeService struct {
	repo        recipes.Repository
	productRepo products.Repository
}

func NewRecipeService(repo recipes.Repository, productRepo products.Repository) *RecipeService {
	return &RecipeService{repo: repo, productRepo: productRepo}
}

func (s *RecipeService) Create(input *recipes.Recipe) error  { return s.repo.Create(input) }
func (s *RecipeService) FindAll() ([]*recipes.Recipe, error) { return s.repo.FindAll() }
func (s *RecipeService) Update(input *recipes.Recipe) error   { return s.repo.Update(input) }
func (s *RecipeService) Delete(id string) error              { return s.repo.Delete(id) }

func (s *RecipeService) Prepare(recipeID string, req PrepareRecipeRequest) error {
	recipe, err := s.repo.FindByID(recipeID)
	if err != nil {
		return err
	}
	if recipe == nil {
		return errors.New("recipe not found")
	}

	for _, adj := range req.Adjustments {
		product, err := s.productRepo.FindByID(adj.ProductID)
		if err != nil {
			return err
		}
		if product == nil {
			continue
		}

		if adj.ApplyReduction {
			product.Quantity -= adj.ReduceBy
			if product.Quantity < 0 {
				product.Quantity = 0
			}
		}

		if product.Quantity == 0 || adj.MarkOutOfStock {
			product.InStock = false
		}

		if err := s.productRepo.Update(product); err != nil {
			return err
		}
	}
	return nil
}