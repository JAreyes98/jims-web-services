package service

import (
	"catalog-service/internal/domain"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/google/uuid"
)

type IdentityClient interface {
	GetUserByID(userID uuid.UUID, token string) (*domain.UserResponse, error)
}

type identityClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewIdentityClient() IdentityClient {
	url := os.Getenv("IDENTITY_SERVICE_URL")
	if url == "" {
		url = "http://identity-service:8081" // Fallback por defecto en Docker
	}
	return &identityClient{
		baseURL:    url,
		httpClient: &http.Client{},
	}
}

func (c *identityClient) GetUserByID(userID uuid.UUID, token string) (*domain.UserResponse, error) {
	url := fmt.Sprintf("%s/identity/api/v1/users/%s", c.baseURL, userID.String())

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch user from identity service, status: %d", resp.StatusCode)
	}

	var user domain.UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}
