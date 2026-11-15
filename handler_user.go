package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("there were no arguments")
	}

	username := cmd.args[0]
	_, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(username)
	if err != nil {
		return err
	}
	fmt.Println("User name was set!")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Improper number of arguments for registration!")
	}
	username := cmd.args[0]
	par := database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Name: username}

	_, err := s.db.CreateUser(context.Background(), par)

	if err != nil {
		return err
	}
	s.cfg.SetUser(username)
	fmt.Printf("User %s was added", username)
	return nil
}
