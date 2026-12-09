package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"keybase-cli/internal/client"
)

// RunStatus prints current authentication mode, server URL, and active project.
func (a *App) RunStatus(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, c, projectID, err := a.loadAuthorizedClient(0)
	if err != nil {
		return err
	}

	fmt.Fprintf(a.Stdout, "Server:  %s\n", cfg.BaseURL)

	if strings.HasPrefix(cfg.Token, "kb_proj_") {
		fmt.Fprintln(a.Stdout, "Auth:    Project-Scoped Token (kb_proj_***)")
		if projectID <= 0 {
			return errors.New("no project bound to scoped token")
		}
		meta, err := c.ListKeys(ctx, projectID, 1, 1)
		if err != nil {
			return fmt.Errorf("token check failed: %w", err)
		}
		printProjectLine(a, projectID, cfg.ProjectName)
		fmt.Fprintf(a.Stdout, "Status:  Authenticated (%d secret(s) in project)\n", meta.Total)
		return nil
	}

	user, err := c.Me(ctx)
	if err != nil {
		return fmt.Errorf("session check failed: %w", err)
	}
	fmt.Fprintf(a.Stdout, "Auth:    User JWT (%s, id=%d)\n", user.Email, user.ID)
	printProjectLine(a, projectID, cfg.ProjectName)
	fmt.Fprintln(a.Stdout, "Status:  Authenticated")
	return nil
}

// RunUse selects the active project for User JWT sessions.
func (a *App) RunUse(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("use", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	projectIDFlag := fs.Int("project-id", 0, "Project ID to activate")
	projectNameFlag := fs.String("project-name", "", "Optional project name")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, c, _, err := a.loadAuthorizedClient(0)
	if err != nil {
		return err
	}

	if strings.HasPrefix(cfg.Token, "kb_proj_") {
		return fmt.Errorf("project-scoped tokens are bound to project %d; login with a different token or User JWT to switch projects", cfg.ProjectID)
	}

	targetID := *projectIDFlag
	targetName := strings.TrimSpace(*projectNameFlag)

	if targetID <= 0 {
		id, name, err := a.pickProjectInteractively(ctx, c)
		if err != nil {
			return err
		}
		targetID = id
		if targetName == "" {
			targetName = name
		}
	}

	if _, err := c.ListKeys(ctx, targetID, 1, 1); err != nil {
		return fmt.Errorf("cannot access project %d: %w", targetID, err)
	}

	cfg.ProjectID = targetID
	if targetName != "" {
		cfg.ProjectName = targetName
	}
	if err := a.Store.Save(cfg); err != nil {
		return fmt.Errorf("failed to update config: %w", err)
	}

	printProjectLine(a, cfg.ProjectID, cfg.ProjectName)
	return nil
}

func (a *App) pickProjectInteractively(ctx context.Context, c *client.Client) (int, string, error) {
	teams, err := c.ListTeams(ctx)
	if err != nil {
		return 0, "", err
	}
	if len(teams) == 0 {
		return 0, "", errors.New("no teams found for this account")
	}

	var all []client.Project
	for _, t := range teams {
		projects, err := c.ListProjects(ctx, t.ID)
		if err != nil {
			return 0, "", err
		}
		all = append(all, projects...)
	}
	if len(all) == 0 {
		return 0, "", errors.New("no projects found")
	}

	fmt.Fprintln(a.Stderr, "Available projects:")
	for i, p := range all {
		fmt.Fprintf(a.Stderr, "  [%d] %s (id=%d, team=%d)\n", i+1, p.Name, p.ID, p.TeamID)
	}

	choiceStr, err := a.promptLine("Select project number: ")
	if err != nil {
		return 0, "", err
	}
	idx, err := strconv.Atoi(choiceStr)
	if err != nil || idx < 1 || idx > len(all) {
		return 0, "", errors.New("invalid project selection")
	}
	selected := all[idx-1]
	return selected.ID, selected.Name, nil
}

func printProjectLine(a *App, projectID int, projectName string) {
	if projectID <= 0 {
		fmt.Fprintln(a.Stdout, "Project: (none selected — run `keybase use --project-id <id>`)")
		return
	}
	if projectName != "" {
		fmt.Fprintf(a.Stdout, "Project: %s (id=%d)\n", projectName, projectID)
		return
	}
	fmt.Fprintf(a.Stdout, "Project: id=%d\n", projectID)
}
