package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
	"keybase-cli/config"
	"keybase-cli/internal/client"
)

const defaultServerURL = "http://localhost:8080"

// App coordinates CLI command execution with injectable I/O and credential storage.
type App struct {
	Store      *config.Store
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	ReadSecret func(prompt string) (string, error)
}

// NewDefaultApp builds an App wired to standard OS I/O and the OS keyring config store.
func NewDefaultApp() (*App, error) {
	store, err := config.DefaultStore()
	if err != nil {
		return nil, err
	}
	app := &App{
		Store:  store,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
	app.ReadSecret = app.defaultReadSecret
	return app, nil
}

func (a *App) defaultReadSecret(prompt string) (string, error) {
	fmt.Fprint(a.Stderr, prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		raw, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(a.Stderr)
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
	reader := bufio.NewReader(a.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (a *App) promptLine(prompt string) (string, error) {
	fmt.Fprint(a.Stderr, prompt)
	reader := bufio.NewReader(a.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func (a *App) loadAuthorizedClient(projectOverride int) (*config.Config, *client.Client, int, error) {
	cfg, err := a.Store.Load()
	if err != nil {
		return nil, nil, 0, err
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, nil, 0, config.ErrNoConfig
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, nil, 0, errors.New("server URL missing from config: run `keybase login`")
	}

	projectID := cfg.ProjectID
	if projectOverride > 0 {
		projectID = projectOverride
	}

	return cfg, client.New(cfg.BaseURL, cfg.Token), projectID, nil
}
