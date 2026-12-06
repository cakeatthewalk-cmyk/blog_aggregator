package main

import (
	"fmt"
	"os"

	"database/sql"

	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/config"
	"github.com/cakeatthewalk-cmyk/blog_aggregator.git/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		fmt.Println("Problem using database")
		os.Exit(1)
	}
	q := database.New(db)

	s := state{&cfg, q}

	cds := make(map[string]func(*state, command) error)
	cmds := commands{cds}
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Not enough arguments!!!")
		os.Exit(1)
	}

	args = args[1:]

	cmd := command{args[0], args[1:]}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerGetFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", handlerBrowse)
	err = cmds.run(&s, cmd)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
