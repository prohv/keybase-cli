package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"keybase-cli/internal/client"
	"keybase-cli/internal/envfile"
)

// ExitError propagates a child process's non-zero exit code without masking it.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("command exited with status %d", e.Code)
}

// RunExec fetches secrets into RAM and injects them directly into a child process's
// environment without writing any .env file to disk.
func (a *App) RunExec(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	projectIDFlag := fs.Int("project-id", 0, "Project ID override")
	preserveLocal := fs.Bool("preserve-local", false, "Do not overwrite already-set local environment variables")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cmdArgs := fs.Args()
	if len(cmdArgs) > 0 && cmdArgs[0] == "--" {
		cmdArgs = cmdArgs[1:]
	}
	if len(cmdArgs) == 0 {
		return errors.New("usage: keybase run [--project-id <id>] -- <command> [args...]")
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

	mergedEnv := MergeProcessEnv(os.Environ(), keys, !*preserveLocal)

	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Env = mergedEnv
	cmd.Stdin = a.Stdin
	cmd.Stdout = a.Stdout
	cmd.Stderr = a.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start %s: %w", cmdArgs[0], err)
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	doneCh := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-sigCh:
				if cmd.Process != nil {
					_ = cmd.Process.Signal(sig)
				}
			case <-doneCh:
				return
			}
		}
	}()

	waitErr := cmd.Wait()
	close(doneCh)
	signal.Stop(sigCh)

	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			return &ExitError{Code: exitErr.ExitCode()}
		}
		return waitErr
	}
	return nil
}

// MergeProcessEnv merges vault secrets onto baseEnv strictly in memory.
func MergeProcessEnv(baseEnv []string, keys []client.ExportedKey, overwrite bool) []string {
	type envEntry struct {
		key string
		val string
	}

	norm := func(k string) string {
		if runtime.GOOS == "windows" {
			return strings.ToUpper(k)
		}
		return k
	}

	order := make([]string, 0, len(baseEnv)+len(keys))
	entries := make(map[string]envEntry, len(baseEnv)+len(keys))

	for _, raw := range baseEnv {
		k, v, ok := strings.Cut(raw, "=")
		if !ok {
			continue
		}
		nk := norm(k)
		if _, exists := entries[nk]; !exists {
			order = append(order, nk)
		}
		entries[nk] = envEntry{key: k, val: v}
	}

	for _, item := range keys {
		safeName := envfile.SanitizeKey(item.Name)
		nk := norm(safeName)
		if _, exists := entries[nk]; exists {
			if !overwrite {
				continue
			}
			entries[nk] = envEntry{key: safeName, val: item.Value}
			continue
		}
		order = append(order, nk)
		entries[nk] = envEntry{key: safeName, val: item.Value}
	}

	result := make([]string, 0, len(order))
	for _, nk := range order {
		e := entries[nk]
		result = append(result, e.key+"="+e.val)
	}
	return result
}
