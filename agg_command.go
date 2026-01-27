package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/drillibit/gatorconfig/rssfetch"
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
	for ; ; <- ticker.C {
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
		fmt.Printf("Found post: %s\n", item.Title)
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(fetchedFeed.Channel.Item))
	return nil
}