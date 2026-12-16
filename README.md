# Users API

A small REST API in Go to create, read, update and delete users. It stores them in MySQL and runs with Docker Compose.

I built it as a backend challenge. My goal was to keep the code simple and well organized, and to understand every piece instead of just making it work.

## How to run it

You only need Docker.

```bash
cp .env.example .env      # on Windows: copy .env.example .env
```

Open `.env` and set your own passwords, then:

```bash
docker compose up -d --build
```

The API is now at `http://localhost:8080`. MySQL is exposed on port `3307` of your machine, in case you want to connect with a client.

To stop it: `docker compose down`. To also delete the data and start from scratch: `docker compose down -v`.

## Endpoints

| Method | Path | What it does | Success |
|---|---|---|---|
| GET | `/users` | List all users | 200 |
| GET | `/users/:id` | Get one user | 200 |
| POST | `/users` | Create a user | 201 |
| PUT | `/users/:id` | Update a user | 200 |
| DELETE | `/users/:id` | Delete a user | 204 |


## Data model

Each user is stored in the `users` table:

| Column | Type | Why |
|---|---|---|
| `id` | `INT PRIMARY KEY AUTO_INCREMENT` | Every user needs a unique identifier. The primary key guarantees that no two rows share it and makes lookups by id fast. `AUTO_INCREMENT` lets MySQL generate it, so the client never chooses an id. |
| `name` | `VARCHAR(100) NOT NULL` | Required text field with a maximum length. The API enforces the same limit (`max=100`) before reaching the database. |
| `surname` | `VARCHAR(100) NOT NULL` | Same rules as `name`. |
| `email` | `VARCHAR(100) NOT NULL UNIQUE` | Required and unique. Even if two requests with the same email arrive at the same time, the database rejects the second one, and the API answers `409`. |
| `created_at` | `TIMESTAMP DEFAULT CURRENT_TIMESTAMP` | Records when the user was created. The default value makes MySQL fill it in automatically, so the application does not have to set it and the client cannot fake it. |

The table is created by `db/init.sql` the first time the MySQL container starts.

Example:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana","surname":"Lopez","email":"ana@gmail.com"}'
```

Possible errors: `400` (invalid data or id), `404` (user not found), `409` (email already exists), `429` (too many requests), `500` (server error).

## Project structure

```
cmd/api/main.go         starts the app and connects all the pieces
internal/config         reads settings from environment variables
internal/database       opens the MySQL connection
internal/models         User, input struct and custom errors
internal/repositories   SQL queries (the only place that talks to the DB)
internal/services       cleans and validates the data
internal/controllers    HTTP handlers, they return JSON
internal/middleware     rate limiting and body size limit
internal/routes         which URL goes to which handler
```

A request goes through: `routes -> middleware -> controller -> service -> repository -> MySQL`.

## Decisions I made

- **Layers (MVC-style).** There is no real "view" in an API, so the JSON response plays that role. I separated controller, service and repository so each one has a single job. If I changed the database, only the repository would change.
- **`database/sql` instead of an ORM.** I wanted to write and understand the SQL myself.
- **Custom errors** (`ErrUserNotFound`, `ErrEmailAlreadyExists`, `ErrInvalidInput`). The repository returns them and the controller turns them into 404, 409 or 400. That way the controller does not need to know anything about MySQL.
- **Separate input struct.** `CreateUserInput` only has `name`, `surname` and `email`, so a client cannot send its own `id` or `created_at`.
- **Configuration from environment variables.** Passwords never appear in the code. Docker Compose reads them from `.env`, which is not committed to Git.
- **Validation in two places.** Gin checks the format (required, valid email, max length). The service then trims spaces and lowercases the email, and rejects fields that end up empty.

The hardest part for me was Docker. I had used it before but I did not remember how it works, so I had to learn how to write a Dockerfile, how the API and MySQL talk to each other inside the compose network (`db:3306` instead of `localhost`), and how to test the endpoints from PowerShell. If I did it again, I would compare more alternatives before choosing an approach (for example, other ways to structure the layers or to handle errors) and check which one fits better.

## Security

These are the problems I thought about and what I did for each one.

| Problem | What I did |
|---|---|
| SQL injection | All queries use `?` parameters, never string concatenation |
| Too many requests (DoS) | Rate limit per IP: 5 requests per second, bursts of 10, then `429` |
| Faking the IP to skip the limit | `SetTrustedProxies(nil)`, so headers like `X-Forwarded-For` are ignored |
| Slow connections (Slowloris) | Timeouts on the HTTP server (read header, read, write, idle) |
| Huge request bodies | Body limited to 1 MB |
| Leaking internal details | The client gets generic messages; the real error only goes to the server log |
| Secrets in the repo | `.env` is in `.gitignore` and `.dockerignore` |
| Too many DB permissions | The API uses its own MySQL user, not `root` |
| Attacks inside the container | Multi-stage build, small Alpine image, app runs as a non-root user |
| Debug info in production | `GIN_MODE=release` in Docker |

## Next steps

Given the time I had, I focused on the CRUD and on the security measures that protect against the most direct attacks. If I kept working on this, I would:

- Add authentication (JWT) so only authorized clients can modify users.
- Put the API behind HTTPS with a reverse proxy.
- Add tests for the services and repositories.