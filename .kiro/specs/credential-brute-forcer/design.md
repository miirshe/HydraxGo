# Design Document

## Overview

The credential brute-forcer framework is designed as a modular, high-performance Go application that uses a plugin-based architecture for protocol support. The system employs a worker pool pattern for concurrent processing and provides a clean separation of concerns between core engine logic, protocol implementations, and utility functions.

The architecture prioritizes extensibility, performance, and maintainability while ensuring thread safety and proper error handling throughout the system.

## Architecture

### High-Level Architecture

```mermaid
graph TB
    A[main.go] --> B[Engine]
    B --> C[Worker Pool]
    B --> D[Protocol Registry]
    B --> E[Task Queue]
    
    C --> F[Worker 1]
    C --> G[Worker 2]
    C --> H[Worker N]
    
    F --> I[Protocol Interface]
    G --> I
    H --> I
    
    I --> J[SSH Protocol]
    I --> K[FTP Protocol]
    I --> L[HTTP Basic Protocol]
    I --> M[Future Protocols]
    
    B --> N[Logger]
    B --> O[Wordlist Manager]
    
    N --> P[results.txt]
    O --> Q[usernames.txt]
    O --> R[passwords.txt]
    
    S[config.yaml] --> A
```

### Core Components

1. **Engine**: Central orchestrator that manages the entire brute-force operation
2. **Worker Pool**: Manages concurrent workers for parallel credential testing
3. **Protocol Registry**: Dynamically discovers and manages protocol implementations
4. **Task Queue**: Thread-safe queue for distributing work to workers
5. **Protocol Interface**: Standardized interface for all authentication protocols
6. **Utility Components**: Logger and wordlist management for supporting functionality

## Components and Interfaces

### Protocol Interface

The core abstraction that all protocol implementations must satisfy:

```go
type Protocol interface {
    Name() string
    Authenticate(target, username, password string) (*AuthResult, error)
    ValidateTarget(target string) error
}

type AuthResult struct {
    Success   bool
    Target    string
    Protocol  string
    Username  string
    Password  string
    Timestamp time.Time
    Error     error
}
```

### Engine Component

The engine serves as the central coordinator:

```go
type Engine struct {
    config       *Config
    protocols    map[string]Protocol
    workerPool   *WorkerPool
    taskQueue    chan Task
    resultsChan  chan *AuthResult
    logger       *Logger
    wordlistMgr  *WordlistManager
}
```

Key responsibilities:
- Initialize and coordinate all system components
- Load and validate configuration
- Manage protocol registry
- Orchestrate the brute-force process
- Handle graceful shutdown

### Worker Pool Component

Manages concurrent workers for parallel processing:

```go
type WorkerPool struct {
    workers     []*Worker
    taskQueue   chan Task
    resultsChan chan *AuthResult
    wg          sync.WaitGroup
    ctx         context.Context
    cancel      context.CancelFunc
}

type Worker struct {
    id          int
    taskQueue   chan Task
    resultsChan chan *AuthResult
    protocols   map[string]Protocol
    logger      *Logger
}
```

### Task Management

```go
type Task struct {
    Target   string
    Protocol string
    Username string
    Password string
}
```

### Configuration Management

```go
type Config struct {
    Targets struct {
        SSH   []string `yaml:"ssh"`
        FTP   []string `yaml:"ftp"`
        HTTP  []string `yaml:"http"`
    } `yaml:"targets"`
    
    Credentials struct {
        UsernameFile string `yaml:"username_file"`
        PasswordFile string `yaml:"password_file"`
    } `yaml:"credentials"`
    
    Engine struct {
        Workers     int           `yaml:"workers"`
        Timeout     time.Duration `yaml:"timeout"`
        RetryCount  int           `yaml:"retry_count"`
        RetryDelay  time.Duration `yaml:"retry_delay"`
    } `yaml:"engine"`
    
    Logging struct {
        Level      string `yaml:"level"`
        ResultFile string `yaml:"result_file"`
    } `yaml:"logging"`
}
```

