package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
	"warehouse-service/internal/domain"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

type IdentityClient interface {
	GetUserByID(userID uuid.UUID, token string) (*domain.UserResponse, error)
}

type identityClient struct {
	baseURL    string
	httpClient *http.Client
}

func resolveIdentityServiceURL() string {
	if val := strings.TrimSpace(os.Getenv("IDENTITY_SERVICE_URL")); val != "" {
		return strings.TrimRight(val, "/")
	}

	_ = godotenv.Load(".env")
	_ = godotenv.Load("warehouse-service/.env")

	if val := strings.TrimSpace(os.Getenv("IDENTITY_SERVICE_URL")); val != "" {
		return strings.TrimRight(val, "/")
	}

	return ""
}

func NewIdentityClient() IdentityClient {
	return &identityClient{
		baseURL:    resolveIdentityServiceURL(),
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *identityClient) GetUserByID(userID uuid.UUID, token string) (*domain.UserResponse, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("IDENTITY_SERVICE_URL is not configured")
	}

	url := fmt.Sprintf("%s/identity/api/v1/users/%s", c.baseURL, userID.String())

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	cleanToken := strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cleanToken))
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
