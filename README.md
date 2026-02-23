# Forum

A web forum built with Go, SQLite, and Docker. Users can register, log in, create posts with categories, comment, and like or dislike posts and comments. Posts can be filtered by category, by the current user's posts, or by liked posts.

## Features

- **Authentication**: Register (email, username, password) and login. Sessions use cookies with expiration; one session per user. Passwords are hashed with bcrypt. Session IDs use UUID.
- **SQLite**: All data stored in `forum.db`. Uses CREATE (tables), INSERT (users, sessions, posts, comments, likes), and SELECT throughout.
- **Posts & Comments**: Only registered users can create posts and comments. Posts can have one or more categories. Everyone can view posts and comments.
- **Likes/Dislikes**: Only registered users can like or dislike; counts are visible to everyone. A post/comment cannot be liked and disliked at the same time (one vote per user, updated on click).
- **Filters**: Filter posts by category (subforums), "My posts", or "Liked posts" (last two for logged-in users only).
- **Docker**: Build and run with Docker; no frontend frameworks (plain HTML/CSS).

## Requirements

- Go 1.21+ (for local run)
- Docker (optional; for containerized run)
- For **local build with CGO** (Linux/macOS or Windows with MinGW): C compiler (gcc) and SQLite dev headers.

## Run locally

**Option 1 — Windows (or any OS) without Docker and without gcc (pure Go):**

```powershell
set CGO_ENABLED=0
go build -o server.exe .
.\server
```

Or in PowerShell:

```powershell
$env:CGO_ENABLED=0; go build -o server.exe .; .\server
```

This uses a pure-Go SQLite driver and needs no C compiler or Docker.

**Option 2 — Normal build (needs gcc / CGO):**

```bash
go build -o server .
./server
```

On Windows PowerShell: `.\server` or `.\server.exe`.

Server listens on `http://localhost:8080`. The database file `forum.db` is created in the current directory.

## Run with Docker

Build the image:

```bash
docker image build -t forum:latest .
```

Run the container:

```bash
docker container run -d -p 8080:8080 --name forum forum:latest
```

Open `http://localhost:8080`.

Stop and remove:

```bash
docker container rm -f forum
```

## Build script (optional)

```bash
chmod +x build.sh
./build.sh
```

This builds the image and runs the container (and shows `docker ps -a`).

## Makefile targets

- `make build` — build the Go binary
- `make run` — build and run locally
- `make docker-build` — build Docker image `forum:latest`
- `make docker-run` — build image and run container (port 8080)
- `make clean` — remove binary, db, and Docker artifacts

## Project structure

```
forum/
├── main.go                 # Entry point, routes
├── go.mod, go.sum
├── Dockerfile
├── docker-compose.yml
├── Makefile, build.sh
├── internal/
│   ├── database/           # SQLite: init, migrate, user, session, post, comment, likes
│   ├── handlers/           # HTTP handlers (auth, home, post, comment, like)
│   ├── middleware/        # Auth/session helpers
│   └── models/             # Structs (User, Post, Comment, etc.)
├── templates/              # HTML templates (no JS framework)
└── static/                 # CSS
```

## Database

- **users**: id, email (unique), username, password_hash, created_at
- **sessions**: id (UUID), user_id, expires_at (one session per user)
- **categories**: id, name (seeded: General, Tech, Sports, Music, Gaming)
- **posts**: id, user_id, title, content, created_at
- **post_categories**: post_id, category_id (many-to-many)
- **comments**: id, post_id, user_id, content, created_at
- **post_likes**, **comment_likes**: user_id, post_id/comment_id, value (1 = like, -1 = dislike)

## Allowed packages

- Standard library
- `github.com/mattn/go-sqlite3`
- `golang.org/x/crypto/bcrypt`
- `github.com/google/uuid`

No frontend frameworks (React, Angular, Vue, etc.).

## Testing

Run tests (if present):

```bash
go test ./...
```

## License

Educational project.
