package persistence

import (
	"domus-calendar/backend/internal/domain/mealplans"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoMealPlanRepository struct{ base mongoBase }

func NewMongoMealPlanRepository(db *mongo.Database) *MongoMealPlanRepository {
	return &MongoMealPlanRepository{base: newMongoBase(db, "meal_plans")}
}

func (r *MongoMealPlanRepository) Create(plan *mealplans.MealPlan) error { return r.base.create(plan) }

func (r *MongoMealPlanRepository) FindByID(id string) (*mealplans.MealPlan, error) {
	var out mealplans.MealPlan
	if err := r.base.findByID(id, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, nil
	}
	return &out, nil
}

func (r *MongoMealPlanRepository) FindAll() ([]*mealplans.MealPlan, error) {
	var out []*mealplans.MealPlan
	if err := r.base.findAll(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MongoMealPlanRepository) Update(plan *mealplans.MealPlan) error {
	return r.base.update(plan.ID, plan)
}
func (r *MongoMealPlanRepository) Delete(id string) error { return r.base.delete(id) }
