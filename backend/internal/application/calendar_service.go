package application

import (
	"domus-calendar/backend/internal/domain/calendar"
)

type CalendarService struct{ repo calendar.Repository }

func NewCalendarService(repo calendar.Repository) *CalendarService {
	return &CalendarService{repo: repo}
}

func (s *CalendarService) Create(input *calendar.Event) error  { return s.repo.Create(input) }
func (s *CalendarService) FindAll() ([]*calendar.Event, error) { return s.repo.FindAll() }
func (s *CalendarService) Update(input *calendar.Event) error  { return s.repo.Update(input) }
func (s *CalendarService) Delete(id string) error              { return s.repo.Delete(id) }
