package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	rq, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)

	if err != nil {
		return nil, err
	}

	rq.Header.Set("User-Agent", "gator")
	resp, err := http.DefaultClient.Do(rq)

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	contents, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	RF := &RSSFeed{}
	err = xml.Unmarshal(contents, RF)

	if err != nil {
		return nil, err
	}

	RF.Channel.Description = html.UnescapeString(RF.Channel.Description)
	RF.Channel.Title = html.UnescapeString(RF.Channel.Title)

	for i := 0; i < len(RF.Channel.Item); i++ {
		RF.Channel.Item[i].Description = html.UnescapeString(RF.Channel.Item[i].Description)
		RF.Channel.Item[i].Title = html.UnescapeString(RF.Channel.Item[i].Title)
	}
	return RF, nil
}
