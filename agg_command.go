package main

import (
	"context"
	"fmt"

	"github.com/drillibit/gatorconfig/rssfetch"
)

func handlerAgg(state *State, cmd command) error {
	url := "https://www.wagslane.dev/index.xml"

	feed, err := rssfetch.FetchFeed(context.Background(), url)
	if err != nil {
		return err
	}
	fmt.Println(feed.Channel.Title)
	for _, item := range feed.Channel.Item {
		fmt.Println(item.Title)
		fmt.Println(item.Description)
		fmt.Println(item.Link)
		fmt.Println(item.PubDate)
	}
	return nil
}