package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"keybase-cli/internal/envfile"
)

// RunUpdate fetches project secrets and merges them safely into a local dotenv file.
func (a *App) RunUpdate(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	fileFlag := fs.String("file", ".env", "Path to dotenv file to update")
	projectIDFlag := fs.Int("project-id", 0, "Project ID override")
	if err := fs.Parse(args); err != nil {
		return err
	}

	targetPath := strings.TrimSpace(*fileFlag)
	if targetPath == "" {
		return errors.New("--file cannot be empty")
	}

	_, c, projectID, err := a.loadAuthorizedClient(*projectIDFlag)
	if err != nil {
		return err
	}
	if projectID <= 0 {
		return errors.New("no project selected: pass --project-id or run `keybase use`")
	}

	keys, err := c.ExportKeysJSON(ctx, projectID)
	if err != nil {
		return err
	}

	entries := make([]envfile.Entry, 0, len(keys))
	for _, k := range keys {
		entries = append(entries, envfile.Entry{Name: k.Name, Value: k.Value})
	}

	stats, err := envfile.MergeFile(targetPath, entries)
	if err != nil {
		return fmt.Errorf("failed to update %s: %w", targetPath, err)
	}

	fmt.Fprintf(a.Stdout, "Updated %s (%d added, %d updated, %d local preserved).\n",
		targetPath, stats.Added, stats.Updated, stats.Preserved)
	return nil
}
