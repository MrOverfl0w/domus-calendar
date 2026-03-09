package persistence

import (
	"domus-calendar/backend/internal/domain/shoppinglist"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoShoppingListRepository struct{ base mongoBase }

func NewMongoShoppingListRepository(db *mongo.Database) *MongoShoppingListRepository {
	return &MongoShoppingListRepository{base: newMongoBase(db, "shopping_lists")}
}

func (r *MongoShoppingListRepository) Create(list *shoppinglist.ShoppingList) error {
	return r.base.create(list)
}

func (r *MongoShoppingListRepository) FindByID(id string) (*shoppinglist.ShoppingList, error) {
	var out shoppinglist.ShoppingList
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoShoppingListRepository) FindAll() ([]*shoppinglist.ShoppingList, error) {
	var out []*shoppinglist.ShoppingList
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoShoppingListRepository) Update(list *shoppinglist.ShoppingList) error {
	return r.base.update(list.ID, list)
}
func (r *MongoShoppingListRepository) Delete(id string) error { return r.base.delete(id) }
