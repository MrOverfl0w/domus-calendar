package application

import "domus-calendar/backend/internal/domain/products"

type ProductService struct{ repo products.Repository }

func NewProductService(repo products.Repository) *ProductService { return &ProductService{repo: repo} }

func (s *ProductService) Create(input *products.Product) error  { return s.repo.Create(input) }
func (s *ProductService) FindAll() ([]*products.Product, error) { return s.repo.FindAll() }
func (s *ProductService) Update(input *products.Product) error  { return s.repo.Update(input) }
func (s *ProductService) Delete(id string) error                { return s.repo.Delete(id) }
