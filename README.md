# HydraxGo 🚀

A high-performance, modular credential brute-forcer framework written in Go, inspired by Hydra. HydraxGo provides a clean command-line interface and supports multiple protocols with concurrent processing.

```
██╗  ██╗██╗   ██╗██████╗ ██████╗  █████╗ ██╗  ██╗ ██████╗  ██████╗ 
██║  ██║╚██╗ ██╔╝██╔══██╗██╔══██╗██╔══██╗╚██╗██╔╝██╔════╝ ██╔═══██╗
███████║ ╚████╔╝ ██║  ██║██████╔╝███████║ ╚███╔╝ ██║  ███╗██║   ██║
██╔══██║  ╚██╔╝  ██║  ██║██╔══██╗██╔══██║ ██╔██╗ ██║   ██║██║   ██║
██║  ██║   ██║   ██████╔╝██║  ██║██║  ██║██╔╝ ██╗╚██████╔╝╚██████╔╝
╚═╝  ╚═╝   ╚═╝   ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝  ╚═════╝ 
```

## ⚠️ Legal Disclaimer

**HydraxGo is intended for authorized security testing and educational purposes only.** 

- Only use on systems you own or have explicit written permission to test
- Unauthorized access attempts are illegal and may result in criminal charges
- Users are solely responsible for compliance with applicable laws
- The developers assume no liability for misuse of this tool

## 🌟 Features

- **Multi-Protocol Support**: SSH, FTP, HTTP Basic Authentication
- **High Performance**: Concurrent processing with configurable worker pools
- **Hydra-Compatible CLI**: Familiar command-line interface for penetration testers
- **Flexible Input**: Support for wordlists or single credentials
- **Detailed Logging**: Configurable verbosity levels and result logging
- **Cross-Platform**: Runs on Linux, macOS, and Windows
- **Modular Architecture**: Easy to extend with new protocols

## 🚀 Quick Start

### Installation

#### Option 1: Download Pre-built Binary
```bash
# Download for your platform from releases
wget https://github.com/miirshe/hydraxgo/releases/latest/download/hydraxgo-linux-amd64
chmod +x hydraxgo-linux-amd64
sudo mv hydraxgo-linux-amd64 /usr/local/bin/hydraxgo
```

#### Option 2: Build from Source
```bash
# Install Go (if not already installed)
sudo apt update && sudo apt install golang-go

# Clone and build
git clone https://github.com/yourusername/hydraxgo.git
cd hydraxgo
go build -o hydraxgo .
```

#### Option 3: Cross-compile for Different Platforms
```bash
# Run the build script
./build.sh

# Use the appropriate binary for your target platform
# Linux: builds/hydraxgo-linux-amd64
# Windows: builds/hydraxgo-windows-amd64.exe
# macOS: builds/hydraxgo-darwin-amd64
```

### Basic Usage

```bash
# Show help
./hydraxgo -help

# SSH brute-force with wordlists
./hydraxgo -t 192.168.1.100 -s 22 -m ssh -L users.txt -P passwords.txt

# FTP with single credentials
./hydraxgo -t 192.168.1.100 -s 21 -m ftp -l admin -p password123

# HTTP Basic Auth with verbose output
./hydraxgo -t http://192.168.1.100/admin -m http_basic -L users.txt -P passwords.txt -v
```

## 📖 Command-Line Options

### Target and Protocol Options
```
-t string    Target host (IP address or hostname)
-s string    Target port (optional, uses default ports if not specified)
-m string    Protocol module (ssh, ftp, http_basic)
```

### Credential Options
```
-L string    Username list file (one username per line)
-P string    Password list file (one password per line)
-l string    Single username
-p string    Single password
```

### Engine Options
```
-T int       Number of concurrent workers (default: 10)
-w string    Timeout for each attempt (default: 30s)
-R int       Number of retries for failed connections (default: 3)
```

### Output Options
```
-v           Verbose output (info level)
-vv          Very verbose output (debug level)
-o string    Output file for successful logins (default: results.txt)
```

### General Options
```
-help        Show help message
-version     Show version information
-config      Use configuration file instead of command-line args
```

## 🎯 Usage Examples

### SSH Brute-Force

```bash
# Basic SSH attack with wordlists
./hydraxgo -t 192.168.1.100 -s 22 -m ssh -L usernames.txt -P passwords.txt

# SSH with single username and password list
./hydraxgo -t 192.168.1.100 -m ssh -l root -P common_passwords.txt

# SSH with custom settings
./hydraxgo -t 192.168.1.100 -s 2222 -m ssh -L users.txt -P passwords.txt -T 20 -w 10s -v
```

### FTP Brute-Force

```bash
# Basic FTP attack
./hydraxgo -t 192.168.1.100 -s 21 -m ftp -L usernames.txt -P passwords.txt

# FTP with single credentials
./hydraxgo -t ftp.example.com -m ftp -l anonymous -p guest

# FTP with verbose output
./hydraxgo -t 192.168.1.100 -m ftp -L users.txt -P passwords.txt -vv -o ftp_results.txt
```

### HTTP Basic Authentication

```bash
# Basic HTTP attack
./hydraxgo -t http://192.168.1.100/admin -m http_basic -L users.txt -P passwords.txt

# HTTPS with custom port
./hydraxgo -t https://192.168.1.100:8443/login -m http_basic -L users.txt -P passwords.txt

# HTTP with single credentials
./hydraxgo -t http://example.com/admin -m http_basic -l admin -p password123
```

