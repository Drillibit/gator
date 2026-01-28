package main

import (
	"context"
	"fmt"

	"github.com/drillibit/gatorconfig/internal/database"
)

func handlerFollowing(state *State, cmd command, user database.User) error {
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
