package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"keybase-cli/config"
	"keybase-cli/internal/client"
)

// RunLogin authenticates with keybase-server using either a project-scoped token
// (`--token kb_proj_...`) or email/password credentials (User JWT).
func (a *App) RunLogin(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)

	defaultServer := strings.TrimSpace(os.Getenv("KEYBASE_SERVER_URL"))
	if existing, err := a.Store.Load(); err == nil && existing.BaseURL != "" && defaultServer == "" {
		defaultServer = existing.BaseURL
	}
	if defaultServer == "" {
		defaultServer = defaultServerURL
	}

	serverURL := fs.String("server", defaultServer, "KeyBase server base URL")
	emailFlag := fs.String("email", "", "Account email address (for User JWT login)")
	passwordFlag := fs.String("password", "", "Account password (prefer interactive prompt)")
	tokenFlag := fs.String("token", "", "Project-scoped token (kb_proj_...) or JWT")
	projectIDFlag := fs.Int("project-id", 0, "Project ID to bind as default")
	projectNameFlag := fs.String("project-name", "", "Optional friendly project label")

	if err := fs.Parse(args); err != nil {
		return err
	}

	baseURL := strings.TrimRight(strings.TrimSpace(*serverURL), "/")
	if baseURL == "" {
		return errors.New("--server cannot be empty")
	}

	rawToken := strings.TrimSpace(*tokenFlag)
	if rawToken != "" {
		return a.loginWithToken(ctx, baseURL, rawToken, *projectIDFlag, strings.TrimSpace(*projectNameFlag))
	}

	return a.loginWithCredentials(ctx, baseURL, strings.TrimSpace(*emailFlag), *passwordFlag, *projectIDFlag, strings.TrimSpace(*projectNameFlag))
}

func (a *App) loginWithToken(ctx context.Context, baseURL, rawToken string, projectID int, projectName string) error {
	c := client.New(baseURL, rawToken)

	if strings.HasPrefix(rawToken, "kb_proj_") {
		if projectID <= 0 {
			return errors.New("--project-id is required when logging in with a project-scoped token")
		}
		if _, err := c.ListKeys(ctx, projectID, 1, 1); err != nil {
			return fmt.Errorf("token validation failed: %w", err)
		}
	} else {
		if _, err := c.Me(ctx); err != nil {
			return fmt.Errorf("token validation failed: %w", err)
		}
	}

	cfg := &config.Config{
		Token:       rawToken,
		BaseURL:     baseURL,
		ProjectID:   projectID,
		ProjectName: projectName,
	}
	if err := a.Store.Save(cfg); err != nil {
		return fmt.Errorf("failed to save credentials: %w", err)
	}

	if projectID > 0 {
		fmt.Fprintf(a.Stdout, "Logged in to %s (project %d).\n", baseURL, projectID)
	} else {
		fmt.Fprintf(a.Stdout, "Logged in to %s.\n", baseURL)
	}
	return nil
}

func (a *App) loginWithCredentials(ctx context.Context, baseURL, email, password string, projectID int, projectName string) error {
	if email == "" {
		var err error
		email, err = a.promptLine("Email: ")
		if err != nil {
			return err
		}
	}
	if email == "" {
		return errors.New("email is required")
	}

	if password == "" {
		var err error
		password, err = a.ReadSecret("Password: ")
		if err != nil {
			return err
		}
	}
	if password == "" {
		return errors.New("password is required")
	}

	c := client.New(baseURL, "")
	res, err := c.Login(ctx, email, password)
	if err != nil {
		return err
	}

	cfg := &config.Config{
		Token:       res.Token,
		BaseURL:     baseURL,
		ProjectID:   projectID,
		ProjectName: projectName,
	}
	if err := a.Store.Save(cfg); err != nil {
		return fmt.Errorf("failed to save credentials: %w", err)
	}

	fmt.Fprintf(a.Stdout, "Logged in as %s on %s.\n", res.User.Email, baseURL)
	if projectID == 0 {
		fmt.Fprintln(a.Stdout, "Tip: run `keybase use --project-id <id>` to set an active project.")
	}
	return nil
}

// RunLogout clears the OS keyring token and removes ~/.keybase/config.json.
func (a *App) RunLogout() error {
	if err := a.Store.Delete(); err != nil {
		return fmt.Errorf("failed to clear credentials: %w", err)
	}
	fmt.Fprintln(a.Stdout, "Logged out and removed saved credentials from OS keyring.")
	return nil
}
