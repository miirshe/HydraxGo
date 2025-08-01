package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/credential-brute-forcer/core"
)

const (
	version = "1.0.0"
	banner  = `
 ██████╗██████╗ ███████╗██████╗     ██████╗ ██████╗ ██╗   ██╗████████╗███████╗
██╔════╝██╔══██╗██╔════╝██╔══██╗    ██╔══██╗██╔══██╗██║   ██║╚══██╔══╝██╔════╝
██║     ██████╔╝█████╗  ██║  ██║    ██████╔╝██████╔╝██║   ██║   ██║   █████╗  
██║     ██╔══██╗██╔══╝  ██║  ██║    ██╔══██╗██╔══██╗██║   ██║   ██║   ██╔══╝  
╚██████╗██║  ██║███████╗██████╔╝    ██████╔╝██║  ██║╚██████╔╝   ██║   ███████╗
 ╚═════╝╚═╝  ╚═╝╚══════╝╚═════╝     ╚═════╝ ╚═╝  ╚═╝ ╚═════╝    ╚═╝   ╚══════╝
                                                                               
                    Credential Brute-Forcer Framework v%s
                    For authorized security testing only
`
)

func main() {
	// Parse command-line arguments
	var (
		configFile   = flag.String("config", "config.yaml", "Configuration file path")
		showHelp     = flag.Bool("help", false, "Show help message")
		showVersion  = flag.Bool("version", false, "Show version information")
		createConfig = flag.Bool("create-config", false, "Create example configuration file")
	)
	flag.Parse()

	// Show version
	if *showVersion {
		fmt.Printf("Credential Brute-Forcer Framework v%s\n", version)
		os.Exit(0)
	}

	// Show help
	if *showHelp {
		showUsage()
		os.Exit(0)
	}

	// Create example configuration
	if *createConfig {
		if err := createExampleConfig(); err != nil {
			log.Fatalf("Failed to create example configuration: %v", err)
		}
		fmt.Println("Example configuration files created successfully!")
		fmt.Println("- config.yaml: Main configuration file")
		fmt.Println("- usernames.txt: Example username wordlist")
		fmt.Println("- passwords.txt: Example password wordlist")
		fmt.Println("\nEdit these files according to your needs and run the tool again.")
		os.Exit(0)
	}

	// Show banner
	fmt.Printf(banner, version)
	fmt.Println()

	// Check if configuration file exists
	if _, err := os.Stat(*configFile); os.IsNotExist(err) {
		log.Fatalf("Configuration file '%s' not found. Use -create-config to create example files.", *configFile)
	}

	// Initialize engine
	engine, err := core.NewEngine(*configFile)
	if err != nil {
		log.Fatalf("Failed to initialize engine: %v", err)
	}
	defer engine.Close()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the engine
	if err := engine.Start(); err != nil {
		log.Fatalf("Failed to start engine: %v", err)
	}

	// Wait for completion or signal
	go func() {
		engine.Wait()
		sigChan <- syscall.SIGTERM // Signal completion
	}()

	// Wait for signal
	sig := <-sigChan
	fmt.Printf("\nReceived signal: %v\n", sig)

	// Get final statistics
	stats := engine.GetStats()
	fmt.Printf("\n=== Final Statistics ===\n")
	fmt.Printf("Total tasks: %d\n", stats.TotalTasks)
	fmt.Printf("Completed tasks: %d\n", stats.CompletedTasks)
	fmt.Printf("Successful authentications: %d\n", stats.SuccessfulAuths)

	if stats.SuccessfulAuths > 0 {
		fmt.Printf("\nSuccessful credentials have been saved to the results file.\n")
	}

	fmt.Println("\nBrute-force operation completed.")
}

// showUsage displays usage information
func showUsage() {
	fmt.Printf(banner, version)
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  credential-brute-forcer [OPTIONS]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -config string")
	fmt.Println("        Configuration file path (default: config.yaml)")
	fmt.Println("  -create-config")
	fmt.Println("        Create example configuration and wordlist files")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println("  -version")
	fmt.Println("        Show version information")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Create example configuration files")
	fmt.Println("  ./credential-brute-forcer -create-config")
	fmt.Println()
	fmt.Println("  # Run with default configuration")
	fmt.Println("  ./credential-brute-forcer")
	fmt.Println()
	fmt.Println("  # Run with custom configuration file")
	fmt.Println("  ./credential-brute-forcer -config my-config.yaml")
	fmt.Println()
	fmt.Println("SUPPORTED PROTOCOLS:")
	fmt.Println("  - SSH (Secure Shell)")
	fmt.Println("  - FTP (File Transfer Protocol)")
	fmt.Println("  - HTTP Basic Authentication")
	fmt.Println()
	fmt.Println("For more information and examples, visit:")
	fmt.Println("https://github.com/credential-brute-forcer")
}

// createExampleConfig creates example configuration and wordlist files
func createExampleConfig() error {
	// Create example config.yaml
	configContent := `targets:
  ssh:
    - "192.168.1.100:22"
    - "192.168.1.101:22"
  ftp:
    - "192.168.1.100:21"
    - "192.168.1.102:21"
  http:
    - "http://192.168.1.100:80/admin"
    - "https://192.168.1.101:443/login"

credentials:
  username_file: "usernames.txt"
  password_file: "passwords.txt"

engine:
  workers: 10
  timeout: 30s
  retry_count: 3
  retry_delay: 1s

logging:
  level: "info"
  result_file: "results.txt"
`

	if err := os.WriteFile("config.yaml", []byte(configContent), 0644); err != nil {
		return fmt.Errorf("failed to create config.yaml: %w", err)
	}

	// Create example usernames.txt
	usernamesContent := `# Common usernames for brute-force testing
admin
administrator
root
user
guest
test
demo
ftp
www
web
mail
email
service
operator
manager
support
`

	if err := os.WriteFile("usernames.txt", []byte(usernamesContent), 0644); err != nil {
		return fmt.Errorf("failed to create usernames.txt: %w", err)
	}

	// Create example passwords.txt
	passwordsContent := `# Common passwords for brute-force testing
# WARNING: Use only for authorized security testing
password
123456
admin
root
guest
test
demo
password123
admin123
qwerty
letmein
welcome
changeme
default
public
private
`

	if err := os.WriteFile("passwords.txt", []byte(passwordsContent), 0644); err != nil {
		return fmt.Errorf("failed to create passwords.txt: %w", err)
	}

	return nil
}
