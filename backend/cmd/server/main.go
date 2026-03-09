package main

import (
	"context"
	"log"
	"time"

	"domus-calendar/backend/internal/application"
	"domus-calendar/backend/internal/infrastructure/auth"
	httpadapter "domus-calendar/backend/internal/infrastructure/http"
	"domus-calendar/backend/internal/infrastructure/http/handlers"
	"domus-calendar/backend/internal/infrastructure/persistence"
	"domus-calendar/backend/pkg/config"

	"github.com/gin-contrib/cors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("mongo connect failed: %v", err)
	}

	db := mongoClient.Database(cfg.MongoDBName)

	memberRepo := persistence.NewMongoMemberRepository(db)
	eventRepo := persistence.NewMongoEventRepository(db)
	taskRepo := persistence.NewMongoTaskRepository(db)
	listRepo := persistence.NewMongoListRepository(db)
	productRepo := persistence.NewMongoProductRepository(db)
	shoppingListRepo := persistence.NewMongoShoppingListRepository(db)
	recipeRepo := persistence.NewMongoRecipeRepository(db)
	mealPlanRepo := persistence.NewMongoMealPlanRepository(db)

	memberService := application.NewMemberService(memberRepo, eventRepo)
	calendarService := application.NewCalendarService(eventRepo)
	taskService := application.NewTaskService(taskRepo)
	listService := application.NewListService(listRepo)
	productService := application.NewProductService(productRepo)
	shoppingListService := application.NewShoppingListService(shoppingListRepo, productRepo)
	recipeService := application.NewRecipeService(recipeRepo, productRepo)
	mealPlanService := application.NewMealPlanService(mealPlanRepo, recipeRepo)

	jwtManager := auth.NewJWTManager(cfg.JWTSecret)

	router := httpadapter.NewRouter(httpadapter.Dependencies{
		Auth:         handlers.NewAuthHandler(jwtManager),
		Members:      handlers.NewMemberHandler(memberService),
		Calendar:     handlers.NewCalendarHandler(calendarService),
		Tasks:        handlers.NewTaskHandler(taskService),
		Lists:        handlers.NewListHandler(listService),
		Products:     handlers.NewProductHandler(productService),
		ShoppingList: handlers.NewShoppingListHandler(shoppingListService),
		Recipes:      handlers.NewRecipeHandler(recipeService),
		MealPlans:    handlers.NewMealPlanHandler(mealPlanService),
		Authz:        jwtManager.Middleware(),
	})

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
