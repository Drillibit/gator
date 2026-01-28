package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/drillibit/gatorconfig/internal"
	"github.com/drillibit/gatorconfig/internal/database"
	_ "github.com/lib/pq"
)

const defaultUserName = "Lane"

type State struct {
	db     *database.Queries
	config *internal.Config
}

type ExitError struct {
	Username string
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("fatal exit error: %s", e.Username)
}

func main() {
	cfg, err := internal.Read()
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.Db_url)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)

	state := &State{config: &cfg, db: dbQueries}
	c := commands{commands: make(map[string]func(*State, command) error)}
	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	c.register("feeds", handlerFeeds)
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following", middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	c.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		log.Fatalf("command is required")
	}

	commandName := os.Args[1]
	args := os.Args[2:]

	if _, ok := c.commands[commandName]; !ok {
		log.Fatalf("unknown command: %s", commandName)
	}

	if err := c.run(state, command{name: commandName, arguments: args}); err != nil {
		if _, ok := err.(*ExitError); ok {
			os.Exit(1)
		}
		log.Fatalf("Failed to run command: %v", err)
	}
}
