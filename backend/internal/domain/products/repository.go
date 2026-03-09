package products

type Repository interface {
	Create(product *Product) error
	FindByID(id string) (*Product, error)
	FindAll() ([]*Product, error)
	Update(product *Product) error
	Delete(id string) error
}
