package main

import (
	"log"
	"os"

	"github.com/drillibit/gatorconfig/internal"
)

const defaultUserName = "Lane"

type State struct {
	config *internal.Config
}

func main() {
	cfg, err := internal.Read()
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}
	state := &State{config: &cfg}
	c := commands{ commands: make(map[string]func(*State, command) error) }
	c.register("login", handlerLogin)

	args := os.Args[2:]
	if err := c.run(state, command{name: "login", arguments: args}); err != nil {
		log.Fatalf("Failed to run command: %v", err)
	}
}