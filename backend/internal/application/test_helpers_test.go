package application

import (
	"domus-calendar/backend/internal/domain/calendar"
	"domus-calendar/backend/internal/domain/mealplans"
	"domus-calendar/backend/internal/domain/members"
	"domus-calendar/backend/internal/domain/products"
	"domus-calendar/backend/internal/domain/recipes"
	"domus-calendar/backend/internal/domain/shoppinglist"
)

type fakeMemberRepo struct{ items []*members.Member }
type fakeEventRepo struct{ items []*calendar.Event }
type fakeProductRepo struct{ items map[string]*products.Product }
type fakeShoppingRepo struct{ items []*shoppinglist.ShoppingList }
type fakeRecipeRepo struct{ items map[string]*recipes.Recipe }
type fakeMealPlanRepo struct{ items []*mealplans.MealPlan }

func (r *fakeMemberRepo) Create(m *members.Member) error              { r.items = append(r.items, m); return nil }
func (r *fakeMemberRepo) FindByID(id string) (*members.Member, error) { return nil, nil }
func (r *fakeMemberRepo) FindAll() ([]*members.Member, error)         { return r.items, nil }
func (r *fakeMemberRepo) Update(m *members.Member) error              { return nil }
func (r *fakeMemberRepo) Delete(id string) error                      { return nil }

func (r *fakeEventRepo) Create(e *calendar.Event) error              { r.items = append(r.items, e); return nil }
func (r *fakeEventRepo) FindByID(id string) (*calendar.Event, error) { return nil, nil }
func (r *fakeEventRepo) FindAll() ([]*calendar.Event, error)         { return r.items, nil }
func (r *fakeEventRepo) Update(e *calendar.Event) error              { return nil }
func (r *fakeEventRepo) Delete(id string) error                      { return nil }

func (r *fakeProductRepo) Create(p *products.Product) error              { r.items[p.ID] = p; return nil }
func (r *fakeProductRepo) FindByID(id string) (*products.Product, error) { return r.items[id], nil }
func (r *fakeProductRepo) FindAll() ([]*products.Product, error) {
	out := []*products.Product{}
	for _, item := range r.items {
		out = append(out, item)
	}
	return out, nil
}
func (r *fakeProductRepo) Update(p *products.Product) error { r.items[p.ID] = p; return nil }
func (r *fakeProductRepo) Delete(id string) error           { return nil }

func (r *fakeShoppingRepo) Create(s *shoppinglist.ShoppingList) error {
	r.items = append(r.items, s)
	return nil
}
func (r *fakeShoppingRepo) FindByID(id string) (*shoppinglist.ShoppingList, error) { return nil, nil }
func (r *fakeShoppingRepo) FindAll() ([]*shoppinglist.ShoppingList, error)         { return r.items, nil }
func (r *fakeShoppingRepo) Update(s *shoppinglist.ShoppingList) error              { return nil }
func (r *fakeShoppingRepo) Delete(id string) error                                 { return nil }

func (r *fakeRecipeRepo) Create(recipe *recipes.Recipe) error {
	r.items[recipe.ID] = recipe
	return nil
}
func (r *fakeRecipeRepo) FindByID(id string) (*recipes.Recipe, error) { return r.items[id], nil }
func (r *fakeRecipeRepo) FindAll() ([]*recipes.Recipe, error)         { return nil, nil }
func (r *fakeRecipeRepo) Update(recipe *recipes.Recipe) error         { return nil }
func (r *fakeRecipeRepo) Delete(id string) error                      { return nil }

func (r *fakeMealPlanRepo) Create(plan *mealplans.MealPlan) error {
	r.items = append(r.items, plan)
	return nil
}
func (r *fakeMealPlanRepo) FindByID(id string) (*mealplans.MealPlan, error) { return nil, nil }
func (r *fakeMealPlanRepo) FindAll() ([]*mealplans.MealPlan, error)         { return r.items, nil }
func (r *fakeMealPlanRepo) Update(plan *mealplans.MealPlan) error           { return nil }
func (r *fakeMealPlanRepo) Delete(id string) error                          { return nil }
