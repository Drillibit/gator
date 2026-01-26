package main

import (
	"context"
	"fmt"
	"time"

	"github.com/drillibit/gatorconfig/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(state *State, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("feed ulr is required")
	}
	feedURL := cmd.arguments[0]
	feed, err := state.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return err
	}

	currentUser, err := state.db.GetUser(context.Background(), state.config.Current_user_name)
	if err != nil {
		return err
	}
	
	feedFollow, err := state.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Feed followed: %s by %s\n", feedFollow.FeedName, state.config.Current_user_name)
	return nil
}