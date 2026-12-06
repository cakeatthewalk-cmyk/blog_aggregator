package main

import (
	"context"
	"fmt"
	"time"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Need exactly one arg for Agg")
	}
	tReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %s\n", tReqs)
	ticker := time.NewTicker(tReqs)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}

	RF, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, r := range RF.Channel.Item {
		fmt.Println(r.Title)
	}
	return nil

}