## Data Models

### Authentication Result Model

The `AuthResult` struct serves as the standardized format for all authentication attempts:

- **Success**: Boolean indicating authentication success
- **Target**: The target system (IP:port or hostname:port)
- **Protocol**: The protocol used (ssh, ftp, http_basic)
- **Username/Password**: The credential pair tested
- **Timestamp**: When the attempt was made
- **Error**: Any error encountered during the attempt

### Task Model

The `Task` struct represents a single authentication attempt:

- **Target**: Target system identifier
- **Protocol**: Protocol to use for authentication
- **Username/Password**: Credentials to test

### Configuration Model

YAML-based configuration supporting:
- Multiple targets per protocol
- Credential file specifications
- Engine parameters (worker count, timeouts, retries)
- Logging configuration

## Error Handling

### Error Categories

1. **Configuration Errors**: Invalid config files, missing required fields
2. **Network Errors**: Connection timeouts, unreachable hosts, DNS failures
3. **Authentication Errors**: Invalid credentials (expected behavior)
4. **Protocol Errors**: Protocol-specific errors, malformed responses
5. **System Errors**: File I/O errors, memory issues

### Error Handling Strategy

```go
type ErrorHandler struct {
    logger *Logger
    config *Config
}

// Error handling with retry logic
func (e *Engine) handleTaskError(task Task, err error) {
    switch {
    case isNetworkError(err):
        if task.RetryCount < e.config.Engine.RetryCount {
            // Retry with exponential backoff
            time.Sleep(e.config.Engine.RetryDelay * time.Duration(task.RetryCount+1))
            e.retryTask(task)
        } else {
            e.logger.Warn("Max retries exceeded for task", task)
        }
    case isAuthError(err):
        // Expected behavior, log and continue
        e.logger.Debug("Authentication failed", task, err)
    default:
        e.logger.Error("Unexpected error", task, err)
    }
}
```

### Graceful Degradation

- Continue operation when individual protocols fail to load
- Skip unreachable targets after retry limit
- Maintain operation when result logging fails (with warnings)

## Testing Strategy

### Unit Testing

1. **Protocol Interface Testing**
   - Mock implementations for each protocol
   - Test success and failure scenarios
   - Validate error handling and timeouts

2. **Engine Component Testing**
   - Test worker pool management
   - Validate task distribution
   - Test graceful shutdown scenarios

3. **Utility Component Testing**
   - Wordlist loading and parsing
   - Logger functionality and file operations
   - Configuration loading and validation

### Integration Testing

1. **End-to-End Workflow Testing**
   - Complete brute-force scenarios with mock targets
   - Multi-protocol testing
   - Result logging verification

2. **Concurrency Testing**
   - Race condition detection
   - Worker pool stress testing
   - Resource cleanup validation

3. **Error Scenario Testing**
   - Network failure simulation
   - Invalid configuration handling
   - File system error scenarios

### Performance Testing

1. **Load Testing**
   - High-volume credential testing
   - Memory usage monitoring
   - CPU utilization analysis

2. **Scalability Testing**
   - Variable worker pool sizes
   - Large wordlist handling
   - Multiple target processing

### Protocol-Specific Testing

Each protocol implementation will include:
- Connection establishment testing
- Authentication flow validation
- Error condition handling
- Timeout behavior verification

### Test Infrastructure

```go
// Mock protocol for testing
type MockProtocol struct {
    name            string
    authResults     map[string]bool // username:password -> success
    simulateErrors  bool
    responseDelay   time.Duration
}

// Test utilities
type TestHarness struct {
    engine      *Engine
    mockTargets map[string]*MockTarget
    tempFiles   []string
}
```

### Continuous Integration

- Automated testing on multiple Go versions
- Cross-platform compatibility testing
- Security scanning for dependencies
- Performance regression detection

The testing strategy ensures reliability, performance, and maintainability while providing confidence in the system's behavior under various conditions.