# Forum

A web forum project built with **Go**, **HTML/CSS**, and **SQLite**.

The project is developed as part of the Reboot01 curriculum. Its goal is to provide a place where users can register, publish posts, and organize discussions by category.

## Technologies

- Go 1.26.0
- SQLite
- HTML and CSS
- Docker
- Docker Compose

## Current Implementation

The current implementation includes:

- A Go HTTP server.
- SQLite database connection and database initialization.
- A `users` table containing user IDs, usernames, email addresses, hashed passwords, and creation timestamps.
- User registration with password hashing using `bcrypt`.
- A `posts` table containing the post title, content, author ID, and creation timestamp.
- A `categories` table with these initial categories:
  - General Discussion
  - Technology
  - Programming
  - Help
- A category relationship on posts through `category_id`.

The project is still under development. Features from the full assignment that are not yet confirmed as implemented are not listed as completed features here.

## Project Structure

```text
Forum/
├── database/
├── handlers/
├── middleware/
├── models/
├── static/
├── templates/
├── main.go
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── .dockerignore
```

## Running with Docker

Docker Compose makes it possible to build and run the application without manually installing Go or its dependencies.

### Prerequisites

- Docker Engine
- Docker Compose

### 1. Clone the repository

```bash
git clone https://github.com/ashakeeb/ashakeeb.git
```

### 2. Enter the Forum directory

```bash
cd ashakeeb/Forum
```

### 3. Build and start the application

```bash
sudo docker compose up -d --build
```

### 4. Open the Forum

Visit the following address in your browser:

```text
http://localhost:8080
```

### Useful Docker commands

Check running containers:

```bash
sudo docker compose ps
```

View application logs:

```bash
sudo docker compose logs
```

Stop the application:

```bash
sudo docker compose down
```

The SQLite database is stored in the local `database/` directory and is preserved when the container is stopped or removed.

## Running Without Docker

For development, you can also run the application directly with Go.

Enter the project directory:

```bash
cd ~/Documents/Reboot01/Forum
```

Start the application:

```bash
go run .
```

To build the project:

```bash
go build ./...
```

The HTTP server listens on port `8080`.

## Database

The project uses SQLite to store forum data.

The database currently includes:

- `users` — registered user information.
- `posts` — forum posts and their authors.
- `categories` — available post categories.

Passwords are hashed with `bcrypt` before being stored; plain-text passwords should never be stored in the database.

## Project Requirements

The full forum assignment includes:

- User registration, login, and logout.
- Cookie-based login sessions with expiration.
- Creating posts and comments.
- Assigning categories to posts.
- Liking and disliking posts and comments.
- Filtering posts by category, posts created by the logged-in user, and posts liked by the logged-in user.
- Handling HTTP errors and other technical errors.
- Using SQLite and Docker.

These are assignment requirements, not a claim that every feature is already complete.