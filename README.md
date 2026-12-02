# 🐾 Dog Tracks

A dog training API built in Go for keeping track of dogs and their training sessions.

I'm building this project to practice API design, testing, and keeping HTTP handlers, business logic, and data access separate. The longer term goal is to connect it to a mobile app.

## Current status

Work in progress. The running API uses PostgreSQL through native pgx/v5 repositories. PostgreSQL 18 runs locally in Docker Compose, with a named volume for persistent storage. In-memory fake repositories remain available for handler and service tests.

Implemented functionality includes:

- Create, retrieve, update, and soft delete dogs.
- Retrieve all dogs.
- Create, retrieve, update, and soft delete training sessions.
- Retrieve training sessions for a dog.
- Include deleted records when retrieving dogs or sessions.
- Pass the HTTP request context through services into database calls.
- Share one pgx connection pool between both repositories.
- Check database connectivity at startup and shut down the HTTP server before closing the pool on Ctrl+C.
- Assign creation timestamps through database defaults and refresh update timestamps through triggers.

Training-session updates use `UPDATE … RETURNING` to return the stored object. Dog updates currently perform an update followed by a separate read; bringing that implementation into line is the next task.

The training-type table exists, but training-type management endpoints are not implemented yet. Training sessions require an existing dog and training type because the database enforces those relationships.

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

Until training-type endpoints are implemented, open a database session:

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

Create a dog through `POST /api/dog` before creating a training session, and use its returned ID along with an existing training-type ID. A fresh database does not contain the fake repositories' dogs or sessions.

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

For the plural `/api/trainingsessions` route, `{id}` is the **dog ID**. For the singular route, it is the **session ID**.

Set `{deleted}` to `false` to exclude deleted records or `true` to include them. The ID in an update route determines which record is updated.

## Run tests

From the project root:

```sh
go test ./...
```

Handler and service tests use fake repositories. They do not verify live PostgreSQL behavior.

Two failures from the last local review remain scheduled for correction:

- `TestAddDogHandler` expects a dog object, while the create endpoint returns an ID.
- `TestUpdateDogNotFound` expects an older error string; it needs to check the shared not-found error.

A fresh full test run is still needed after those corrections.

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

1. Correct the dog repository:
   - Change `UpdateDog` to `UPDATE … RETURNING` and scan the stored object in one database call.
   - Exclude soft-deleted dogs in the update itself.
   - Add deferred row cleanup in `GetAllDogs`, retaining its iteration-error check.
   - Align missing-record errors with the shared `helper.ErrNotFound` contract.
2. Implement training-type management through the repository, service, handlers, and routes: create, retrieve, list, update, and soft delete.
3. Verify dogs, training types, and training sessions together against PostgreSQL, then fix the deferred test expectations and rerun the suite.
4. Review the completed database-backed features and choose the next focused task.

A mobile client remains a longer term goal.
