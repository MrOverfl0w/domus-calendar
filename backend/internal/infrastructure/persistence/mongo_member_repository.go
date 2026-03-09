package persistence

import (
	"domus-calendar/backend/internal/domain/members"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoMemberRepository struct{ base mongoBase }

func NewMongoMemberRepository(db *mongo.Database) *MongoMemberRepository {
	return &MongoMemberRepository{base: newMongoBase(db, "members")}
}

func (r *MongoMemberRepository) Create(member *members.Member) error { return r.base.create(member) }

func (r *MongoMemberRepository) FindByID(id string) (*members.Member, error) {
	var out members.Member
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoMemberRepository) FindAll() ([]*members.Member, error) {
	var out []*members.Member
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoMemberRepository) Update(member *members.Member) error {
	return r.base.update(member.ID, member)
}
func (r *MongoMemberRepository) Delete(id string) error { return r.base.delete(id) }
