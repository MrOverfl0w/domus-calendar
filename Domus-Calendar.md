# 🏠 Domus Calendar — Project Specification

**Tagline:** *Simplify the day, strengthen the home.*

---

## 📌 Modules

1. Calendar

    - Events with colors based on assigned person(s).
    - Multi‑color events if multiple people are assigned.
    - Auto‑create birthday events for each household member and a reminder one week before.
    - Allow modification and deletion of auto‑generated events.
    - Backend: Golang + MongoDB models and endpoints.
    - Frontend: Vue.js components to display events in a calendar view.

2. Tasks

    - Daily chores with images/icons.
    - Group tasks by time of day (morning, afternoon, evening).
    - Optional due time.
    - Assign tasks to specific people.
    - Support non‑daily recurring tasks and one‑time tasks.
    - Backend: CRUD endpoints for tasks.
    - Frontend: Vue.js components grouped by time of day.

3. Tasks

    - Daily chores with images/icons.
    - Group tasks by time of day (morning, afternoon, evening).
    - Optional due time.
    - Assign tasks to specific people.
    - Support non‑daily recurring tasks and one‑time tasks.
    - Backend: CRUD endpoints for tasks.
    - Frontend: Vue.js components grouped by time of day.

4. Products

    - Product inventory with optional expiration date and quantity.
    - "Add to shopping list" button.
    - Checkbox for recurrent shopping.
    - Button to decrease quantity or mark product as out of stock.
    - Backend: Product model with expiration, quantity, and recurrent shopping fields.
    - Frontend: Vue.js components for product list and actions.

5. Shopping List

    - Autopopulate with products marked for recurrent shopping that are out of stock.
    - Allow manual addition of products.
    - If product does not exist, show popup form to create it.
    - Backend: Shopping list model linked to products.
    - Frontend: Vue.js components with auto‑population and manual add.

6. Recipes

    - Recipes use products from inventory.
    - "Prepared" button triggers popup confirmation:
      - Reduce product quantities based on recipe requirements.
      - Allow editing/unchecking of reductions.
      - Products with insufficient quantity are unchecked by default but can be marked out of stock.
      - Cancel option leaves inventory unchanged.
    - Indicate missing or insufficient products for a recipe.
    - Backend: Recipe model linked to products.
    - Frontend: Vue.js components with preparation workflow.

7. Meal Planning

    - Plan meals per day.
    - Divide day into Breakfast, Lunch, Dinner, and Snack.
    - Assign one or more recipes to each category.
    - Provide a week view.
    - Backend: Meal plan model linked to recipes.
    - Frontend: Vue.js components with daily and weekly views.

## 🔗 Integration Requirements

- **Backend** (Golang + Gin)

  - Hexagonal Architecture
  - REST API endpoints for each module.
  - Consistent data models and relationships.
  - JWT authentication.
  - CORS configured.
  - MongoDB collections per module.

- **Frontend** (Vue.js 3 + Composition API)

  - Unified dashboard with sidebar navigation.
  - Calendar, Tasks, Lists, Products, Shopping List, Recipes, Meal Planning views.
  - Responsive layout.
  - SCSS design tokens.
  - Consistent UI design.

## 📊 MongoDB Collections & Relationships

| Collection | Key Flieds | Relationships |
| --- | --- | --- |
| Members | memberId, name, birthday, color | Linked to Calendar (events), Tasks, Lists |
| Events | eventId,title,date,assignedMembers[], colors[], type | References Members (for birthdays, assignments) |
| Tasks | taskId, title, image, timeOfDay, dueTime, assignedMemberId, recurrence | References Members |
| Lists | listId, title, assignedMembers[], tasks[] | References Members, contains embedded checklist tasks |
| Products | productId, name, quantity, expirationDate, recurrentShopping, inStock | Linked to ShoppingList, Recipes |
| ShoppingList | shoppingList, Idproducts[], manualAdded[] | References Products |
| Recipes | recipeId, title, ingredients[] (productId, requiredQty), instructions | References Products, linked to MealPlanning |
| MealPlans | mealPlanId, date, breakfast[], lunch[], dinner[], snack[] | References Recipes |

