package protocols

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/credential-brute-forcer/types"
)

// HTTPBasic implements the Protocol interface for HTTP Basic Authentication
type HTTPBasic struct {
	timeout time.Duration
	client  *http.Client
}

// NewHTTPBasic creates a new HTTP Basic Auth protocol instance
func NewHTTPBasic(timeout time.Duration) *HTTPBasic {
	return &HTTPBasic{
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Don't follow redirects, treat them as authentication failure
				return http.ErrUseLastResponse
			},
		},
	}
}

// Name returns the protocol name
func (h *HTTPBasic) Name() string {
	return "http_basic"
}

// ValidateTarget validates that the target format is correct for HTTP Basic Auth
func (h *HTTPBasic) ValidateTarget(target string) error {
	// Parse URL to validate format
	parsedURL, err := url.Parse(target)
	if err != nil {
		return fmt.Errorf("invalid HTTP target URL: %w", err)
	}

	// Check scheme
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("invalid HTTP scheme, expected http or https, got: %s", parsedURL.Scheme)
	}

	// Check host
	if parsedURL.Host == "" {
		return fmt.Errorf("empty host in HTTP target: %s", target)
	}

	return nil
}

// Authenticate attempts to authenticate via HTTP Basic Auth
func (h *HTTPBasic) Authenticate(target, username, password string) (*types.AuthResult, error) {
	result := &types.AuthResult{
		Success:   false,
		Target:    target,
		Protocol:  h.Name(),
		Username:  username,
		Password:  password,
		Timestamp: time.Now(),
	}

	// Create HTTP request
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to create HTTP request: %w", err)
		return result, err
	}

	// Add Basic Auth header
	auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	req.Header.Add("Authorization", "Basic "+auth)

	// Add User-Agent to appear more legitimate
	req.Header.Add("User-Agent", "Mozilla/5.0 (compatible; credential-brute-forcer/1.0)")

	// Perform request
	resp, err := h.client.Do(req)
	if err != nil {
		// Check if this is a network error
		if h.IsNetworkError(err) {
			result.Error = fmt.Errorf("HTTP network error: %w", err)
			return result, err
		}
		result.Error = fmt.Errorf("HTTP request failed: %w", err)
		return result, err
	}
	defer resp.Body.Close()

	// Analyze response status
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent:
		// Success status codes
		result.Success = true
		return result, nil

	case http.StatusUnauthorized:
		// Authentication failed
		result.Error = fmt.Errorf("authentication failed (401 Unauthorized)")
		return result, nil

	case http.StatusForbidden:
		// Forbidden - credentials might be valid but access denied
		// This could be considered a success in some contexts
		result.Error = fmt.Errorf("access forbidden (403 Forbidden)")
		return result, nil

	case http.StatusNotFound:
		// Not found - target might not exist or require auth
		result.Error = fmt.Errorf("target not found (404 Not Found)")
		return result, nil

	case http.StatusMethodNotAllowed:
		// Method not allowed - try with different method
		return h.authenticateWithPost(target, username, password, result)

	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		// Server errors - might be temporary
		result.Error = fmt.Errorf("server error (%d %s)", resp.StatusCode, resp.Status)
		return result, fmt.Errorf("server error")

	default:
		// Other status codes
		result.Error = fmt.Errorf("unexpected HTTP status: %d %s", resp.StatusCode, resp.Status)
		return result, nil
	}
}

// authenticateWithPost tries authentication with POST method
func (h *HTTPBasic) authenticateWithPost(target, username, password string, result *types.AuthResult) (*types.AuthResult, error) {
	// Create POST request
	req, err := http.NewRequest("POST", target, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to create HTTP POST request: %w", err)
		return result, err
	}

	// Add Basic Auth header
	auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	req.Header.Add("Authorization", "Basic "+auth)
	req.Header.Add("User-Agent", "Mozilla/5.0 (compatible; credential-brute-forcer/1.0)")
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Perform request
	resp, err := h.client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("HTTP POST request failed: %w", err)
		return result, err
	}
	defer resp.Body.Close()

	// Analyze response status
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent:
		result.Success = true
		return result, nil
	case http.StatusUnauthorized:
		result.Error = fmt.Errorf("authentication failed (401 Unauthorized)")
		return result, nil
	default:
		result.Error = fmt.Errorf("unexpected HTTP POST status: %d %s", resp.StatusCode, resp.Status)
		return result, nil
	}
}

// IsNetworkError checks if an error is network-related
func (h *HTTPBasic) IsNetworkError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()
	networkErrors := []string{
		"connection refused",
		"connection reset",
		"network unreachable",
		"host unreachable",
		"timeout",
		"i/o timeout",
		"no route to host",
		"dial tcp",
		"context deadline exceeded",
	}

	for _, netErr := range networkErrors {
		if strings.Contains(strings.ToLower(errStr), netErr) {
			return true
		}
	}

	// Check for URL errors which might indicate network issues
	if strings.Contains(errStr, "dial") || strings.Contains(errStr, "lookup") {
		return true
	}

	return false
}
