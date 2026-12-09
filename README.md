# KeyBase CLI

Go command-line client for [`keybase-server`](https://github.com/prohv/keybase-server) with OS-keystore credential storage and ephemeral in-memory secret injection.

---

## Build & Install

```bash
go build -o keybase .
```

Or run directly:

```bash
go run . --help
```

---

## Security Features

* **OS Keystore Credentials (`go-keyring`)**: Auth tokens (User JWTs or `kb_proj_*` project-scoped tokens) are stored in Windows Credential Manager, macOS Keychain, or Linux Secret Service—never written in plaintext to `~/.keybase/config.json`.
* **Ephemeral In-Memory Injection (`keybase run`)**: Fetches project secrets strictly into process memory (`cmd.Env`) without touching disk or leaving `.env` files behind.
* **Safe `.env` Merging (`keybase update`)**: Preserves comments, blank lines, and local-only variables while atomically updating managed keys (`0600`).

---

## Commands

### `keybase login`
Authenticate using email/password (User JWT) or a project-scoped token:

```bash
# Interactive User JWT login
keybase login --server https://your-server.onrender.com

# Project-scoped token login (ideal for CI/CD or single-project workflows)
keybase login --server https://your-server.onrender.com --token kb_proj_... --project-id 42
```

### `keybase use`
Select or switch the active project (User JWT sessions):

```bash
keybase use --project-id 42
# Or interactive picker:
keybase use
```

### `keybase status`
Display active server URL, auth mode, and project without exposing raw credentials:

```bash
keybase status
```

### `keybase run`
Inject project secrets into a child process in memory (zero `.env` files on disk):

```bash
keybase run -- npm run dev
keybase run --project-id 42 -- go run ./cmd/server
keybase run --preserve-local -- node index.js
```

### `keybase fetch`
Print project secrets to stdout in `env`, `sh`, or `json` format:

```bash
keybase fetch --format env
eval "$(keybase fetch --format sh)"
keybase fetch --format json
```

### `keybase update`
Merge project secrets into a local `.env` file while preserving comments and local variables:

```bash
keybase update
keybase update --file .env.local
```

### `keybase logout`
Remove the saved token from the OS keyring and delete `~/.keybase/config.json`:

```bash
keybase logout
```

---

## Verification

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build ./...
```
