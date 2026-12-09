package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

const (
	KeyringService = "keybase-cli"
	KeyringAccount = "auth-token"
)

var (
	ErrNoConfig       = errors.New("not logged in: run `keybase login` first")
	ErrSecretNotFound = errors.New("secret not found in OS keyring")
)

// SecretStore abstracts OS-level credential storage for testability.
type SecretStore interface {
	Get(service, account string) (string, error)
	Set(service, account, secret string) error
	Delete(service, account string) error
}

// KeyringStore stores credentials in Windows Credential Manager, macOS Keychain,
// or Linux Secret Service via go-keyring.
type KeyringStore struct{}

func (KeyringStore) Get(service, account string) (string, error) {
	val, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrSecretNotFound
	}
	return val, err
}

func (KeyringStore) Set(service, account, secret string) error {
	return keyring.Set(service, account, secret)
}

func (KeyringStore) Delete(service, account string) error {
	err := keyring.Delete(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return ErrSecretNotFound
	}
	return err
}

// MemoryStore is an in-memory SecretStore implementation for unit tests.
type MemoryStore struct {
	mu   sync.Mutex
	data map[string]string
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]string)}
}

func (m *MemoryStore) key(service, account string) string {
	return service + "\x00" + account
}

func (m *MemoryStore) Get(service, account string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	val, ok := m.data[m.key(service, account)]
	if !ok {
		return "", ErrSecretNotFound
	}
	return val, nil
}

func (m *MemoryStore) Set(service, account, secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[m.key(service, account)] = secret
	return nil
}

func (m *MemoryStore) Delete(service, account string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(service, account)
	if _, ok := m.data[k]; !ok {
		return ErrSecretNotFound
	}
	delete(m.data, k)
	return nil
}

// Config holds non-sensitive CLI configuration on disk and keeps Token strictly
// in the OS keyring (`json:"-"` prevents plaintext persistence).
type Config struct {
	Token       string `json:"-"`
	BaseURL     string `json:"base_url"`
	ProjectID   int    `json:"project_id,omitempty"`
	ProjectName string `json:"project_name,omitempty"`
}

// Store coordinates config.json persistence alongside SecretStore credentials.
type Store struct {
	configPath string
	secrets    SecretStore
}

// NewStore builds a Store with explicit file path and SecretStore.
func NewStore(configPath string, secrets SecretStore) *Store {
	return &Store{
		configPath: configPath,
		secrets:    secrets,
	}
}

// DefaultStore returns a Store backed by ~/.keybase/config.json and OS keyring.
func DefaultStore() (*Store, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	return NewStore(p, KeyringStore{}), nil
}

func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".keybase"), nil
}

func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func (s *Store) Load() (*Config, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNoConfig
		}
		return nil, err
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}

	if s.secrets != nil {
		tok, err := s.secrets.Get(KeyringService, KeyringAccount)
		if err != nil && !errors.Is(err, ErrSecretNotFound) {
			return nil, err
		}
		c.Token = tok
	}

	return &c, nil
}

func (s *Store) Save(c *Config) error {
	if c == nil {
		return errors.New("config cannot be nil")
	}

	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(s.configPath, data, 0600); err != nil {
		return err
	}

	if s.secrets != nil && c.Token != "" {
		if err := s.secrets.Set(KeyringService, KeyringAccount, c.Token); err != nil {
			return err
		}
	}

	return nil
}

func (s *Store) Delete() error {
	if err := os.Remove(s.configPath); err != nil && !os.IsNotExist(err) {
		return err
	}

	if s.secrets != nil {
		if err := s.secrets.Delete(KeyringService, KeyringAccount); err != nil && !errors.Is(err, ErrSecretNotFound) {
			return err
		}
	}

	return nil
}

// Package-level helpers using DefaultStore.

func Load() (*Config, error) {
	s, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return s.Load()
}

func Save(c *Config) error {
	s, err := DefaultStore()
	if err != nil {
		return err
	}
	return s.Save(c)
}

func Delete() error {
	s, err := DefaultStore()
	if err != nil {
		return err
	}
	return s.Delete()
}
