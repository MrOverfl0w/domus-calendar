package http

import (
	"domus-calendar/backend/internal/infrastructure/http/handlers"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Auth         *handlers.AuthHandler
	Members      *handlers.MemberHandler
	Calendar     *handlers.CalendarHandler
	Tasks        *handlers.TaskHandler
	Lists        *handlers.ListHandler
	Products     *handlers.ProductHandler
	ShoppingList *handlers.ShoppingListHandler
	Recipes      *handlers.RecipeHandler
	MealPlans    *handlers.MealPlanHandler
	Authz        gin.HandlerFunc
}

func NewRouter(deps Dependencies) *gin.Engine {
	r := gin.Default()

	r.POST("/api/auth/login", deps.Auth.Login)

	api := r.Group("/api")
	api.Use(deps.Authz)
	{
		registerCRUD(api, "/members", deps.Members.List, deps.Members.Create, deps.Members.Update, deps.Members.Delete)
		registerCRUD(api, "/events", deps.Calendar.List, deps.Calendar.Create, deps.Calendar.Update, deps.Calendar.Delete)
		registerCRUD(api, "/tasks", deps.Tasks.List, deps.Tasks.Create, deps.Tasks.Update, deps.Tasks.Delete)
		registerCRUD(api, "/lists", deps.Lists.List, deps.Lists.Create, deps.Lists.Update, deps.Lists.Delete)
		registerCRUD(api, "/products", deps.Products.List, deps.Products.Create, deps.Products.Update, deps.Products.Delete)
		registerCRUD(api, "/shopping-list", deps.ShoppingList.List, deps.ShoppingList.Create, deps.ShoppingList.Update, deps.ShoppingList.Delete)
		registerCRUD(api, "/recipes", deps.Recipes.List, deps.Recipes.Create, deps.Recipes.Update, deps.Recipes.Delete)

		api.POST("/shopping-list/autopopulate", deps.ShoppingList.AutoPopulate)
		api.POST("/recipes/:id/prepare", deps.Recipes.Prepare)
		api.GET("/meal-plans", deps.MealPlans.List)
		api.POST("/meal-plans", deps.MealPlans.Create)
		api.PUT("/meal-plans/:id", deps.MealPlans.Update)
		api.DELETE("/meal-plans/:id", deps.MealPlans.Delete)
	}

	return r
}

func registerCRUD(group *gin.RouterGroup, base string, list, create, update, remove gin.HandlerFunc) {
	group.GET(base, list)
	group.POST(base, create)
	group.PUT(base+"/:id", update)
	group.DELETE(base+"/:id", remove)
}
