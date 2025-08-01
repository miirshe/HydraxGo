package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// WordlistManager handles loading and managing credential wordlists
type WordlistManager struct {
	usernameFile string
	passwordFile string
	usernames    []string
	passwords    []string
}

// NewWordlistManager creates a new wordlist manager
func NewWordlistManager(usernameFile, passwordFile string) *WordlistManager {
	return &WordlistManager{
		usernameFile: usernameFile,
		passwordFile: passwordFile,
	}
}

// LoadCredentials loads usernames and passwords from their respective files
func (w *WordlistManager) LoadCredentials() error {
	// Load usernames
	usernames, err := w.loadFile(w.usernameFile)
	if err != nil {
		return fmt.Errorf("failed to load usernames from %s: %w", w.usernameFile, err)
	}
	w.usernames = usernames

	// Load passwords
	passwords, err := w.loadFile(w.passwordFile)
	if err != nil {
		return fmt.Errorf("failed to load passwords from %s: %w", w.passwordFile, err)
	}
	w.passwords = passwords

	return nil
}

// loadFile reads a file line by line and returns a slice of strings
func (w *WordlistManager) loadFile(filename string) ([]string, error) {
	// Check if file exists and is readable
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filename)
	}

	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file %s: %w", filename, err)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("file %s is empty or contains no valid entries", filename)
	}

	return lines, nil
}

// GetUsernames returns the loaded usernames
func (w *WordlistManager) GetUsernames() []string {
	return w.usernames
}

// GetPasswords returns the loaded passwords
func (w *WordlistManager) GetPasswords() []string {
	return w.passwords
}

// GetCredentialCount returns the total number of credential combinations
func (w *WordlistManager) GetCredentialCount() int {
	return len(w.usernames) * len(w.passwords)
}

// GenerateCredentialPairs generates all combinations of usernames and passwords
func (w *WordlistManager) GenerateCredentialPairs() <-chan struct {
	Username string
	Password string
} {
	ch := make(chan struct {
		Username string
		Password string
	})

	go func() {
		defer close(ch)
		for _, username := range w.usernames {
			for _, password := range w.passwords {
				ch <- struct {
					Username string
					Password string
				}{
					Username: username,
					Password: password,
				}
			}
		}
	}()

	return ch
}

// ValidateFiles checks if the credential files exist and are readable
func (w *WordlistManager) ValidateFiles() error {
	// Check username file
	if _, err := os.Stat(w.usernameFile); os.IsNotExist(err) {
		return fmt.Errorf("username file does not exist: %s", w.usernameFile)
	}

	// Check if username file is readable
	file, err := os.Open(w.usernameFile)
	if err != nil {
		return fmt.Errorf("username file is not readable: %s - %w", w.usernameFile, err)
	}
	file.Close()

	// Check password file
	if _, err := os.Stat(w.passwordFile); os.IsNotExist(err) {
		return fmt.Errorf("password file does not exist: %s", w.passwordFile)
	}

	// Check if password file is readable
	file, err = os.Open(w.passwordFile)
	if err != nil {
		return fmt.Errorf("password file is not readable: %s - %w", w.passwordFile, err)
	}
	file.Close()

	return nil
}

// GetStats returns statistics about the loaded wordlists
func (w *WordlistManager) GetStats() struct {
	UsernameCount     int
	PasswordCount     int
	TotalCombinations int
} {
	return struct {
		UsernameCount     int
		PasswordCount     int
		TotalCombinations int
	}{
		UsernameCount:     len(w.usernames),
		PasswordCount:     len(w.passwords),
		TotalCombinations: len(w.usernames) * len(w.passwords),
	}
}
