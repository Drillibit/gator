package main

import "github.com/drillibit/gatorconfig/internal"

type command struct {
	name string
	arguments []string
}

type commands struct {
	commands map[string]func(*State, command) error
}

type State struct {
	config *internal.Config
}

func (c *commands) run(s *State, cmd command) error {
	return c.commands[cmd.name](s, cmd)
}

func (c *commands) register(name string, f func(*State, command) error) {
	c.commands[name] = f
}