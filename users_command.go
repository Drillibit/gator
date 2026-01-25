package main

import (
	"context"
	"fmt"
)

func handlerUsers(state *State, cmd command) error {
	users, err := state.db.GetAllUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("All users:")
	currentUser := state.config.Current_user_name;
	for _, user := range users {
		if user.Name == currentUser {
			fmt.Println(user.Name + " (current)")
		} else {
			fmt.Println(user.Name)
		}

	}
	return nil
}