package auth

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const serviceName = "habitmcp-cli"

type Manager struct {
	currentUsername *string
	currentToken    *string
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) SaveToken(username, token string) error {
	if err := keyring.Set(serviceName, username, token); err != nil {
		return fmt.Errorf("failed to save token to keyring: %w", err)
	}
	m.currentUsername = &username
	m.currentToken = &token
	return nil
}

func (m *Manager) GetToken(username *string) (*string, error) {
	user := username
	if user == nil {
		user = m.currentUsername
	}

	if user == nil {
		return nil, nil
	}

	token, err := keyring.Get(serviceName, *user)
	if err != nil {
		if err == keyring.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}

	m.currentToken = &token
	m.currentUsername = user
	return &token, nil
}

func (m *Manager) DeleteToken(username *string) error {
	user := username
	if user == nil {
		user = m.currentUsername
	}

	if user == nil {
		return nil
	}

	if err := keyring.Delete(serviceName, *user); err != nil {
		if err != keyring.ErrNotFound {
			return err
		}
	}

	if user == m.currentUsername {
		m.currentUsername = nil
		m.currentToken = nil
	}

	return nil
}

func (m *Manager) GetCurrentUsername() *string {
	return m.currentUsername
}

func (m *Manager) SetCurrentUsername(username string) error {
	m.currentUsername = &username
	_, err := m.GetToken(&username)
	return err
}

func (m *Manager) IsAuthenticated() bool {
	return m.currentToken != nil
}

func (m *Manager) Clear() {
	m.currentUsername = nil
	m.currentToken = nil
}
