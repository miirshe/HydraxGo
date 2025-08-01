package protocols

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/credential-brute-forcer/types"
	"golang.org/x/crypto/ssh"
)

// SSH implements the Protocol interface for SSH authentication
type SSH struct {
	timeout time.Duration
}

// NewSSH creates a new SSH protocol instance
func NewSSH(timeout time.Duration) *SSH {
	return &SSH{
		timeout: timeout,
	}
}

// Name returns the protocol name
func (s *SSH) Name() string {
	return "ssh"
}

// ValidateTarget validates that the target format is correct for SSH
func (s *SSH) ValidateTarget(target string) error {
	// Expected format: "host:port" or "ip:port"
	parts := strings.Split(target, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid SSH target format, expected host:port, got: %s", target)
	}

	host := parts[0]
	portStr := parts[1]

	// Validate host (basic check)
	if host == "" {
		return fmt.Errorf("empty host in target: %s", target)
	}

	// Validate port
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid port in target %s: %w", target, err)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("port out of range (1-65535) in target: %s", target)
	}

	return nil
}

// Authenticate attempts to authenticate via SSH
func (s *SSH) Authenticate(target, username, password string) (*types.AuthResult, error) {
	result := &types.AuthResult{
		Success:   false,
		Target:    target,
		Protocol:  s.Name(),
		Username:  username,
		Password:  password,
		Timestamp: time.Now(),
	}

	// Create SSH client configuration
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // For brute-forcing, we ignore host keys
		Timeout:         s.timeout,
	}

	// Attempt to connect
	conn, err := ssh.Dial("tcp", target, config)
	if err != nil {
		// Check if this is an authentication failure vs other error
		if strings.Contains(err.Error(), "unable to authenticate") ||
			strings.Contains(err.Error(), "authentication failed") ||
			strings.Contains(err.Error(), "permission denied") {
			// This is expected for wrong credentials
			result.Error = fmt.Errorf("authentication failed")
			return result, nil
		}

		// This is a connection or other error
		result.Error = fmt.Errorf("SSH connection failed: %w", err)
		return result, err
	}

	// If we got here, authentication was successful
	conn.Close()
	result.Success = true
	return result, nil
}

// IsNetworkError checks if an error is network-related
func (s *SSH) IsNetworkError(err error) bool {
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
	}

	for _, netErr := range networkErrors {
		if strings.Contains(strings.ToLower(errStr), netErr) {
			return true
		}
	}

	// Check for net.Error interface
	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout()
	}

	return false
}
