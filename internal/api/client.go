package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/jpzk/habitmcp-tui/internal/auth"
	"github.com/jpzk/habitmcp-tui/internal/config"
	"github.com/jpzk/habitmcp-tui/internal/models"
)

type Client struct {
	httpClient  *http.Client
	baseURL     string
	authManager *auth.Manager
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (%d): %s", e.StatusCode, e.Message)
}

func NewClient(authManager *auth.Manager, cfg *config.Config) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:     cfg.APIURL,
		authManager: authManager,
	}
}

func (c *Client) getHeaders() map[string]string {
	headers := map[string]string{
		"Content-Type": "application/json",
	}

	if c.authManager.IsAuthenticated() {
		if token, _ := c.authManager.GetToken(nil); token != nil {
			headers["Authorization"] = "Bearer " + *token
		}
	}

	return headers
}

func (c *Client) doRequest(method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.httpClient.Do(req)
}

func (c *Client) handleResponse(resp *http.Response, result interface{}) error {
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		var errorData struct {
			Detail string `json:"detail"`
		}
		if err := json.Unmarshal(body, &errorData); err == nil && errorData.Detail != "" {
			return &APIError{StatusCode: resp.StatusCode, Message: errorData.Detail}
		}
		return &APIError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}

	if result != nil {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return json.Unmarshal(body, result)
	}

	return nil
}

func (c *Client) Login(username, password string) (*models.Token, error) {
	formData := url.Values{}
	formData.Set("username", username)
	formData.Set("password", password)

	req, err := http.NewRequest("POST", c.baseURL+"/token", bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var token models.Token
	if err := c.handleResponse(resp, &token); err != nil {
		return nil, err
	}

	if err := c.authManager.SaveToken(username, token.AccessToken); err != nil {
		return nil, err
	}

	return &token, nil
}

func (c *Client) Register(username, password string) (*models.User, error) {
	data := map[string]string{
		"username": username,
		"password": password,
	}

	resp, err := c.doRequest("POST", "/register", data, nil)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var user models.User
	if err := c.handleResponse(resp, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (c *Client) GetCurrentUser() (*models.User, error) {
	resp, err := c.doRequest("GET", "/users/me", nil, c.getHeaders())
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var user models.User
	if err := c.handleResponse(resp, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (c *Client) GetHabits() ([]models.Habit, error) {
	resp, err := c.doRequest("GET", "/habits", nil, c.getHeaders())
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var habits []models.Habit
	if err := c.handleResponse(resp, &habits); err != nil {
		return nil, err
	}

	return habits, nil
}

func (c *Client) CreateHabit(habit *models.HabitCreate) (*models.Habit, error) {
	resp, err := c.doRequest("POST", "/habits", habit, c.getHeaders())
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var createdHabit models.Habit
	if err := c.handleResponse(resp, &createdHabit); err != nil {
		return nil, err
	}

	return &createdHabit, nil
}

func (c *Client) UpdateHabit(habitID int, habit *models.HabitUpdate) (*models.Habit, error) {
	resp, err := c.doRequest("PUT", fmt.Sprintf("/habits/%d", habitID), habit, c.getHeaders())
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}

	var updatedHabit models.Habit
	if err := c.handleResponse(resp, &updatedHabit); err != nil {
		return nil, err
	}

	return &updatedHabit, nil
}

func (c *Client) DeleteHabit(habitID int) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/habits/%d", habitID), nil, c.getHeaders())
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}

	return c.handleResponse(resp, nil)
}

func (c *Client) CompleteHabit(habitID int, date string) error {
	data := map[string]string{"date": date}
	resp, err := c.doRequest("POST", fmt.Sprintf("/habits/%d/complete", habitID), data, c.getHeaders())
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}

	return c.handleResponse(resp, nil)
}

func (c *Client) UncompleteHabit(habitID int, date string) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/habits/%d/complete/%s", habitID, date), nil, c.getHeaders())
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}

	return c.handleResponse(resp, nil)
}
