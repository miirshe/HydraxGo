package protocols

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/credential-brute-forcer/types"
)

// FTP implements the Protocol interface for FTP authentication
type FTP struct {
	timeout time.Duration
}

// NewFTP creates a new FTP protocol instance
func NewFTP(timeout time.Duration) *FTP {
	return &FTP{
		timeout: timeout,
	}
}

// Name returns the protocol name
func (f *FTP) Name() string {
	return "ftp"
}

// ValidateTarget validates that the target format is correct for FTP
func (f *FTP) ValidateTarget(target string) error {
	// Expected format: "host:port" or "ip:port"
	parts := strings.Split(target, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid FTP target format, expected host:port, got: %s", target)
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

// Authenticate attempts to authenticate via FTP
func (f *FTP) Authenticate(target, username, password string) (*types.AuthResult, error) {
	result := &types.AuthResult{
		Success:   false,
		Target:    target,
		Protocol:  f.Name(),
		Username:  username,
		Password:  password,
		Timestamp: time.Now(),
	}

	// Connect to FTP server
	conn, err := net.DialTimeout("tcp", target, f.timeout)
	if err != nil {
		result.Error = fmt.Errorf("FTP connection failed: %w", err)
		return result, err
	}
	defer conn.Close()

	// Set read/write timeouts
	conn.SetDeadline(time.Now().Add(f.timeout))

	// Read welcome message
	welcome, err := f.readResponse(conn)
	if err != nil {
		result.Error = fmt.Errorf("failed to read FTP welcome: %w", err)
		return result, err
	}

	// Check if welcome message indicates server is ready
	if !strings.HasPrefix(welcome, "220") {
		result.Error = fmt.Errorf("FTP server not ready: %s", welcome)
		return result, fmt.Errorf("FTP server not ready")
	}

	// Send USER command
	userCmd := fmt.Sprintf("USER %s\r\n", username)
	_, err = conn.Write([]byte(userCmd))
	if err != nil {
		result.Error = fmt.Errorf("failed to send USER command: %w", err)
		return result, err
	}

	// Read USER response
	userResp, err := f.readResponse(conn)
	if err != nil {
		result.Error = fmt.Errorf("failed to read USER response: %w", err)
		return result, err
	}

	// Check USER response
	if strings.HasPrefix(userResp, "530") {
		// User not allowed
		result.Error = fmt.Errorf("user not allowed")
		return result, nil
	} else if !strings.HasPrefix(userResp, "331") && !strings.HasPrefix(userResp, "230") {
		// Unexpected response
		result.Error = fmt.Errorf("unexpected USER response: %s", userResp)
		return result, fmt.Errorf("unexpected USER response")
	}

	// If we got 230, user is already logged in (no password required)
	if strings.HasPrefix(userResp, "230") {
		result.Success = true
		return result, nil
	}

	// Send PASS command
	passCmd := fmt.Sprintf("PASS %s\r\n", password)
	_, err = conn.Write([]byte(passCmd))
	if err != nil {
		result.Error = fmt.Errorf("failed to send PASS command: %w", err)
		return result, err
	}

	// Read PASS response
	passResp, err := f.readResponse(conn)
	if err != nil {
		result.Error = fmt.Errorf("failed to read PASS response: %w", err)
		return result, err
	}

	// Check PASS response
	if strings.HasPrefix(passResp, "230") {
		// Authentication successful
		result.Success = true
		return result, nil
	} else if strings.HasPrefix(passResp, "530") {
		// Authentication failed
		result.Error = fmt.Errorf("authentication failed")
		return result, nil
	} else {
		// Unexpected response
		result.Error = fmt.Errorf("unexpected PASS response: %s", passResp)
		return result, fmt.Errorf("unexpected PASS response")
	}
}

// readResponse reads a complete FTP response from the connection
func (f *FTP) readResponse(conn net.Conn) (string, error) {
	buffer := make([]byte, 4096)
	n, err := conn.Read(buffer)
	if err != nil {
		return "", err
	}

	response := string(buffer[:n])
	response = strings.TrimSpace(response)

	return response, nil
}

// IsNetworkError checks if an error is network-related
func (f *FTP) IsNetworkError(err error) bool {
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
