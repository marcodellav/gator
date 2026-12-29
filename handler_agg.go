package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/marcodellav/blogaggregator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %v <time_between_reqs>", cmd.name)
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	log.Printf("Collecting feeds every %s...", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}

}
func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Println("failed to get next feed to fetch: %w", err)
	}
	log.Println("Found a feed to fetch!")
	scrapeFeed(s.db, feed)
}

func scrapeFeed(db *database.Queries, feed database.Feed) {

	_, err := db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Printf("failed to mark feed %s as fetched: %v", feed.Name, err)
	}

	feedData, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Printf("error fetching feed: %s: %v", feed.Name, err)
	}

	for _, item := range feedData.Channel.Item {

		var published_at sql.NullTime
		description := sql.NullString{
			String: item.Description,
			Valid:  item.Description != "",
		}

		parsedTime, err := time.Parse(time.RFC1123Z, item.PubDate)

		if err == nil {
			published_at.Valid = true
			published_at.Time = parsedTime
		}

		fmt.Printf("Found Post: %s\n", item.Title)

		postParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: description,
			PublishedAt: published_at,
			FeedID:      feed.ID,
		}

		post, err := db.CreatePost(context.Background(), postParams)
		if err != nil {
			log.Printf("error saving post %s to database: %v", post.Title, err)
		}

	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(feedData.Channel.Item))
}
