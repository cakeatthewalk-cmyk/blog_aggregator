package main

import (
	"context"
	"fmt"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/config"
	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	theCommand, ok := c.cmds[cmd.name]
	if !ok {
		return fmt.Errorf("Command %s does not exist!", cmd.name)
	}
	err := theCommand(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		u, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, u)
	}

}
