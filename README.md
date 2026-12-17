# 🐾 Dog Tracks

A dog training API built in Go for keeping track of dogs and their training sessions.

I'm building this project to practice API design, testing, and keeping HTTP handlers, business logic, and data access separate. Each component receives its dependencies through constructors, and services use repository interfaces so tests can substitute fake storage. The next milestone is a small React web frontend; a mobile app remains a longer term goal.

## Current status

- Dogs, training sessions, and training types all use PostgreSQL through pgx/v5 and share one connection pool. Each supports create, get by ID, list, update, and soft delete. Training-session lists are scoped to a dog.
- `main.go` selects the PostgreSQL repositories for all three features. Seeded in-memory repositories remain available for handler and service tests.
- The API passes the HTTP request context through the service and repository. Startup checks PostgreSQL connectivity, and Ctrl+C shuts down the HTTP server before closing the pool.
- PostgreSQL assigns creation timestamps through defaults and refreshes update timestamps through triggers. Dog, training-session, and training-type updates use `UPDATE … RETURNING` to return the stored row.

Training sessions reference a dog and a training type in PostgreSQL. Both can now be created through the API; use their returned IDs when creating a session.

I've tested the training-type operations in Postman and checked database use by stopping and restarting the Docker container. The remaining error-handling and test cleanup is listed below; automated database integration tests are still planned.

## Run locally

Requirements:

- Go 1.27.2 or newer, as specified in `go.mod`.
- Docker Desktop or Docker Engine with Docker Compose.

### 1. Clone the project

```sh
git clone https://github.com/Mortr0n/dog_tracks.git
cd dog_tracks
go mod download
```

### 2. Create a local environment file

Create `.env` in the project root:

```dotenv
PORT=:8000
POSTGRES_PASSWORD=local_dev_password
CONNECTION_STRING=postgres://postgres:local_dev_password@localhost:5432/dog_tracks?sslmode=disable
```

These are local development example credentials. Set the same password in `POSTGRES_PASSWORD` and the connection string. URL-encode special characters if your password requires it.

The application loads this file with `godotenv`. Keep the leading colon in `PORT`; `http.Server.Addr` expects an address such as `:8000`.

### 3. Start PostgreSQL

```sh
docker compose up -d
docker compose ps
```

Compose starts the `dog_tracks_db` container and exposes PostgreSQL on `127.0.0.1:5432`. On the first initialization of an empty database volume, it runs [dog_tracks.sql](dog_tracks.sql) to create the tables, foreign keys, defaults, and triggers.

The schema script does not insert seed records. The fake repositories' Go seed data is separate from PostgreSQL.

To stop the database while retaining its data:

```sh
docker compose down
```

Existing volumes retain their data and credentials. Editing the initialization script or changing the password in `.env` does not alter an already initialized database.

### 4. Start the API

```sh
go run .
```

The example configuration listens at **http://localhost:8000**. Startup checks that PostgreSQL is reachable. Ctrl+C starts HTTP shutdown, then closes the pool when `main` returns.

### 5. Create a dog and training type

Use Postman or another HTTP client to send JSON requests with `Content-Type: application/json`.

Create a dog with `POST /api/dog`:

```json
{
  "name": "Freyja",
  "age": 5
}
```

Create a reusable training type with `POST /api/trainingtype`:

```json
{
  "name": "Recall",
  "description": "Training for dog recall and name recognition"
}
```

Each create endpoint returns a generated numeric ID in the success response's `response` field. Use the returned dog ID and training-type ID when creating a training session. Update endpoints return the stored object. Acting-user IDs are currently placeholders; authentication is not implemented.

You no longer need to insert training types manually to use the API. To inspect the database directly:

```sh
docker exec -it dog_tracks_db psql -U postgres -d dog_tracks
```

For example, list active training types:

```sql
SELECT id, name FROM training_type WHERE deleted_at IS NULL ORDER BY id;
```

