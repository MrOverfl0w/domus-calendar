package mealplans

type Repository interface {
	Create(plan *MealPlan) error
	FindByID(id string) (*MealPlan, error)
	FindAll() ([]*MealPlan, error)
	Update(plan *MealPlan) error
	Delete(id string) error
}
