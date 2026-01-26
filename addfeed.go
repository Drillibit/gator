package main

import (
	"context"
	"fmt"
	"time"

	"github.com/drillibit/gatorconfig/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(state *State, cmd command) error {
	if len(cmd.arguments) != 2 {
		return fmt.Errorf("name and url are required")
	}
	currentUser := state.config.Current_user_name;
	if currentUser == "" {
		return fmt.Errorf("user not set")
	}

	userId, err := state.db.GetUser(context.Background(), currentUser)
	if err != nil {
		return err
	}
	
	name := cmd.arguments[0]
	url := cmd.arguments[1]

	feed, err := state.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: uuid.New(),
		Name: name,
		Url: url,
		UserID: userId.ID,
	})
	if err != nil {
		return err
	}
	if _, err := state.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: feed.UserID,
		FeedID: feed.ID,
	}); err != nil {
		fmt.Printf("Error following feed: %v\n", err)
		return err
	}

	fmt.Printf("Feed created: %+v\n", feed)
	return nil
}