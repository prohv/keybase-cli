package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type User struct {
	ID        int     `json:"id"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	Name      *string `json:"name,omitempty"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Team struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	TeamCode  string     `json:"teamCode"`
	CreatedBy *int       `json:"createdBy"`
	CreatedAt *time.Time `json:"createdAt"`
}

type Project struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	TeamID    int        `json:"teamId"`
	CreatedBy *int       `json:"createdBy"`
	CreatedAt *time.Time `json:"createdAt"`
}

type KeyMetadata struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	TeamID    int        `json:"teamId"`
	ProjectID int        `json:"projectId"`
	CreatedBy *int       `json:"createdBy"`
	CreatedAt *time.Time `json:"createdAt"`
}

type ListKeysResponse struct {
	Keys    []KeyMetadata `json:"keys"`
	Page    int           `json:"page"`
	Limit   int           `json:"limit"`
	Total   int           `json:"total"`
	HasMore bool          `json:"hasMore"`
}

type ExportedKey struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type exportKeysJSONResponse struct {
	ProjectID int           `json:"projectId"`
	Format    string        `json:"format"`
	Keys      []ExportedKey `json:"keys"`
}

// Login authenticates with email/password and returns a User JWT + profile.
func (c *Client) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	res, err := doJSON[LoginResponse](ctx, c, http.MethodPost, "/api/v1/auth/login", payload)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// Me retrieves the current authenticated User profile (JWT auth only).
func (c *Client) Me(ctx context.Context) (*User, error) {
	res, err := doJSON[User](ctx, c, http.MethodGet, "/api/v1/auth/me", nil)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ListTeams returns teams the authenticated user belongs to.
func (c *Client) ListTeams(ctx context.Context) ([]Team, error) {
	return doJSON[[]Team](ctx, c, http.MethodGet, "/api/v1/teams", nil)
}

// ListProjects returns projects belonging to teamID.
func (c *Client) ListProjects(ctx context.Context, teamID int) ([]Project, error) {
	path := fmt.Sprintf("/api/v1/projects?team_id=%d", teamID)
	return doJSON[[]Project](ctx, c, http.MethodGet, path, nil)
}

// ListKeys returns paginated secret metadata for projectID (no decryption).
func (c *Client) ListKeys(ctx context.Context, projectID, page, limit int) (*ListKeysResponse, error) {
	path := fmt.Sprintf("/api/v1/projects/%d/keys?page=%d&limit=%d", projectID, page, limit)
	res, err := doJSON[ListKeysResponse](ctx, c, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ExportKeysJSON fetches all decrypted secrets for projectID in JSON format.
func (c *Client) ExportKeysJSON(ctx context.Context, projectID int) ([]ExportedKey, error) {
	path := fmt.Sprintf("/api/v1/projects/%d/keys/export?format=json", projectID)
	res, err := doJSON[exportKeysJSONResponse](ctx, c, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return res.Keys, nil
}

// ExportKeysRaw fetches decrypted secrets in plain-text format ("env" or "sh").
func (c *Client) ExportKeysRaw(ctx context.Context, projectID int, format string) (string, error) {
	path := fmt.Sprintf("/api/v1/projects/%d/keys/export?format=%s", projectID, url.QueryEscape(format))
	return c.doText(ctx, http.MethodGet, path)
}
