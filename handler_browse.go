package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/marcodellav/blogaggregator/internal/database"
)

func handleBrowse(s *state, cmd command, user database.User) error {

	if len(cmd.args) == 0 {
		cmd.args[0] = "2"
	}

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <limit>", cmd.name)
	}

	limit := cmd.args[0]

	limitInt, err := strconv.Atoi(limit)

	if err != nil {
		return fmt.Errorf("failed to convert limit string to int: %v", err)
	}

	userPostsParam := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limitInt),
	}

	var userPosts []string
	userPosts, err = s.db.GetPostsForUser(context.Background(), userPostsParam)
	if err != nil {
		return fmt.Errorf("failed to get posts for user %s: %v", user.Name, err)
	}

	for p := range userPosts {

		fmt.Println("Post Title:", userPosts[p])

	}
	return nil
}
