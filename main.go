package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/credential-brute-forcer/core"
)

const (
	version = "1.0.0"
	banner  = `
██╗  ██╗██╗   ██╗██████╗ ██████╗  █████╗ ██╗  ██╗ ██████╗  ██████╗ 
██║  ██║╚██╗ ██╔╝██╔══██╗██╔══██╗██╔══██╗╚██╗██╔╝██╔════╝ ██╔═══██╗
███████║ ╚████╔╝ ██║  ██║██████╔╝███████║ ╚███╔╝ ██║  ███╗██║   ██║
██╔══██║  ╚██╔╝  ██║  ██║██╔══██╗██╔══██║ ██╔██╗ ██║   ██║██║   ██║
██║  ██║   ██║   ██████╔╝██║  ██║██║  ██║██╔╝ ██╗╚██████╔╝╚██████╔╝
╚═╝  ╚═╝   ╚═╝   ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝  ╚═════╝ 
                                                                    
                    \033[1;36mHydraxGo v%s - Advanced Credential Brute-Forcer\033[0m
                    \033[1;32mFor authorized security testing only\033[0m

    \033[1;35m👨‍💻 Developed by: Abdikafi Isse Isak - miirsheBIO\033[0m
    \033[1;33m🚀 Software Engineer | AI, Web & Cybersecurity Enthusiast\033[0m
`
)

