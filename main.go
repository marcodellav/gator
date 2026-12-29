package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/marcodellav/blogaggregator/internal/config"
	"github.com/marcodellav/blogaggregator/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	dbURL := cfg.DbUrl
	if err != nil {
		log.Fatalf("reading config: %v", err)
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("database cannot be opened")
	}

	// read the config file, and store the config in a new instance of the state struct.
	programState := &state{cfg: &cfg, db: database.New(db)}

	cmds := commands{
		cmdToHandler: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("browse", middlewareLoggedIn(handleBrowse))

	// Report back to the user about whether or not it was successful with an appropriate exit code.

	args := os.Args
	if len(args) < 2 {
		log.Fatal("usage: gator <command> [args...]")
	}

	// split the command-line arguments into the command name and the arguments slice to create a command instance.
	// Use the commands.run method to run the given command and print any errors returned.
	cmd := command{name: os.Args[1], args: os.Args[2:]}

	if err := cmds.run(programState, cmd); err != nil {
		log.Fatal(err)
	}

}
