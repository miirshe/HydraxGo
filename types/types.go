package types

import "time"

// AuthResult represents the result of an authentication attempt
type AuthResult struct {
	Success   bool      `json:"success"`
	Target    string    `json:"target"`
	Protocol  string    `json:"protocol"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Timestamp time.Time `json:"timestamp"`
	Error     error     `json:"error,omitempty"`
}

// Task represents a single authentication attempt to be processed by a worker
type Task struct {
	Target   string `json:"target"`
	Protocol string `json:"protocol"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Protocol defines the interface that all authentication protocol implementations must satisfy
type Protocol interface {
	// Name returns the protocol name (e.g., "ssh", "ftp", "http_basic")
	Name() string

	// Authenticate attempts to authenticate with the given credentials
	Authenticate(target, username, password string) (*AuthResult, error)

	// ValidateTarget validates that the target format is correct for this protocol
	ValidateTarget(target string) error
}
