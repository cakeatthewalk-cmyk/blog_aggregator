package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Improper number of arguments to add feed, requires 1!")
	}

	feedUrl := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), feedUrl)
	if err != nil {
		return err
	}

	par := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), UserID: user.ID, FeedID: feed.ID}

	_, err = s.db.CreateFeedFollow(context.Background(), par)

	if err != nil {
		return err
	}

	fmt.Printf("Feed %s was followed\n", feed.Name)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Need the feed url to unsubscribe")
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	par := database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID}
	err = s.db.DeleteFeedFollow(context.Background(), par)
	if err != nil {
		return err
	}

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feed_follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(feed_follows) == 0 {
		fmt.Println("You do not follow anything")
		return nil
	}
	fmt.Println("You are following:")
	for i := 0; i < len(feed_follows); i++ {
		fmt.Printf("Feed: %s\n", feed_follows[i].FeedName)
	}
	return nil
}
