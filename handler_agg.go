package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	RF, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")

	if err != nil {
		return err
	}

	fmt.Println(RF.Channel.Title)
	fmt.Println(RF.Channel.Description)

	for _, r := range RF.Channel.Item {
		fmt.Println(r.Title)
		fmt.Println(r.Description)
	}
	return nil
}