## 🎨 Brand Identity

- App Name: Domus Calendar
- Tagline: Simplify the day, strengthen the home.

### Color Palette

- Primary: Deep Blue (#2C3E50) — trust, clarity.
- Secondary: Warm Orange (#F39C12) — energy, family warmth.
- Accent: Soft Green (#27AE60) — balance, success.
- Background: Light Gray (#F9F9F9).
- Text: Dark Gray (#333333).

### Typography

- Font Family: Inter or Roboto (sans‑serif).
- Headings: Bold, clean.
- Body: Medium weight.
- Labels: Light weight.

### Logo Concept

- A stylized house outline with a calendar grid inside.
- The house represents Domus (home).
- The calendar grid represents organization and clarity.
- Accent colors (orange/green) highlight active days or tasks.

### Design Principles

- Simplicity: Minimalist UI, clear spacing.
- Consistency: Shared SCSS variables across modules.
- Warmth: Colors and tagline emphasize family togetherness.
- Accessibility: High contrast, ARIA labels, keyboard navigation.

## 🎨 Style Guide Snippet (SCSS Variables)

``` Scss
// Colors
$color-background: #f9f9f9;
$color-primary: #2C3E50;
$color-secondary: #F39C12;
$color-accent: #27AE60;
$color-error: #d0021b;
$color-success: #7ed321;
$color-text: #333333;

// Typography
$font-family-base: 'Inter', 'Roboto', sans-serif;
$font-size-base: 16px;
$font-size-heading: 20px;
$font-size-small: 14px;

// Spacing
$spacing-xs: 8px;
$spacing-sm: 16px;
$spacing-md: 24px;
$spacing-lg: 32px;

// Borders & Shadows
$border-radius: 8px;
$box-shadow-card: 0 2px 6px rgba(0,0,0,0.1);

// Buttons
$button-primary-bg: $color-primary;
$button-primary-text: #ffffff;
$button-secondary-border: $color-primary;
$button-secondary-text: $color-primary;
```

## 🛠️ Backend Scaffold — Hexagonal Architecture

### 📂 Project Structure

```
/backend
 ├── cmd/
 │    └── server/              # Application entrypoint
 │         └── main.go
 ├── internal/
 │    ├── domain/              # Core business logic (Entities + Interfaces)
 │    │    ├── calendar/
 │    │    │    ├── event.go
 │    │    │    └── repository.go
 │    │    ├── tasks/
 │    │    │    ├── task.go
 │    │    │    └── repository.go
 │    │    ├── lists/
 │    │    ├── products/
 │    │    ├── shoppinglist/
 │    │    ├── recipes/
 │    │    └── mealplans/
 │    ├── application/         # Use cases (business services)
 │    │    ├── calendar_service.go
 │    │    ├── task_service.go
 │    │    └── ...
 │    ├── infrastructure/      # Adapters (DB, HTTP, Auth)
 │    │    ├── persistence/
 │    │    │    ├── mongo_event_repository.go
 │    │    │    ├── mongo_task_repository.go
 │    │    │    └── ...
 │    │    ├── http/
 │    │    │    ├── handlers/
 │    │    │    │    ├── calendar_handler.go
 │    │    │    │    ├── task_handler.go
 │    │    │    │    └── ...
 │    │    │    └── router.go
 │    │    └── auth/
 │    │         └── jwt.go
 ├── pkg/                      # Shared utilities (logging, config)
 │    ├── config/
 │    └── logger/
 └── go.mod
```

### 🔑 Principles

- Domain Layer: Pure business logic, no external dependencies.
- Application Layer: Use cases orchestrating domain logic.
- Infrastructure Layer: Adapters for MongoDB, HTTP, JWT, etc.
- Dependency Rule: Infrastructure depends on Application, Application depends on Domain. Domain depends on nothing.

### Example: Event Entity

``` Go
// internal/domain/calendar/event.go
package calendar

type Event struct {
    ID        string   `bson:"_id,omitempty" json:"id"`
    Title     string   `json:"title"`
    Date      string   `json:"date"`
    Members   []string `json:"members"`
    Colors    []string `json:"colors"`
    Type      string   `json:"type"`
}
```

### Example: Event Repository Interface

``` Go
// internal/domain/calendar/repository.go
package calendar

type EventRepository interface {
    Create(event *Event) error
    FindByID(id string) (*Event, error)
    FindAll() ([]*Event, error)
    Update(event *Event) error
    Delete(id string) error
}
```

### Example: MongoDB Adapter

``` Go
// internal/infrastructure/persistence/mongo_event_repository.go
package persistence

import (
    "context"
    "domus/internal/domain/calendar"
    "go.mongodb.org/mongo-driver/mongo"
)

type MongoEventRepository struct {
    collection *mongo.Collection
}

func NewMongoEventRepository(db *mongo.Database) *MongoEventRepository {
    return &MongoEventRepository{
        collection: db.Collection("events"),
    }
}

func (r *MongoEventRepository) Create(event *calendar.Event) error {
    _, err := r.collection.InsertOne(context.Background(), event)
    return err
}
```

## 🛠️ Frontend Scaffold — Vue.js 3 + Composition API

### 📂 Project Structure

```
/frontend
 ├── public/
 │    └── index.html
 ├── src/
 │    ├── assets/
 │    │    └── styles/
 │    │         └── _variables.scss
 │    ├── components/
 │    │    ├── Sidebar.vue
 │    │    ├── Dashboard.vue
 │    │    ├── CalendarView.vue
 │    │    ├── TasksView.vue
 │    │    ├── ListsView.vue
 │    │    ├── ProductsView.vue
 │    │    ├── ShoppingListView.vue
 │    │    ├── RecipesView.vue
 │    │    ├── MealPlanningView.vue
 │    │    └── subcomponents/
 │    │         ├── EventCard.vue
 │    │         ├── TaskCard.vue
 │    │         ├── ChecklistItem.vue
 │    │         ├── ProductCard.vue
 │    │         ├── ShoppingItem.vue
 │    │         ├── RecipeCard.vue
 │    │         ├── RecipePreparePopup.vue
 │    │         ├── DayPlan.vue
 │    │         ├── MealSlot.vue
 │    │         └── RecipeAssignment.vue
 │    ├── router/
 │    │    └── index.js
 │    ├── store/
 │    │    └── index.js
 │    ├── App.vue
 │    └── main.js
 └── package.json
```

### 🔑 Principles

- **Composition API** for state and lifecycle management.
- **Vue Router** for navigation between modules.
- **Vuex/Pinia** for global state (members, tasks, products, recipes).
- **SCSS variables** imported globally for consistent styling.
- **Responsive design** with grid/flex layouts.

### Example: CalendarView Component

```vue
<template>
  <div class="calendar-view">
    <EventCard
      v-for="event in events"
      :key="event.id"
      :event="event"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import EventCard from './subcomponents/EventCard.vue'
import axios from 'axios'

const events = ref([])

onMounted(async () => {
  const { data } = await axios.get('/api/events')
  events.value = data
})
</script>

<style scoped>
.calendar-view {
  display: grid;
  gap: $spacing-md;
}
</style>
```

## 🛠️ Step‑by‑Step Development Workflow

1. **Backend Setup** — Hexagonal scaffold, domain entities, repositories, adapters.

2. **Frontend Setup** — Vue project scaffold, router, store, SCSS integration.

3. **API Development** — REST endpoints for each module.

4. **Component Development** — Build views and subcomponents.

5. **Styling Integration** — Apply SCSS variables globally.

6. **Module Integration** — Recipes ↔ Products, MealPlans ↔ Recipes, ShoppingList ↔ Products, Calendar ↔ Members.

7. **Testing & Validation** — Backend unit tests, frontend component tests.

8. **Documentation** — README with setup, usage, branding.
