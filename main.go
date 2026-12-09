package main

import (
	"context"
	"fmt"
	"os"

	"keybase-cli/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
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
		fmt.Fprintln(os.Stderr, "status: not yet implemented")
	case "use":
		fmt.Fprintln(os.Stderr, "use: not yet implemented")
	case "fetch":
		fmt.Fprintln(os.Stderr, "fetch: not yet implemented")
	case "update":
		fmt.Fprintln(os.Stderr, "update: not yet implemented")
	case "run":
		fmt.Fprintln(os.Stderr, "run: not yet implemented")
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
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
