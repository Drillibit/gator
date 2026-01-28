# Gator

CLI tool for managing feeds and posts with PostgreSQL.

## Requirements
- Go
- PostgreSQL
- Goose (for migrations)

## Configuration
Create a config file at `~/.gatorconfig.json`:

{
  "db_url": "postgres://user:pass@localhost:5432/gator?sslmode=disable",
  "CurrentUserName": ""
}

## Migrations
Run:
- `make up`
- `make down`

## Commands
Examples:
- `go run . register <username>`
- `go run . login <username>`
- `go run . users`
- `go run . addfeed <name> <url>`
- `go run . feeds`
- `go run . follow <url>`
- `go run . following`
- `go run . unfollow <url>`
- `go run . browse <limit>`
- `go run . agg`
