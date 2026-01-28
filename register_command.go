package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/drillibit/gatorconfig/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func handlerRegister(state *State, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("username is required")
	}
	username := cmd.arguments[0]

	user, err := state.db.CreateUser(context.Background(), database.CreateUserParams{
		Name:      username,
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && string(pgErr.Code) == "23505" {
			return &ExitError{Username: username}
		}

		return err
	}

	fmt.Printf("User created: %s\n", user.Name)
	state.config.SetUser(user.Name)

	return nil
}
