package main

import (
	"context"
	"net/http"
	"encoding/xml"
	"io"
	"html"
	"fmt"
	"time"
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
	// create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	// set request headers
	req.Header.Set("User-Agent", "gator")
	
	// send it with an http.Client
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", res.StatusCode)
	}


	// read the response body
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	// unmarshal XML into struct
	var feed RSSFeed
	err = xml.Unmarshal(b, &feed)
	if err != nil {
		return nil, err
	}

	// unescape the text fields
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for index, item := range feed.Channel.Item {
		feed.Channel.Item[index].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[index].Description = html.UnescapeString(item.Description)
	}
	// return &feed
	return &feed, nil
}