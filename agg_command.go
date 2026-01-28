package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/drillibit/gatorconfig/internal/database"
	"github.com/drillibit/gatorconfig/rssfetch"
	"github.com/google/uuid"
)

func handlerAgg(state *State, cmd command) error {
	time_between_reqs, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}

	timeBetweenRequests := time.Duration(time_between_reqs)
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()
	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(state)
		fmt.Println("Feeds collected")
	}

}

func scrapeFeeds(state *State) error {
	feed, err := state.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	fetchedFeed, err := rssfetch.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	if err := state.db.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		return err
	}

	for _, item := range fetchedFeed.Channel.Item {

		_, err := state.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: parseTime(item.PubDate),
			FeedID:      feed.ID,
		})

		if err != nil {
			if err.Error() == "pq: duplicate key value violates unique constraint \"posts_url_key\"" {
				log.Printf("Post already exists: %s", item.Link)
				continue
			}
			return err
		}
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(fetchedFeed.Channel.Item))
	return nil
}

func parseTime(timeString string) time.Time {
	parsedTime, err := time.Parse(time.RFC1123, timeString)
	if err != nil {
		log.Printf("Error parsing time: %v", err)
		return time.Now().UTC()
	}

	return parsedTime
}
