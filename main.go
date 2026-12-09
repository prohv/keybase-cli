package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"keybase-cli/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "-h", "--help", "help":
		printUsage()
		return
	}

	app, err := cli.NewDefaultApp()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	args := os.Args[2:]

	switch os.Args[1] {
	case "login":
		err = app.RunLogin(ctx, args)
	case "logout":
		err = app.RunLogout()
	case "status":
		err = app.RunStatus(ctx, args)
	case "use":
		err = app.RunUse(ctx, args)
	case "fetch":
		err = app.RunFetch(ctx, args)
	case "update":
		err = app.RunUpdate(ctx, args)
	case "run":
		err = app.RunExec(ctx, args)
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		var exitErr *cli.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`keybase — manage API keys via a remote keybase-server

Usage:
  keybase <command> [options]

Commands:
  login   Authenticate with email/password or a project-scoped token
  logout  Remove saved credentials from OS keyring
  status  Show active server, auth mode, and project
  use     Select the active project
  fetch   Export API keys in env, sh, or json format
  update  Merge API keys into a local .env file
  run     Inject secrets into a child process in memory (no .env file)

Run 'keybase <command> --help' for details.`)
}
