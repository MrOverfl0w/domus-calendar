package application

import "domus-calendar/backend/internal/domain/tasks"

type TaskService struct{ repo tasks.Repository }

func NewTaskService(repo tasks.Repository) *TaskService { return &TaskService{repo: repo} }

func (s *TaskService) Create(input *tasks.Task) error  { return s.repo.Create(input) }
func (s *TaskService) FindAll() ([]*tasks.Task, error) { return s.repo.FindAll() }
func (s *TaskService) Update(input *tasks.Task) error  { return s.repo.Update(input) }
func (s *TaskService) Delete(id string) error          { return s.repo.Delete(id) }
