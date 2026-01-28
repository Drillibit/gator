package main

import (
	"context"
	"fmt"
)

func handlerReset(state *State, cmd command) error {
	err := state.db.DeleteAllUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("All users have been deleted")
	return nil
}
