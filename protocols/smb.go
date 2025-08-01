package protocols

import (
    "fmt"
    "time"
)

// SMB is a dummy implementation of the Protocol interface
type SMB struct{}

func (s SMB) Name() string {
    return "smb"
}

// AttemptLogin is a placeholder for SMB authentication
// Currently, it just prints the attempt and returns false.
func (s SMB) AttemptLogin(target, username, password string) bool {
    fmt.Printf("[SMB] Attempting login on %s with %s:%s\n", target, username, password)
    time.Sleep(100 * time.Millisecond) // simulate network delay
    return false // always fail until real SMB logic is implemented
}
