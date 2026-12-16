# 🐾 Dog Tracks

A dog training API built in Go for keeping track of dogs and their training sessions.

I'm building this project to practice API design, testing, and keeping HTTP handlers, business logic, and data access separate. The longer term goal is to connect it to a mobile app.

## Current status

- Dogs and training sessions use PostgreSQL through pgx/v5 and share one connection pool. Both support create, get by ID, list, update, and soft delete. Training-session lists are scoped to a dog.
- Training types support create, get by ID, list, and update. These routes use a seeded in-memory repository, so changes reset when the API restarts. Training-type deletion and PostgreSQL persistence are pending.
- The API passes the HTTP request context through the service and repository. Startup checks PostgreSQL connectivity, and Ctrl+C shuts down the HTTP server before closing the pool.
- PostgreSQL assigns creation timestamps through defaults and refreshes update timestamps through triggers. Dog and training-session updates use `UPDATE … RETURNING` to return the stored row.

Training sessions reference a dog and a training type in PostgreSQL. Use a training-type ID from the database when creating a session. The in-memory training-type endpoints have their own IDs and state.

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

### 4. Add training types for local testing

Training sessions need a training type stored in PostgreSQL. To add one for local testing, open a database session:

```sh
docker exec -it dog_tracks_db psql -U postgres -d dog_tracks
```

For a fresh database, insert the four training types used by the fake seed data:

```sql
INSERT INTO training_type (name, description, created_by, updated_by)
VALUES
    ('Recall', 'Training for dog recall and name recognition', 0, 0),
    ('Loose Leash', 'Training for loose leash walking', 0, 0),
    ('Leave it', 'Training for dog to leave unsafe or otherwise objects', 0, 0),
    ('Stay', 'Training for dog to no movey movey', 0, 0)
RETURNING id, name;
```

Run this seed insert once; it does not prevent duplicates. Use the actual returned IDs when creating training sessions. To see types already present:

```sql
SELECT id, name FROM training_type WHERE deleted_at IS NULL ORDER BY id;
```

Type `\q` to exit psql.

### 5. Start the API

```sh
go run .
```

The example configuration listens at **http://localhost:8000**. Startup checks that PostgreSQL is reachable. Ctrl+C starts HTTP shutdown, then closes the pool when `main` returns.

Create a dog through `POST /api/dog` before creating a training session. Use the returned dog ID and an existing PostgreSQL training-type ID from step 4.

Example dog request body:

```json
{
  "name": "Freyja",
  "age": 5
}
```

Create endpoints return a numeric ID in the success response. Update endpoints return the stored object. Acting-user IDs are currently placeholders; authentication is not implemented.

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

Training-type handler tests cover get by ID, list, create, and update. The list test checks the active records without depending on their order and detects duplicate IDs.

The current full suite has three failing expectations:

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

## Next steps

1. Add the training-type DELETE route and handler test.
2. Implement the PostgreSQL training-type repository and wire it into the API.
3. Verify dog, training-type, and training-session operations together against PostgreSQL, including persistence after restart.
4. Correct the remaining test expectations and rerun the suite.

A mobile client remains a longer term goal.
