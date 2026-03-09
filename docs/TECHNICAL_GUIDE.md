# Domus Calendar - Technical Guide

## 1. Purpose and Scope
This document describes the implemented Domus Calendar solution from an engineering perspective.
It is intended for developers, DevOps, QA, and support teams.

Out of scope:
- External calendar sync (Google, Outlook, Apple, Cozi, Yahoo).
- Native mobile applications.

## 2. Solution Overview
Domus Calendar is a fullstack family organization platform with these domains:
- Members
- Calendar Events
- Tasks (chores and routines)
- Lists
- Products (inventory)
- Shopping List
- Recipes
- Meal Plans

The project follows:
- Backend: Go, Gin, MongoDB, JWT, CORS.
- Frontend: Vue 3, Composition API, Pinia, Vue Router, SCSS, Axios.

## 3. Architecture

### 3.1 Backend (Hexagonal)
Primary structure:
- `backend/cmd/server/main.go`: composition root and app startup.
- `backend/internal/domain/*`: entities and repository interfaces.
- `backend/internal/application/services.go`: use-case orchestration.
- `backend/internal/infrastructure/persistence/*`: Mongo adapters.
- `backend/internal/infrastructure/http/*`: handlers and routing.
- `backend/internal/infrastructure/auth/jwt.go`: token generation and middleware.
- `backend/pkg/config/config.go`: env-based configuration.

Dependency direction:
- Infrastructure -> Application -> Domain
- Domain has no infrastructure dependencies.

### 3.2 Frontend
Primary structure:
- `frontend/src/App.vue`: shell, global controls, initial bootstrap.
- `frontend/src/router/index.js`: module routing.
- `frontend/src/store/index.js`: central state, settings, rewards, data refresh.
- `frontend/src/components/*`: module pages.
- `frontend/src/components/subcomponents/*`: reusable view elements.
- `frontend/src/services/api.js`: Axios API client + auth bootstrap.
- `frontend/src/assets/styles/*`: design tokens and global styles.

## 4. Runtime Flow

### 4.1 Startup
1. Frontend mounts.
2. Store hydrates preferences from local storage (`domus.settings`, `domus.rewards`).
3. Frontend performs `POST /api/auth/login` with a local user ID.
4. API returns JWT.
5. Frontend sets `Authorization: Bearer <token>` and calls data endpoints.

### 4.2 Backend Request Lifecycle
1. Request enters Gin router.
2. JWT middleware validates bearer token for all `/api/*` routes except login.
3. Handler binds payload and calls service layer.
4. Service executes business rules and repository operations.
5. Handler returns JSON response.

## 5. API Contract (Current)
Base URL: `/api`

Authentication:
- `POST /auth/login`

CRUD modules:
- `GET/POST /members`, `PUT/DELETE /members/:id`
- `GET/POST /events`, `PUT/DELETE /events/:id`
- `GET/POST /tasks`, `PUT/DELETE /tasks/:id`
- `GET/POST /lists`, `PUT/DELETE /lists/:id`
- `GET/POST /products`, `PUT/DELETE /products/:id`
- `GET/POST /shopping-list`, `PUT/DELETE /shopping-list/:id`
- `GET/POST /recipes`, `PUT/DELETE /recipes/:id`
- `GET/POST /meal-plans`, `DELETE /meal-plans/:id`

Special endpoints:
- `POST /shopping-list/autopopulate`
- `POST /recipes/:id/prepare`

## 6. Core Business Rules
Implemented in `backend/internal/application/services.go`.

1. Member creation auto-generates:
- Birthday event.
- Birthday reminder 7 days before.

2. Shopping list autopopulate:
- Includes products where `recurrentShopping == true` and `inStock == false`.

3. Recipe prepare:
- Applies ingredient adjustments to products.
- Reduces quantity when requested.
- Marks out-of-stock when quantity reaches zero or explicit flag is set.

4. Meal plan validation:
- Rejects creation if any referenced recipe ID does not exist.

## 7. Data Model Summary
Mongo collections are aligned to module boundaries:
- `members`
- `events`
- `tasks`
- `lists`
- `products`
- `shopping_lists`
- `recipes`
- `meal_plans`

Entity IDs are stored as string `id` fields in domain models and API payloads.

## 8. Security and Access

Implemented:
- JWT bearer authentication for protected API routes.
- CORS enabled (`AllowOrigins: *`, standard methods and headers).

UI governance controls (frontend):
- Parental Lock setting disables key mutating actions.
- Sleep mode visual dimming based on configured hours.

Important note:
- Current login accepts any `userId` and returns a token (development profile).
- For production, replace with real identity provider and secure credential flow.

## 9. Frontend Feature Set (Current)

Module features:
- Calendar: day/week/month/schedule grouping, today jump, weather label cues.
- Tasks: grouped by period, completion action, star rewards.
- Lists: shared checklist rendering.
- Products: inventory tiles and stock visibility.
- Shopping List: autopopulate action.
- Recipes: prepare popup and inventory reduction flow.
- Meal Planning: daily meal-slot assignment.

Shared UX:
- Sidebar navigation.
- Responsive layout.
- Design tokens and reusable components.
- Persisted family settings and reward counters.

## 10. Configuration
Backend env vars:
- `PORT` (default `8080`)
- `MONGO_URI` (default `mongodb://localhost:27017`)
- `MONGO_DB` (default `domus_calendar`)
- `JWT_SECRET` (default `domus-dev-secret`)

Frontend config:
- Vite dev server proxies `/api` to `http://localhost:8080`.

## 11. Build, Run, Test

Backend:
```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```

Frontend:
```bash
cd frontend
npm install
npm run test
npm run dev
```

Windows note:
- On Git Bash, `npm run build` may fail with a Rollup absolute path issue.
- Run `npm run build` from PowerShell or CMD.

## 12. Testing Strategy
Current tests:
- Backend service tests: `backend/internal/application/services_test.go`
  - birthday event generation
  - shopping list autopopulate
  - meal plan recipe validation
- Frontend utility tests: `frontend/src/utils/planning.test.js`
  - slot conversion
  - task grouping

Recommended next tests:
- API handler integration tests (HTTP + in-memory DB/testcontainers).
- End-to-end UI tests for lock mode and recipe preparation flow.
- Contract tests for payload validation and error responses.

## 13. Operational Runbook

### 13.1 Local Development
1. Start MongoDB.
2. Run backend server.
3. Run frontend dev server.
4. Open `http://localhost:5173`.

### 13.2 Troubleshooting
- `401 Unauthorized`:
  - Verify login call succeeds and token header is attached.
- Empty dashboards:
  - Check Mongo connection and collection contents.
- Build issue on Windows Git Bash:
  - Use PowerShell/CMD for frontend build.

## 14. Limitations and Roadmap
Current limitations:
- No external calendar sync by design.
- Weather cues are local deterministic labels, not external forecast data.
- Auth is development-level (token issuance by `userId`).

Suggested roadmap:
1. Production authentication and role model.
2. OpenAPI spec and generated API client.
3. Full scheduler timeline UI and richer list interactions.
4. Observability: structured logs, metrics, traces.
5. CI/CD pipeline with staged environments.
