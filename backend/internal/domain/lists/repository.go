package lists

type Repository interface {
	Create(list *List) error
	FindByID(id string) (*List, error)
	FindAll() ([]*List, error)
	Update(list *List) error
	Delete(id string) error
}