### Advanced Usage

```bash
# High-performance attack with many workers
./hydraxgo -t 192.168.1.100 -m ssh -L users.txt -P passwords.txt -T 50 -w 5s

# Attack with retry logic for unstable connections
./hydraxgo -t 192.168.1.100 -m ssh -L users.txt -P passwords.txt -R 5 -w 15s

# Debug mode for troubleshooting
./hydraxgo -t 192.168.1.100 -m ssh -l root -p password -vv
```

## 📁 Creating Wordlists

### Username Lists
```bash
# Create a basic username list
cat > usernames.txt << EOF
admin
administrator
root
user
guest
test
demo
service
operator
manager
support
webadmin
ftpuser
EOF
```

### Password Lists
```bash
# Create a basic password list
cat > passwords.txt << EOF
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
EOF
```

### Using Existing Wordlists
```bash
# Use SecLists (popular wordlist collection)
git clone https://github.com/danielmiessler/SecLists.git

# Common usernames
./hydraxgo -t target -m ssh -L SecLists/Usernames/top-usernames-shortlist.txt -P passwords.txt

# Common passwords
./hydraxgo -t target -m ssh -L usernames.txt -P SecLists/Passwords/Common-Credentials/10k-most-common.txt
```

## 🔧 Configuration File Mode

For complex scenarios, you can use a configuration file:

```bash
# Create example configuration
./hydraxgo -create-config

# Use configuration file
./hydraxgo -config my-config.yaml
```

Example configuration file:
```yaml
targets:
  ssh:
    - "192.168.1.100:22"
    - "192.168.1.101:22"
  ftp:
    - "192.168.1.100:21"
  http:
    - "http://192.168.1.100/admin"

credentials:
  username_file: "usernames.txt"
  password_file: "passwords.txt"

engine:
  workers: 15
  timeout: 20s
  retry_count: 3
  retry_delay: 1s

logging:
  level: "info"
  result_file: "results.txt"
```

## 🧪 Testing Setup

### Safe Testing Environment

**Always test on your own systems or with explicit permission!**

```bash
# Set up test SSH server with Docker
docker run -d -p 2222:22 --name test-ssh \
  -e USER_NAME=testuser \
  -e USER_PASSWORD=testpass \
  linuxserver/openssh-server

# Test against it
./hydraxgo -t 127.0.0.1 -s 2222 -m ssh -l testuser -p testpass

# Clean up
docker stop test-ssh && docker rm test-ssh
```

### Vulnerable VMs for Practice
- **Metasploitable 2/3**: Classic vulnerable Linux distributions
- **DVWA**: Damn Vulnerable Web Application
- **VulnHub VMs**: Various vulnerable virtual machines
- **HackTheBox**: Online penetration testing platform

## 📊 Understanding Results

### Successful Authentication
```
[2024-01-15 10:30:45] SUCCESS - Target: 192.168.1.100:22, Protocol: ssh, Username: admin, Password: password123
```

### Result File Format
The results are saved to a file (default: `results.txt`) with the following format:
```
[TIMESTAMP] SUCCESS - Target: HOST:PORT, Protocol: PROTOCOL, Username: USER, Password: PASS
```

### Verbose Output Levels
- **Normal**: Shows only successful authentications
- **Verbose (-v)**: Shows progress and connection information
- **Very Verbose (-vv)**: Shows debug information and all attempts

## 🚨 Troubleshooting

### Common Issues

#### "exec format error"
```bash
# You're using the wrong binary for your platform
# Solution: Use the correct binary or recompile
GOOS=linux GOARCH=amd64 go build -o hydraxgo .
```

#### "permission denied"
```bash
# Binary is not executable
chmod +x hydraxgo
```

#### "connection refused"
```bash
# Target service is not running or blocked by firewall
# Verify the service is running:
nmap -p 22 192.168.1.100
```

#### "too many open files"
```bash
# Reduce the number of workers
./hydraxgo -t target -m protocol -L users.txt -P passwords.txt -T 5
```

### Debug Mode
```bash
# Use very verbose mode to see detailed inf
./hydraxgo -t target -m protocol -l user -p pass -vv
```

## 🏗️ Architecture

HydraxGo uses a modular architecture:

- **Core Engine**: Orchestrates the brute-force operation
- **Worker Pool**: Manages concurrent authentication attempts
- **Protocol Modules**: Implement specific authentication protocols
- **Wordlist Manager**: Handles credential file pro**Logger**: Provides configurable logging and result output

## 🤝 Contributing

Contributions are welcome! Please read our contributing guidelines:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

### Adding New Protocols

To add a new protocol, implement the `Protocol` interface:

```go
type Protocol interface {
    Name() string
    Authenticate(target, username, password string) (*AuthResult, error)
    ValidateTarget(target string) error
}
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by the original [Hydra](https://github.com/vanhauser-thc/thc-hydra) tool
- Built with the Go programming language
- Thanks to the security community for feedback and contributions

## 📞 Support

- **Issues**: Report bugs and request features on GitHub Issues
- **Discussions**: Join the community discussions
- **Security**: Report security vulnerabilities privately

---

**Remember**: Always use HydraxGo responsibly and only on systems you own or have explicit permission to test. Happy (ethical) hacking! 🔐