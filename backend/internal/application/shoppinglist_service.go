package application

import (
	"domus-calendar/backend/internal/domain/products"
	"domus-calendar/backend/internal/domain/shoppinglist"
)

type ShoppingListService struct {
	repo        shoppinglist.Repository
	productRepo products.Repository
}

func NewShoppingListService(repo shoppinglist.Repository, productRepo products.Repository) *ShoppingListService {
	return &ShoppingListService{repo: repo, productRepo: productRepo}
}

func (s *ShoppingListService) Create(input *shoppinglist.ShoppingList) error {
	return s.repo.Create(input)
}
func (s *ShoppingListService) FindAll() ([]*shoppinglist.ShoppingList, error) {
	return s.repo.FindAll()
}
func (s *ShoppingListService) Update(input *shoppinglist.ShoppingList) error {
	return s.repo.Update(input)
}
func (s *ShoppingListService) Delete(id string) error { return s.repo.Delete(id) }

func (s *ShoppingListService) AutoPopulateOutOfStock() (*shoppinglist.ShoppingList, error) {
	all, err := s.productRepo.FindAll()
	if err != nil {
		return nil, err
	}

	list := &shoppinglist.ShoppingList{ProductIDs: []string{}, ManualAdded: []string{}}
	for _, p := range all {
		if p.RecurrentShopping && !p.InStock {
			list.ProductIDs = append(list.ProductIDs, p.ID)
		}
	}

	if err := s.repo.Create(list); err != nil {
		return nil, err
	}
	return list, nil
}