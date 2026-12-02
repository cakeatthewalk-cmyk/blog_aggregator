package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Improper number of arguments to add feed, requires 2!")
	}

	feedName := cmd.args[0]
	feedUrl := cmd.args[1]
	/*feedUser_id, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)

	if err != nil {
		return err
	}
	*/
	par := database.CreateFeedParams{ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Name: feedName, Url: feedUrl, UserID: user.ID}

	feed, err := s.db.CreateFeed(context.Background(), par)

	if err != nil {
		return err
	}
	par2 := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), UserID: user.ID, FeedID: feed.ID}
	_, err = s.db.CreateFeedFollow(context.Background(), par2)

	if err != nil {
		return err
	}

	fmt.Printf("Feed %s was added and followed\n", feedName)
	return nil
}

func handlerGetFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())

	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		return fmt.Errorf("There are no feeds!")
	}

	for i := 0; i < len(feeds); i++ {
		userName, err := s.db.GetUserName(context.Background(), feeds[i].UserID)
		if err != nil {
			return err
		}

		fmt.Printf("Feed: %s, URL: %s, Added by: %s", feeds[i].Name, feeds[i].Url, userName.Name)
	}
	return nil
}
