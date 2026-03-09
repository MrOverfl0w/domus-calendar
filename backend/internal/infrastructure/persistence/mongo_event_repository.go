package persistence

import (
	"domus-calendar/backend/internal/domain/calendar"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoEventRepository struct{ base mongoBase }

func NewMongoEventRepository(db *mongo.Database) *MongoEventRepository {
	return &MongoEventRepository{base: newMongoBase(db, "events")}
}

func (r *MongoEventRepository) Create(event *calendar.Event) error { return r.base.create(event) }

func (r *MongoEventRepository) FindByID(id string) (*calendar.Event, error) {
	var out calendar.Event
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoEventRepository) FindAll() ([]*calendar.Event, error) {
	var out []*calendar.Event
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoEventRepository) Update(event *calendar.Event) error {
	return r.base.update(event.ID, event)
}
func (r *MongoEventRepository) Delete(id string) error { return r.base.delete(id) }
