package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/marcodellav/blogaggregator/internal/database"
)

// Enhance the addfeed command. It should now automatically create a feed follow record for the current user when they add a feed.
func handlerAddFeed(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.name)
	}

	name := cmd.args[0]
	url := cmd.args[1]

	feedParams := database.CreateFeedParams{
		Name:      name,
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)

	if err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)

	if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}

	printFeed(feed, user)
	return nil
}

func handlerFeeds(s *state, cmd command) error {

	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	feedsList, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list feeds: %w", err)
	}

	if len(feedsList) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}

	fmt.Println("-----------------------------------------------")
	for _, f := range feedsList {
		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return fmt.Errorf("failed to get username: %w", err)
		}
		// fmt.Printf("- name: %s\n", feedsList[f].Name)
		// fmt.Printf("  URL: %s\n", feedsList[f].Url)
		// fmt.Printf("  created by: %s\n", user.Name)
		printFeed(f, user)
		fmt.Println("-----------------------------------------------")

	}

	return nil
}

func printFeed(feed database.Feed, user database.User) {
	fmt.Printf("* Name:        %s\n", feed.Name)
	fmt.Printf("* ID:          %s\n", feed.ID)
	fmt.Printf("* URL:         %s\n", feed.Url)
	fmt.Printf("* Created:     %v\n", feed.CreatedAt)
	fmt.Printf("* Updated:     %v\n", feed.UpdatedAt)
	fmt.Printf("* User:        %v\n", user.Name)

}
