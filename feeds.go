package main

import (
	"context"
	"fmt"
)

func handlerFeeds(state *State, cmd command) error {
	feeds, err := state.db.GetAllFeeds(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("All feeds:")
	for _, feed := range feeds {
		owner, err := state.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		fmt.Println(owner.Name)
	}
	return nil
}
