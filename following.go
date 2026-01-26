package main

import (
	"context"
	"fmt"
)

func handlerFollowing(state *State, cmd command) error {
	user, err := state.db.GetUser(context.Background(), state.config.CurrentUserName)
	if err != nil {
		return err
	}
	feedFollows, err := state.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("%s following:\n ", user.Name)

	if len(feedFollows) == 0 {
		fmt.Println("No following")
		return nil
	}
	
	for _, feedFollow := range feedFollows {
		fmt.Println(feedFollow.FeedName)
	}
	return nil
}