package protocols

import (
    "fmt"
    "time"
)

// RDP is a dummy implementation of the Protocol interface for now
type RDP struct{}

func (r RDP) Name() string {
    return "rdp"
}

// AttemptLogin is a placeholder for RDP authentication
// Currently, it just prints the attempt and returns false.
func (r RDP) AttemptLogin(target, username, password string) bool {
    fmt.Printf("[RDP] Attempting login on %s with %s:%s\n", target, username, password)
    time.Sleep(100 * time.Millisecond) // simulate network delay
    return false // always fail until real RDP logic is implemented
}
