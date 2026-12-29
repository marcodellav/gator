package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/marcodellav/blogaggregator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.name)
	}

	url := cmd.args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)

	fmt.Println("feed URL: ", feed.Url)
	fmt.Println("current user ID: ", user.ID)
	fmt.Println("feed ID: ", feed.ID)

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollowRecord, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)

	if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}
	// print the name of the feed and the current user once the record is created
	printFeedFollowRow(feedFollowRecord)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.name)
	}

	url := cmd.args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("failed to get feed: %w", err)
	}

	DeleteFeedFollowParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFeedFollow(context.Background(), DeleteFeedFollowParams)

	if err != nil {
		return fmt.Errorf("failed to delete feed follow: %w", err)
	}
	// // print the name of the feed and the current user once the record is created
	// printFeedFollowRow(feedFollowRecord)
	return nil
}

func printFeedFollowRow(record database.CreateFeedFollowRow) {
	fmt.Printf("* Feed Name:    %s\n", record.FeedName)
	fmt.Printf("* Current User: %s\n", record.UserName)
}

// following command. prints all the names of the feeds the current user is following.

func handlerFollowing(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	feedsFollowed, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)

	if err != nil {
		return fmt.Errorf("failed to generate followed feeds list: %w", err)
	}
	if len(feedsFollowed) == 0 {
		fmt.Printf("User %s doesn't follow any feeds\n", user.Name)
	} else {
		for f := range feedsFollowed {
			fmt.Printf("- %s\n", feedsFollowed[f])
		}
	}
	return nil
}
