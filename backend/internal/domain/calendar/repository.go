package calendar

type Repository interface {
	Create(event *Event) error
	FindByID(id string) (*Event, error)
	FindAll() ([]*Event, error)
	Update(event *Event) error
	Delete(id string) error
}
