package persistence

import (
	"domus-calendar/backend/internal/domain/recipes"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRecipeRepository struct{ base mongoBase }

func NewMongoRecipeRepository(db *mongo.Database) *MongoRecipeRepository {
	return &MongoRecipeRepository{base: newMongoBase(db, "recipes")}
}

func (r *MongoRecipeRepository) Create(recipe *recipes.Recipe) error { return r.base.create(recipe) }

func (r *MongoRecipeRepository) FindByID(id string) (*recipes.Recipe, error) {
	var out recipes.Recipe
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoRecipeRepository) FindAll() ([]*recipes.Recipe, error) {
	var out []*recipes.Recipe
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoRecipeRepository) Update(recipe *recipes.Recipe) error {
	return r.base.update(recipe.ID, recipe)
}
func (r *MongoRecipeRepository) Delete(id string) error { return r.base.delete(id) }
