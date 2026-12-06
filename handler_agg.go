package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
)

func handlerBrowse(s *state, cmd command) error {
	limit := 2

	if len(cmd.args) == 1 {
		var err error
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
	}
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}
	par := database.GetPostsForUserParams{Limit: int32(limit), UserID: user.ID}

	posts, err := s.db.GetPostsForUser(context.Background(), par)

	if err != nil {
		return err
	}
	fmt.Printf("Current user name: %s\n", s.cfg.CurrentUserName)
	fmt.Printf("User ID found: %v\n", user.ID)
	fmt.Printf("Limit being requested: %d\n", limit)
	fmt.Printf("Posts returned count: %d\n", len(posts))
	for _, p := range posts {
		fmt.Printf("Title:%s, Description:%s\n", p.Title, p.Description.String)
	}
	return nil
}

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

	par := database.CreatePostParams{}
	for _, r := range RF.Channel.Item {
		pa := sql.NullTime{}
		pub, err := time.Parse(time.RFC1123Z, r.PubDate)
		if err != nil {
			pa = sql.NullTime{}
		} else {
			pa = sql.NullTime{Time: pub, Valid: true}
		}

		par = database.CreatePostParams{
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       r.Title,
			Url:         r.Link,
			Description: sql.NullString{String: r.Description, Valid: true},
			PublishedAt: pa,
			FeedID:      feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), par)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			} else {
				fmt.Printf("Got error: %s\n", err.Error())
			}
		}
	}
	return nil

}
