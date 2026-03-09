package persistence

import (
	"domus-calendar/backend/internal/domain/lists"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoListRepository struct{ base mongoBase }

func NewMongoListRepository(db *mongo.Database) *MongoListRepository {
	return &MongoListRepository{base: newMongoBase(db, "lists")}
}

func (r *MongoListRepository) Create(list *lists.List) error { return r.base.create(list) }

func (r *MongoListRepository) FindByID(id string) (*lists.List, error) {
	var out lists.List
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoListRepository) FindAll() ([]*lists.List, error) {
	var out []*lists.List
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoListRepository) Update(list *lists.List) error { return r.base.update(list.ID, list) }
func (r *MongoListRepository) Delete(id string) error        { return r.base.delete(id) }
