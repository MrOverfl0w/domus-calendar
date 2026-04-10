package application

import "domus-calendar/backend/internal/domain/lists"

type ListService struct{ repo lists.Repository }

func NewListService(repo lists.Repository) *ListService { return &ListService{repo: repo} }

func (s *ListService) Create(input *lists.List) error  { return s.repo.Create(input) }
func (s *ListService) FindAll() ([]*lists.List, error) { return s.repo.FindAll() }
func (s *ListService) Update(input *lists.List) error  { return s.repo.Update(input) }
func (s *ListService) Delete(id string) error          { return s.repo.Delete(id) }
