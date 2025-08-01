# Changelog

All notable changes to HydraxGo will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-01-15

### Added
- Initial release of HydraxGo
- Support for SSH, FTP, and HTTP Basic Authentication protocols
- Hydra-compatible command-line interface
- Concurrent processing with configurable worker pools
- Flexible credential input (wordlists or single credentials)
- Comprehensive logging with multiple verbosity levels
- Cross-platform support (Linux, macOS, Windows)
- Modular architecture for easy protocol extension
- Configuration file support for complex scenarios
- Automatic retry logic with exponential backoff
- Result logging with timestamps
- Example wordlists and quick-start scripts

### Features
- **Multi-Protocol Support**: SSH, FTP, HTTP Basic Auth
- **High Performance**: Concurrent worker pool architecture
- **Flexible Input**: Support for `-L`/`-P` (wordlists) and `-l`/`-p` (single credentials)
- **Hydra-Style CLI**: Familiar interface for penetration testers
- **Configurable Engine**: Adjustable workers, timeouts, and retry logic
- **Verbose Logging**: Debug mode with detailed output
- **Cross-Platform**: Builds for Linux, macOS, and Windows
- **Safety Features**: Input validation and error handling

### Command-Line Options
- `-t`: Target host specification
- `-s`: Target port specification
- `-m`: Protocol module selection
- `-L`: Username wordlist file
- `-P`: Password wordlist file
- `-l`: Single username
- `-p`: Single password
- `-T`: Number of concurrent workers
- `-w`: Timeout per attempt
- `-R`: Retry count for failed connections
- `-v`: Verbose output
- `-vv`: Very verbose (debug) output
- `-o`: Output file for results

### Protocols
- **SSH**: Secure Shell authentication
- **FTP**: File Transfer Protocol authentication
- **HTTP Basic**: HTTP Basic Authentication

### Documentation
- Comprehensive README with usage examples
- Quick usage guide (USAGE.md)
- Deployment guide for different platforms
- Example wordlists and scripts
- Troubleshooting guide

### Build System
- Multi-platform build script
- Cross-compilation support
- Optimized binary sizes with `-ldflags="-s -w"`

## [Unreleased]

### Planned Features
- RDP (Remote Desktop Protocol) support
- SMB (Server Message Block) support
- SNMP (Simple Network Management Protocol) support
- Telnet protocol support
- MySQL database authentication
- PostgreSQL database authentication
- MongoDB authentication
- Redis authentication
- Custom protocol plugin system
- Rate limiting options
- Resume functionality for interrupted attacks
- Statistics and progress reporting
- JSON output format
- Integration with popular security frameworks

### Planned Improvements
- Enhanced error handling and recovery
- Better memory management for large wordlists
- Improved performance optimizations
- Additional output formats (CSV, XML)
- Web-based dashboard (optional)
- Integration with vulnerability scanners
- Custom wordlist generation tools
- Distributed attack coordination

---

## Version History

- **v1.0.0**: Initial release with core functionality
- **v0.9.0**: Beta release for testing
- **v0.1.0**: Alpha release with basic SSH support

## Contributing

We welcome contributions! Please see our contributing guidelines for more information on how to submit bug reports, feature requests, and pull requests.

## Security

If you discover a security vulnerability, please report it privately to the maintainers. Do not create public issues for security vulnerabilities.