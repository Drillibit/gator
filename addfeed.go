package main

import (
	"context"
	"fmt"
	"time"

	"github.com/drillibit/gatorconfig/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(state *State, cmd command, user database.User) error {
	if len(cmd.arguments) != 2 {
		return fmt.Errorf("name and url are required")
	}

	name := cmd.arguments[0]
	url := cmd.arguments[1]

	feed, err := state.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   name,
		Url:    url,
		UserID: user.ID,
	})
	if err != nil {
		return err
	}
	if _, err := state.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    feed.UserID,
		FeedID:    feed.ID,
	}); err != nil {
		fmt.Printf("Error following feed: %v\n", err)
		return err
	}

	fmt.Printf("Feed created: %+v\n", feed)
	return nil
}