Type `\q` to exit psql.

## API routes

| Method | Route | Purpose |
| --- | --- | --- |
| Any | `/api/hello` | Check that the server responds |
| GET | `/api/dog/{id}/{deleted}` | Get a dog |
| GET | `/api/dogs/{deleted}` | Get all dogs |
| POST | `/api/dog` | Create a dog |
| PATCH | `/api/dog/{id}` | Update a dog |
| DELETE | `/api/dog/{id}` | Soft delete a dog |
| GET | `/api/trainingsession/{id}/{deleted}` | Get a training session |
| GET | `/api/trainingsessions/{id}/{deleted}` | Get sessions for a dog |
| POST | `/api/trainingsession` | Create a training session |
| PATCH | `/api/trainingsession/{id}` | Update a training session |
| DELETE | `/api/trainingsession/{id}` | Soft delete a training session |
| GET | `/api/trainingtype/{id}/{deleted}` | Get a training type |
| GET | `/api/trainingtypes/{deleted}` | Get all training types |
| POST | `/api/trainingtype` | Create a training type |
| PATCH | `/api/trainingtype/{id}` | Update a training type |
| DELETE | `/api/trainingtype/{id}` | Soft delete a training type |

For the plural `/api/trainingsessions` route, `{id}` is the **dog ID**. For the singular route, it is the **session ID**.

Set `{deleted}` to `false` to exclude deleted records or `true` to include them. The ID in an update route determines which record is updated.

## Run tests

From the project root:

```sh
go test ./...
```

Handler tests exercise the HTTP handlers with real services and fake repositories. Service tests exercise service behavior with fake repositories. These tests run without PostgreSQL.

To run just the training-type tests:

```sh
go test ./handler ./service -run TrainingType
```

Training-type handler tests cover the success paths for get by ID, list, create, update, and delete. The list test checks the active records without depending on their order and detects duplicate IDs.

The last recorded full-suite run had three failing expectations. Their mismatches remain in the code and need correction before rerunning the suite:

- `TestAddDogHandler` expects a dog object from create. The endpoint returns a numeric ID.
- `TestUpdateDogNotFound` expects different error text.
- `TestGetTrainingSessionById` expects creator and updater IDs of `0`. The fixture uses `1`.

## Project structure

| Path | Responsibility |
| --- | --- |
| `main.go` | Load configuration, initialize the pool, connect dependencies, and manage server lifetime |
| `route/` | Register HTTP routes |
| `handler/` | Read requests, obtain request contexts, and write responses |
| `service/` | Business logic and repository interfaces |
| `repository/` | PostgreSQL/pgx implementations, in-memory fakes, and fake seed data |
| `object/` | Dog, training-session, and training-type models |
| `helper/` | Shared response, error, and test helpers |
| `compose.yaml` | Local PostgreSQL container and persistent volume |
| `dog_tracks.sql` | Initial database schema, relationships, defaults, and triggers |

## Remaining cleanup

- Translate `pgx.ErrNoRows` into `helper.ErrNotFound` in training-type get-by-ID and update, so missing or excluded records return HTTP 404 instead of 500.
- Correct the training-type list's empty-result check to match the existing fake repository's behavior.
- Return `helper.ErrNotFound` for dog deletion affecting zero rows, and align the fake repository's missing-delete error.
- Persist service-supplied actor fields consistently in dog create/update paths instead of using a repository-global value.
- Correct the three recorded test expectations, rerun the suite, and recheck the affected API error paths.

## Next steps

After the focused cleanup, build a small React frontend:

1. Fetch and display active dogs, including loading, error, and empty states.
2. Add dog create, edit, and soft-delete controls.
3. Add training-type management and training sessions for a selected dog.
4. Improve the working UI with simple CSS and responsive layout.

Database integration tests, reusable validation, authentication, packs and permissions, reporting, and a mobile client remain later work.
