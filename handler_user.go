package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/marcodellav/blogaggregator/internal/database"
)

func handlerLogin(s *state, cmd command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <username>", cmd.name)
	}

	user := cmd.args[0]

	// Update login to call s.db.GetUser with context.Background() and the username.

	if _, err := s.db.GetUser(context.Background(), user); err != nil {
		return fmt.Errorf("couldn'find user: %w", err)
	}
	// If the query fails, return the error before changing the config.
	// If it succeeds, set the current user as before.

	if err := s.cfg.SetUser(user); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}
	fmt.Printf("user %s has been set\n", user)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	//  Require one argument, the username.
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <username>", cmd.name)
	}

	user := cmd.args[0]
	//  Fill in a database.CreateUserParams with the username, an ID from uuid.New(), and the current time for both timestamps.
	userParams := database.CreateUserParams{
		Name:      user,
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: sql.NullTime{Time: time.Now()},
	}

	//  Call s.db.CreateUser with context.Background() first and the params second.
	if _, err := s.db.CreateUser(context.Background(), userParams); err != nil {

		// If the query fails, return the error so Gator exits with code 1.
		return fmt.Errorf("couldn't set current user: %w", err)

	}
	// On success, set the current user in the config and print the new user's details.

	if err := s.cfg.SetUser(user); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}
	fmt.Println("New user created: ", s.cfg.CurrentUserName)
	return nil
}

// Report back to the user about whether or not it was successful with an appropriate exit code.

func handlerReset(s *state, cmd command) error {

	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't delete all user: %w", err)
	}

	fmt.Println("all users successfully deleted")
	return nil

}

func handlerUsers(s *state, cmd command) error {

	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
	usersList, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list users: %w", err)
	}
	for u := range usersList {

		userName := usersList[u].Name

		if userName == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", userName)
		} else {
			fmt.Printf("* %s\n", userName)
		}
	}
	return nil

}
