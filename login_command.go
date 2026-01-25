package main

import "fmt"

func handlerLogin(state *State, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("username is required")
	}
	username := cmd.arguments[0]

	if err := state.config.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("User has been set %s\n", username)
	return nil
}