func main() {
	// Parse command-line arguments
	var (
		// Configuration file options
		configFile   = flag.String("config", "", "Configuration file path")
		showHelp     = flag.Bool("help", false, "Show help message")
		showVersion  = flag.Bool("version", false, "Show version information")
		createConfig = flag.Bool("create-config", false, "Create example configuration file")

		// Hydra-style credential options
		userFile   = flag.String("L", "", "Username list file")
		passFile   = flag.String("P", "", "Password list file")
		singleUser = flag.String("l", "", "Single username")
		singlePass = flag.String("p", "", "Single password")

		// Target and protocol options
		target   = flag.String("t", "", "Target host (IP or hostname)")
		port     = flag.String("s", "", "Target port")
		protocol = flag.String("m", "", "Protocol module (ssh, ftp, http_basic)")

		// Engine options
		workers     = flag.Int("T", 10, "Number of concurrent workers")
		timeout     = flag.String("w", "30s", "Timeout for each attempt")
		retryCount  = flag.Int("R", 3, "Number of retries")
		verbose     = flag.Bool("v", false, "Verbose output")
		veryVerbose = flag.Bool("vv", false, "Very verbose output (debug)")

		// Output options
		outputFile = flag.String("o", "results.txt", "Output file for successful logins")
	)
	flag.Parse()

	// Show version
	if *showVersion {
		fmt.Printf("\033[1;36mHydraxGo v%s\033[0m\n", version)
		fmt.Printf("\033[1;35m👨‍💻 Developed by: Abdikafi Isse Isak - miirsheBIO\033[0m\n")
		fmt.Printf("\033[1;33m🚀 Software Engineer | AI, Web & Cybersecurity Enthusiast\033[0m\n")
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

	// Initialize engine based on input method
	var engine *core.Engine
	var err error

	if *configFile != "" {
		// Use configuration file
		if _, err := os.Stat(*configFile); os.IsNotExist(err) {
			log.Fatalf("Configuration file '%s' not found. Use -create-config to create example files.", *configFile)
		}
		engine, err = core.NewEngine(*configFile)
	} else {
		// Use command-line arguments (Hydra-style)
		engine, err = createEngineFromArgs(*target, *port, *protocol, *userFile, *passFile,
			*singleUser, *singlePass, *workers, *timeout, *retryCount, *outputFile, *verbose, *veryVerbose)
	}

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
	fmt.Println("\033[1;34mUSAGE:\033[0m")
	fmt.Println("  hydraxgo [OPTIONS]")
	fmt.Println()
	fmt.Println("\033[1;33mCONFIGURATION FILE MODE:\033[0m")
	fmt.Println("  \033[1;32m-config\033[0m string        Configuration file path")
	fmt.Println("  \033[1;32m-create-config\033[0m        Create example configuration and wordlist files")
	fmt.Println()
	fmt.Println("\033[1;33mHYDRA-STYLE COMMAND LINE MODE:\033[0m")
	fmt.Println("  \033[1;32m-t\033[0m string            Target host (IP or hostname)")
	fmt.Println("  \033[1;32m-s\033[0m string            Target port")
	fmt.Println("  \033[1;32m-m\033[0m string            Protocol module (ssh, ftp, http_basic)")
	fmt.Println("  \033[1;32m-L\033[0m string            Username list file")
	fmt.Println("  \033[1;32m-P\033[0m string            Password list file")
	fmt.Println("  \033[1;32m-l\033[0m string            Single username")
	fmt.Println("  \033[1;32m-p\033[0m string            Single password")
	fmt.Println()
	fmt.Println("\033[1;33mENGINE OPTIONS:\033[0m")
	fmt.Println("  \033[1;32m-T\033[0m int               Number of concurrent workers (default: 10)")
	fmt.Println("  \033[1;32m-w\033[0m string            Timeout for each attempt (default: 30s)")
	fmt.Println("  \033[1;32m-R\033[0m int               Number of retries (default: 3)")
	fmt.Println("  \033[1;32m-v\033[0m                   Verbose output")
	fmt.Println("  \033[1;32m-vv\033[0m                  Very verbose output (debug)")
	fmt.Println("  \033[1;32m-o\033[0m string            Output file for successful logins (default: results.txt)")
	fmt.Println()
	fmt.Println("\033[1;33mGENERAL OPTIONS:\033[0m")
	fmt.Println("  \033[1;32m-help\033[0m                Show this help message")
	fmt.Println("  \033[1;32m-version\033[0m             Show version information")
	fmt.Println()
	fmt.Println("\033[1;36mEXAMPLES:\033[0m")
	fmt.Println("  \033[1;90m# Create example configuration files\033[0m")
	fmt.Println("  \033[1;37m./hydraxgo -create-config\033[0m")
	fmt.Println()
	fmt.Println("  \033[1;90m# Run with configuration file\033[0m")
	fmt.Println("  \033[1;37m./hydraxgo -config my-config.yaml\033[0m")
	fmt.Println()
	fmt.Println("  \033[1;90m# SSH brute-force with wordlists\033[0m")
	fmt.Println("  \033[1;37m./hydraxgo -t 192.168.1.100 -s 22 -m ssh -L users.txt -P passwords.txt\033[0m")
	fmt.Println()
	fmt.Println("  \033[1;90m# FTP brute-force with single credentials\033[0m")
	fmt.Println("  \033[1;37m./hydraxgo -t 192.168.1.100 -s 21 -m ftp -l admin -p password\033[0m")
	fmt.Println()
	fmt.Println("  \033[1;90m# HTTP Basic Auth with custom settings\033[0m")
	fmt.Println("  \033[1;37m./hydraxgo -t http://192.168.1.100/admin -m http_basic -L users.txt -P pass.txt -T 5 -v\033[0m")
	fmt.Println()
	fmt.Println("\033[1;35mSUPPORTED PROTOCOLS:\033[0m")
	fmt.Println("  \033[1;32m- ssh\033[0m         SSH (Secure Shell)")
	fmt.Println("  \033[1;32m- ftp\033[0m         FTP (File Transfer Protocol)")
	fmt.Println("  \033[1;32m- http_basic\033[0m  HTTP Basic Authentication")
	fmt.Println()
	fmt.Println("\033[1;34mDeveloped with ❤️  by miirsheBIO\033[0m")
	fmt.Println("\033[1;36mFor more information: https://github.com/miirsheBIO/HydraxGo\033[0m")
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

// createEngineFromArgs creates an engine from command-line arguments (Hydra-style)
func createEngineFromArgs(target, port, protocol, userFile, passFile, singleUser, singlePass string,
	workers int, timeout string, retryCount int, outputFile string, verbose, veryVerbose bool) (*core.Engine, error) {

	// Validate required arguments
	if target == "" {
		return nil, fmt.Errorf("target (-t) is required")
	}
	if protocol == "" {
		return nil, fmt.Errorf("protocol (-m) is required")
	}

	// Validate credential options
	hasUserFile := userFile != ""
	hasPassFile := passFile != ""
	hasSingleUser := singleUser != ""
	hasSinglePass := singlePass != ""

	if !hasUserFile && !hasSingleUser {
		return nil, fmt.Errorf("either username file (-L) or single username (-l) is required")
	}
	if !hasPassFile && !hasSinglePass {
		return nil, fmt.Errorf("either password file (-P) or single password (-p) is required")
	}

	// Create temporary credential files if using single credentials
	var tempUserFile, tempPassFile string
	var tempFiles []string

	if hasSingleUser {
		tempUserFile = ".temp_users.txt"
		if err := os.WriteFile(tempUserFile, []byte(singleUser+"\n"), 0644); err != nil {
			return nil, fmt.Errorf("failed to create temporary user file: %w", err)
		}
		tempFiles = append(tempFiles, tempUserFile)
		userFile = tempUserFile
	}

	if hasSinglePass {
		tempPassFile = ".temp_passwords.txt"
		if err := os.WriteFile(tempPassFile, []byte(singlePass+"\n"), 0644); err != nil {
			// Clean up any created temp files
			for _, f := range tempFiles {
				os.Remove(f)
			}
			return nil, fmt.Errorf("failed to create temporary password file: %w", err)
		}
		tempFiles = append(tempFiles, tempPassFile)
		passFile = tempPassFile
	}

	// Parse timeout
	timeoutDuration, err := time.ParseDuration(timeout)
	if err != nil {
		// Clean up temp files
		for _, f := range tempFiles {
			os.Remove(f)
		}
		return nil, fmt.Errorf("invalid timeout format: %w", err)
	}

	// Determine log level
	logLevel := "info"
	if veryVerbose {
		logLevel = "debug"
	} else if verbose {
		logLevel = "info"
	}

	// Build target string based on protocol
	var fullTarget string
	switch protocol {
	case "ssh", "ftp":
		if port == "" {
			if protocol == "ssh" {
				port = "22"
			} else {
				port = "21"
			}
		}
		fullTarget = target + ":" + port
	case "http_basic":
		// For HTTP, target should be the full URL
		if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
			if port == "" {
				port = "80"
			}
			fullTarget = "http://" + target + ":" + port
		} else {
			fullTarget = target
		}
	default:
		// Clean up temp files
		for _, f := range tempFiles {
			os.Remove(f)
		}
		return nil, fmt.Errorf("unsupported protocol: %s (supported: ssh, ftp, http_basic)", protocol)
	}

	// Create dynamic configuration
	config := &core.Config{}

	// Set targets based on protocol
	switch protocol {
	case "ssh":
		config.Targets.SSH = []string{fullTarget}
	case "ftp":
		config.Targets.FTP = []string{fullTarget}
	case "http_basic":
		config.Targets.HTTP = []string{fullTarget}
	}

	// Set credentials
	config.Credentials.UsernameFile = userFile
	config.Credentials.PasswordFile = passFile

	// Set engine settings
	config.Engine.Workers = workers
	config.Engine.Timeout = timeoutDuration
	config.Engine.RetryCount = retryCount
	config.Engine.RetryDelay = 1 * time.Second

	// Set logging
	config.Logging.Level = logLevel
	config.Logging.ResultFile = outputFile

	// Create engine with dynamic configuration
	engine, err := core.NewEngineWithConfig(config)
	if err != nil {
		// Clean up temp files
		for _, f := range tempFiles {
			os.Remove(f)
		}
		return nil, err
	}

	// Schedule cleanup of temp files when engine closes
	if len(tempFiles) > 0 {
		go func() {
			// Wait a bit then clean up temp files
			time.Sleep(1 * time.Second)
			for _, f := range tempFiles {
				os.Remove(f)
			}
		}()
	}

	return engine, nil
}
