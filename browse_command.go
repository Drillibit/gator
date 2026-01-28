package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/drillibit/gatorconfig/internal/database"
)

func handlerBrowse(state *State, cmd command, user database.User) error {
	var postsLimit int32 = 2

	if len(cmd.arguments) > 0 {
		postsLimit = parseLimit(cmd.arguments[0])
	}

	posts, err := state.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  postsLimit,
	})
	if err != nil {
		return err
	}

	fmt.Println("Posts:")
	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)
		fmt.Printf("Description: %s\n", post.Description)
		fmt.Printf("Published At: %s\n", post.PublishedAt)
	}

	return nil
}

const defaultLimit int32 = 2

func parseLimit(limit string) int32 {
	limitInt, err := strconv.ParseInt(limit, 10, 32)
	if err != nil {
		return defaultLimit
	}
	return int32(limitInt)
}
