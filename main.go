package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "login":
		fmt.Println("login: not yet implemented")
	case "fetch":
		fmt.Println("fetch: not yet implemented")
	case "update":
		fmt.Println("update: not yet implemented")
	case "status":
		fmt.Println("status: not yet implemented")
	case "logout":
		fmt.Println("logout: not yet implemented")
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`keybase — manage API keys via a remote keybase server

Usage:
  keybase <command> [options]

Commands:
  login   Authenticate with a keybase token
  fetch   Export API keys in env, sh, or json format
  update  Merge API keys into a local .env file
  status  Show token and project info
  logout  Remove saved credentials

Run 'keybase <command> --help' for details.`)
}
