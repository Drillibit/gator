package main

import (
	"context"
	"fmt"
)

func handlerFollowing(state *State, cmd command) error {
	user, err := state.db.GetUser(context.Background(), state.config.Current_user_name)
	if err != nil {
		return err
	}
	feedFollows, err := state.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("%s following:\n ", user.Name)
	for _, feedFollow := range feedFollows {
		fmt.Println(feedFollow.FeedName)
	}
	return nil
}