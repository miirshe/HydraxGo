package core

import (
	"fmt"
	"time"

	"github.com/credential-brute-forcer/protocols"
	"github.com/credential-brute-forcer/types"
)

// ProtocolRegistry manages the registration and discovery of protocol implementations
type ProtocolRegistry struct {
	protocols map[string]types.Protocol
}

// NewProtocolRegistry creates a new protocol registry
func NewProtocolRegistry() *ProtocolRegistry {
	return &ProtocolRegistry{
		protocols: make(map[string]types.Protocol),
	}
}

// RegisterProtocol registers a protocol implementation
func (pr *ProtocolRegistry) RegisterProtocol(protocol types.Protocol) error {
	if protocol == nil {
		return fmt.Errorf("protocol cannot be nil")
	}

	name := protocol.Name()
	if name == "" {
		return fmt.Errorf("protocol name cannot be empty")
	}

	// Check if protocol is already registered
	if _, exists := pr.protocols[name]; exists {
		return fmt.Errorf("protocol %s is already registered", name)
	}

	// Validate protocol implementation
	if err := pr.validateProtocol(protocol); err != nil {
		return fmt.Errorf("protocol %s validation failed: %w", name, err)
	}

	pr.protocols[name] = protocol
	return nil
}

// GetProtocol retrieves a protocol implementation by name
func (pr *ProtocolRegistry) GetProtocol(name string) (types.Protocol, error) {
	protocol, exists := pr.protocols[name]
	if !exists {
		return nil, fmt.Errorf("protocol %s not found", name)
	}
	return protocol, nil
}

// GetAllProtocols returns all registered protocols
func (pr *ProtocolRegistry) GetAllProtocols() map[string]types.Protocol {
	// Return a copy to prevent external modification
	protocols := make(map[string]types.Protocol)
	for name, protocol := range pr.protocols {
		protocols[name] = protocol
	}
	return protocols
}

// GetProtocolNames returns the names of all registered protocols
func (pr *ProtocolRegistry) GetProtocolNames() []string {
	names := make([]string, 0, len(pr.protocols))
	for name := range pr.protocols {
		names = append(names, name)
	}
	return names
}

// IsProtocolSupported checks if a protocol is supported
func (pr *ProtocolRegistry) IsProtocolSupported(name string) bool {
	_, exists := pr.protocols[name]
	return exists
}

// LoadBuiltinProtocols loads all built-in protocol implementations
func (pr *ProtocolRegistry) LoadBuiltinProtocols(timeout time.Duration) error {
	var errors []error

	// Register SSH protocol
	sshProtocol := protocols.NewSSH(timeout)
	if err := pr.RegisterProtocol(sshProtocol); err != nil {
		errors = append(errors, fmt.Errorf("failed to register SSH protocol: %w", err))
	}

	// Register FTP protocol
	ftpProtocol := protocols.NewFTP(timeout)
	if err := pr.RegisterProtocol(ftpProtocol); err != nil {
		errors = append(errors, fmt.Errorf("failed to register FTP protocol: %w", err))
	}

	// Register HTTP Basic Auth protocol
	httpProtocol := protocols.NewHTTPBasic(timeout)
	if err := pr.RegisterProtocol(httpProtocol); err != nil {
		errors = append(errors, fmt.Errorf("failed to register HTTP Basic protocol: %w", err))
	}

	// If any protocols failed to load, return combined error
	if len(errors) > 0 {
		var errorMsg string
		for i, err := range errors {
			if i > 0 {
				errorMsg += "; "
			}
			errorMsg += err.Error()
		}
		return fmt.Errorf("protocol loading errors: %s", errorMsg)
	}

	return nil
}

// validateProtocol performs basic validation on a protocol implementation
func (pr *ProtocolRegistry) validateProtocol(protocol types.Protocol) error {
	// Test that Name() returns a non-empty string
	name := protocol.Name()
	if name == "" {
		return fmt.Errorf("protocol Name() method returns empty string")
	}

	// Test ValidateTarget with an obviously invalid target
	err := protocol.ValidateTarget("")
	if err == nil {
		return fmt.Errorf("protocol ValidateTarget() should reject empty target")
	}

	// Test ValidateTarget with a malformed target
	err = protocol.ValidateTarget("invalid::target::format")
	if err == nil {
		return fmt.Errorf("protocol ValidateTarget() should reject malformed target")
	}

	// Protocol passed basic validation
	return nil
}

// GetProtocolStats returns statistics about registered protocols
func (pr *ProtocolRegistry) GetProtocolStats() struct {
	TotalProtocols int
	ProtocolNames  []string
} {
	return struct {
		TotalProtocols int
		ProtocolNames  []string
	}{
		TotalProtocols: len(pr.protocols),
		ProtocolNames:  pr.GetProtocolNames(),
	}
}
