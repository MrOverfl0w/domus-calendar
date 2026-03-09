package recipes

type Repository interface {
	Create(recipe *Recipe) error
	FindByID(id string) (*Recipe, error)
	FindAll() ([]*Recipe, error)
	Update(recipe *Recipe) error
	Delete(id string) error
}
