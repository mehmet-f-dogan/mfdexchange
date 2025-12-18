package config

import (
	"fmt"
	"os"
	"sync"

	vault "github.com/hashicorp/vault/api"
)

type vaultService struct {
	client *vault.Client
	cache  map[string]interface{}
	mu     sync.RWMutex
	path   string
}

func newVaultService(vaultAddr, token string) (*vaultService, error) {
	if vaultAddr == "" {
		vaultAddr = os.Getenv("VAULT_ADDR")
		if vaultAddr == "" {
			vaultAddr = "http://localhost:8200"
		}
	}

	if token == "" {
		token = os.Getenv("VAULT_TOKEN")
	}

	config := vault.DefaultConfig()
	config.Address = vaultAddr

	client, err := vault.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create vault client: %w", err)
	}

	if token != "" {
		client.SetToken(token)
	}

	svc := &vaultService{
		client: client,
		cache:  make(map[string]interface{}),
		path:   "secret/data/mfdexchange",
	}

	return svc, nil
}

func (s *vaultService) GetOrDefault(key string, defaultValue any) (string, bool) {
	s.mu.RLock()
	if val, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		if str, ok := val.(string); ok {
			return str, true
		}
		return fmt.Sprintf("%v", val), true
	}
	s.mu.RUnlock()

	secret, err := s.client.Logical().Read(s.path)
	if err != nil || secret == nil || secret.Data == nil {
		return fmt.Sprintf("%v", defaultValue), false
	}

	data, ok := secret.Data["data"].(map[string]interface{})
	if !ok {
		return fmt.Sprintf("%v", defaultValue), false
	}

	val, ok := data[key]
	if !ok {
		return fmt.Sprintf("%v", defaultValue), false
	}

	s.mu.Lock()
	s.cache[key] = val
	s.mu.Unlock()

	if str, ok := val.(string); ok {
		return str, true
	}

	return fmt.Sprintf("%v", val), true
}

func (s *vaultService) Set(key string, value interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cache[key] = value

	data := map[string]interface{}{
		"data": s.cache,
	}

	_, err := s.client.Logical().Write(s.path, data)
	if err != nil {
		return fmt.Errorf("failed to write to vault: %w", err)
	}

	return nil
}
