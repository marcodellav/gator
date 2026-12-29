package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	cmdToHandler map[string]func(*state, command) error
}

// This method runs a given command with the provided state if it exists.
func (c *commands) run(s *state, cmd command) error {

	handler, ok := c.cmdToHandler[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}

	return handler(s, cmd)
}

// This method registers a new handler function for a command name.
func (c *commands) register(name string, f func(*state, command) error) {

	c.cmdToHandler[name] = f

}
