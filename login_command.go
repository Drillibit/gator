package main

import (
	"context"
	"fmt"
)


func handlerLogin(state *State, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("username is required")
	}
	username := cmd.arguments[0]

	user, err := state.db.GetUser(context.Background(), username)
	if err != nil {
		return &ExitError{Username: username}
	}
	if err := state.config.SetUser(user.Name); err != nil {
		return err
	}
	fmt.Printf("User has been set %s\n", user.Name)
	return nil
}