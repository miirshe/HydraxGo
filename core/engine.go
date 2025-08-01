package core

import (
	"fmt"
	"sync"
	"time"

	"github.com/credential-brute-forcer/types"
	"github.com/credential-brute-forcer/utils"
)

// Engine is the central orchestrator for the brute-force operation
type Engine struct {
	config           *Config
	protocolRegistry *ProtocolRegistry
	workerPool       *WorkerPool
	logger           *utils.Logger
	wordlistManager  *utils.WordlistManager

	// Statistics
	totalTasks      int
	completedTasks  int
	successfulAuths int
	mutex           sync.RWMutex

	// Control
	isRunning bool
	stopChan  chan struct{}
}

// NewEngine creates a new engine instance
func NewEngine(configFile string) (*Engine, error) {
	// Load configuration
	config, err := LoadConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	logger, err := utils.NewLogger(config.Logging.Level, config.Logging.ResultFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Initialize wordlist manager
	wordlistManager := utils.NewWordlistManager(
		config.Credentials.UsernameFile,
		config.Credentials.PasswordFile,
	)

	// Validate credential files
	if err := wordlistManager.ValidateFiles(); err != nil {
		logger.Close()
		return nil, fmt.Errorf("credential file validation failed: %w", err)
	}

	// Load credentials
	if err := wordlistManager.LoadCredentials(); err != nil {
		logger.Close()
		return nil, fmt.Errorf("failed to load credentials: %w", err)
	}

	// Initialize protocol registry
	protocolRegistry := NewProtocolRegistry()

	// Load built-in protocols
	if err := protocolRegistry.LoadBuiltinProtocols(config.Engine.Timeout); err != nil {
		logger.Close()
		return nil, fmt.Errorf("failed to load protocols: %w", err)
	}

	engine := &Engine{
		config:           config,
		protocolRegistry: protocolRegistry,
		logger:           logger,
		wordlistManager:  wordlistManager,
		stopChan:         make(chan struct{}),
	}

	// Log initialization success
	logger.Info("Engine initialized successfully")
	logger.Info("Loaded %d protocols: %v",
		len(protocolRegistry.GetProtocolNames()),
		protocolRegistry.GetProtocolNames())

	stats := wordlistManager.GetStats()
	logger.Info("Loaded %d usernames and %d passwords (%d total combinations)",
		stats.UsernameCount, stats.PasswordCount, stats.TotalCombinations)

	return engine, nil
}

// NewEngineWithConfig creates a new engine instance with a provided configuration
func NewEngineWithConfig(config *Config) (*Engine, error) {
	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize logger
	logger, err := utils.NewLogger(config.Logging.Level, config.Logging.ResultFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Initialize wordlist manager
	wordlistManager := utils.NewWordlistManager(
		config.Credentials.UsernameFile,
		config.Credentials.PasswordFile,
	)

	// Validate credential files
	if err := wordlistManager.ValidateFiles(); err != nil {
		logger.Close()
		return nil, fmt.Errorf("credential file validation failed: %w", err)
	}

	// Load credentials
	if err := wordlistManager.LoadCredentials(); err != nil {
		logger.Close()
		return nil, fmt.Errorf("failed to load credentials: %w", err)
	}

	// Initialize protocol registry
	protocolRegistry := NewProtocolRegistry()

	// Load built-in protocols
	if err := protocolRegistry.LoadBuiltinProtocols(config.Engine.Timeout); err != nil {
		logger.Close()
		return nil, fmt.Errorf("failed to load protocols: %w", err)
	}

	engine := &Engine{
		config:           config,
		protocolRegistry: protocolRegistry,
		logger:           logger,
		wordlistManager:  wordlistManager,
		stopChan:         make(chan struct{}),
	}

	// Log initialization success
	logger.Info("Engine initialized successfully")
	logger.Info("Loaded %d protocols: %v",
		len(protocolRegistry.GetProtocolNames()),
		protocolRegistry.GetProtocolNames())

	stats := wordlistManager.GetStats()
	logger.Info("Loaded %d usernames and %d passwords (%d total combinations)",
		stats.UsernameCount, stats.PasswordCount, stats.TotalCombinations)

	return engine, nil
}

// Start begins the brute-force operation
func (e *Engine) Start() error {
	e.mutex.Lock()
	if e.isRunning {
		e.mutex.Unlock()
		return fmt.Errorf("engine is already running")
	}
	e.isRunning = true
	e.mutex.Unlock()

	e.logger.Info("Starting brute-force operation...")

	// Calculate total tasks
	targets := e.config.GetAllTargets()
	credentialCount := e.wordlistManager.GetCredentialCount()
	e.totalTasks = len(targets) * credentialCount

	e.logger.Info("Total tasks to process: %d", e.totalTasks)

	// Initialize worker pool
	protocols := e.protocolRegistry.GetAllProtocols()
	e.workerPool = NewWorkerPool(
		e.config.Engine.Workers,
		e.config.Engine.Workers*2, // Task queue size
		protocols,
		e.logger,
		e.config.Engine.Timeout,
		e.config.Engine.RetryCount,
		e.config.Engine.RetryDelay,
	)

	// Start worker pool
	e.workerPool.Start()

	// Start result processor
	go e.processResults()

	// Generate and submit tasks
	go e.generateTasks()

	e.logger.Info("Brute-force operation started with %d workers", e.config.Engine.Workers)
	return nil
}

// Stop gracefully stops the brute-force operation
func (e *Engine) Stop() {
	e.mutex.Lock()
	if !e.isRunning {
		e.mutex.Unlock()
		return
	}
	e.isRunning = false
	e.mutex.Unlock()

	e.logger.Info("Stopping brute-force operation...")

	// Signal stop
	close(e.stopChan)

	// Stop worker pool
	if e.workerPool != nil {
		e.workerPool.Stop()
	}

	e.logger.Info("Brute-force operation stopped")
}

// Wait waits for the brute-force operation to complete
func (e *Engine) Wait() {
	for {
		e.mutex.RLock()
		completed := e.completedTasks
		total := e.totalTasks
		running := e.isRunning
		e.mutex.RUnlock()

		if !running || completed >= total {
			break
		}

		time.Sleep(1 * time.Second)
	}
}

// Close cleans up engine resources
func (e *Engine) Close() error {
	e.Stop()

	if e.logger != nil {
		return e.logger.Close()
	}

	return nil
}

// GetStats returns current operation statistics
func (e *Engine) GetStats() struct {
	TotalTasks      int
	CompletedTasks  int
	SuccessfulAuths int
	IsRunning       bool
} {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	return struct {
		TotalTasks      int
		CompletedTasks  int
		SuccessfulAuths int
		IsRunning       bool
	}{
		TotalTasks:      e.totalTasks,
		CompletedTasks:  e.completedTasks,
		SuccessfulAuths: e.successfulAuths,
		IsRunning:       e.isRunning,
	}
}

// generateTasks generates and submits tasks to the worker pool
func (e *Engine) generateTasks() {
	defer e.logger.Debug("Task generation completed")

	targets := e.config.GetAllTargets()
	credentialPairs := e.wordlistManager.GenerateCredentialPairs()

	taskCount := 0
	for _, target := range targets {
		// Check if we should stop
		select {
		case <-e.stopChan:
			e.logger.Info("Task generation stopped")
			return
		default:
		}

		// Validate protocol support
		if !e.protocolRegistry.IsProtocolSupported(target.Protocol) {
			e.logger.Warn("Skipping target %s: protocol %s not supported",
				target.Target, target.Protocol)
			continue
		}

		// Generate tasks for this target with all credential combinations
		for credentials := range credentialPairs {
			task := types.Task{
				Target:   target.Target,
				Protocol: target.Protocol,
				Username: credentials.Username,
				Password: credentials.Password,
			}

			// Submit task to worker pool
			if err := e.workerPool.SubmitTask(task); err != nil {
				e.logger.Error("Failed to submit task: %v", err)
				continue
			}

			taskCount++

			// Log progress periodically
			if taskCount%1000 == 0 {
				e.logger.LogProgress(taskCount, e.totalTasks, "Task generation")
			}
		}

		// Reset credential pairs generator for next target
		credentialPairs = e.wordlistManager.GenerateCredentialPairs()
	}

	e.logger.Info("Generated %d tasks", taskCount)
}

// processResults processes authentication results from workers
func (e *Engine) processResults() {
	defer e.logger.Debug("Result processing completed")

	resultsChan := e.workerPool.GetResultsChannel()

	for result := range resultsChan {
		// Check if we should stop
		select {
		case <-e.stopChan:
			e.logger.Info("Result processing stopped")
			return
		default:
		}

		// Update statistics
		e.mutex.Lock()
		e.completedTasks++
		completed := e.completedTasks
		total := e.totalTasks

		if result.Success {
			e.successfulAuths++

			// Log successful authentication
			if err := e.logger.LogResult(result.Target, result.Protocol,
				result.Username, result.Password); err != nil {
				e.logger.Error("Failed to log result: %v", err)
			}
		} else if result.Error != nil {
			// Log authentication failures at debug level
			e.logger.Debug("Authentication failed for %s://%s with %s:%s - %v",
				result.Protocol, result.Target, result.Username, result.Password, result.Error)
		}
		e.mutex.Unlock()

		// Log progress periodically
		if completed%100 == 0 || completed == total {
			e.logger.LogProgress(completed, total, "Authentication attempts")
		}

		// Check if we're done
		if completed >= total {
			e.logger.Info("All tasks completed. Found %d successful authentications.", e.successfulAuths)
			e.Stop()
			break
		}
	}
}
