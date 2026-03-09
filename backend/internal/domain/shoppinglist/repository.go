package shoppinglist

type Repository interface {
	Create(list *ShoppingList) error
	FindByID(id string) (*ShoppingList, error)
	FindAll() ([]*ShoppingList, error)
	Update(list *ShoppingList) error
	Delete(id string) error
}
