DB_URL ?= postgres://ivanbaranov:@localhost:5432/gator
MIGRATIONS_DIR ?= sql/schema

.PHONY: up down

up:
	goose -dir "$(MIGRATIONS_DIR)" postgres "$(DB_URL)" up

down:
	goose -dir "$(MIGRATIONS_DIR)" postgres "$(DB_URL)" down
