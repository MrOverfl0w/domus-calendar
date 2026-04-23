# Domus Calendar

Simplify the day, strengthen the home.

## Documentation

- Technical (IT team): `docs/TECHNICAL_GUIDE.md`
- Client-facing presentation: `docs/CLIENT_PRESENTATION.md`

## Stack

- Backend: Go + Gin + MongoDB (hexagonal architecture)
- Frontend: Vue 3 + Composition API + Pinia + SCSS

## Project Structure

- `backend/`: Domain, application services, Mongo adapters, HTTP handlers, JWT auth
- `frontend/`: Vue app with module views, sidebar navigation, and shared design tokens

## Backend Setup

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```

Environment variables:

- `PORT` (default `8080`)
- `MONGO_URI` (default `mongodb://localhost:27017`)
- `MONGO_DB` (default `domus_calendar`)
- `JWT_SECRET` (default `domus-dev-secret`)

## Frontend Setup

```bash
cd frontend
npm install
npm run test
npm run dev
```

Open `http://localhost:5173`.

## Run Full Project In One Terminal

From the project root:

```bash
bash run-dev.sh
```

This starts backend and frontend together in the same terminal.
When you stop the command (`Ctrl+C`), the script also stops the backend process.

### Note for Windows + Git Bash

`npm run build` can fail with an absolute-path Rollup error in Git Bash. Run the build from PowerShell/CMD (`npm run build`) to avoid path translation issues.

## Implemented Modules

- Members + birthday event auto-generation and one-week reminders
- Calendar CRUD (manual and auto-generated events can be updated/deleted)
- Tasks CRUD with time-of-day grouping
- Lists CRUD with checklist tasks
- Products CRUD with stock/recurrent shopping flags
- Shopping List CRUD + auto-populate from recurrent out-of-stock products
- Recipes CRUD + prepare flow that updates inventory quantities
- Meal Plans CRUD with recipe-existence validation

## Tests

- Backend: `backend/internal/application/services_test.go`
- Frontend: `frontend/src/utils/planning.test.js`
