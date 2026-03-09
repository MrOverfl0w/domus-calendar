package persistence

import (
	"domus-calendar/backend/internal/domain/products"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoProductRepository struct{ base mongoBase }

func NewMongoProductRepository(db *mongo.Database) *MongoProductRepository {
	return &MongoProductRepository{base: newMongoBase(db, "products")}
}

func (r *MongoProductRepository) Create(product *products.Product) error {
	return r.base.create(product)
}

func (r *MongoProductRepository) FindByID(id string) (*products.Product, error) {
	var out products.Product
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoProductRepository) FindAll() ([]*products.Product, error) {
	var out []*products.Product
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoProductRepository) Update(product *products.Product) error {
	return r.base.update(product.ID, product)
}
func (r *MongoProductRepository) Delete(id string) error { return r.base.delete(id) }
