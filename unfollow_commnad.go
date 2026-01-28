package main

import (
	"context"
	"fmt"

	"github.com/drillibit/gatorconfig/internal/database"
)

func handlerUnfollow(state *State, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("feed url is required")
	}
	feedURL := cmd.arguments[0]
	feed, err := state.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return err
	}

	if err := state.db.UnfollowFeed(context.Background(), database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}); err != nil {
		return err
	}
	fmt.Printf("Feed unfollowed: %s by %s\n", feed.Name, user.Name)
	return nil

}
