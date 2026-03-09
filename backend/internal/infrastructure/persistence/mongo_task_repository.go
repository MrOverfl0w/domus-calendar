package persistence

import (
	"domus-calendar/backend/internal/domain/tasks"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoTaskRepository struct{ base mongoBase }

func NewMongoTaskRepository(db *mongo.Database) *MongoTaskRepository {
	return &MongoTaskRepository{base: newMongoBase(db, "tasks")}
}

func (r *MongoTaskRepository) Create(task *tasks.Task) error { return r.base.create(task) }

func (r *MongoTaskRepository) FindByID(id string) (*tasks.Task, error) {
	var out tasks.Task
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoTaskRepository) FindAll() ([]*tasks.Task, error) {
	var out []*tasks.Task
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoTaskRepository) Update(task *tasks.Task) error { return r.base.update(task.ID, task) }
func (r *MongoTaskRepository) Delete(id string) error        { return r.base.delete(id) }
