package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"
)

// RunFetch exports project secrets to stdout in env, sh, or json format.
func (a *App) RunFetch(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("fetch", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	formatFlag := fs.String("format", "env", "Output format: env, sh, or json")
	projectIDFlag := fs.Int("project-id", 0, "Project ID override")
	if err := fs.Parse(args); err != nil {
		return err
	}

	format := strings.ToLower(strings.TrimSpace(*formatFlag))
	if format != "env" && format != "sh" && format != "json" {
		return fmt.Errorf("invalid format %q: must be env, sh, or json", format)
	}

	_, c, projectID, err := a.loadAuthorizedClient(*projectIDFlag)
	if err != nil {
		return err
	}
	if projectID <= 0 {
		return errors.New("no project selected: pass --project-id or run `keybase use`")
	}

	if format == "json" {
		keys, err := c.ExportKeysJSON(ctx, projectID)
		if err != nil {
			return err
		}
		kv := make(map[string]string, len(keys))
		for _, k := range keys {
			kv[k.Name] = k.Value
		}
		encoded, err := json.MarshalIndent(kv, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(a.Stdout, string(encoded))
		return nil
	}

	raw, err := c.ExportKeysRaw(ctx, projectID, format)
	if err != nil {
		return err
	}
	fmt.Fprint(a.Stdout, raw)
	return nil
}
