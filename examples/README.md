# HydraxGo Examples

This directory contains example wordlists and scripts to help you get started with HydraxGo quickly.

## 📁 Wordlists

### General Purpose
- `common-usernames.txt` - Common usernames across all services
- `common-passwords.txt` - Common passwords for brute-force attacks

### Service-Specific
- `ssh-usernames.txt` - SSH-specific usernames (system accounts, services)
- `ftp-usernames.txt` - FTP-specific usernames (anonymous, ftp, etc.)
- `web-usernames.txt` - Web application usernames (admin, webadmin, etc.)

## 🚀 Quick Test Scripts

### SSH Testing
```bash
# Test SSH with default wordlists
./quick-ssh-test.sh 192.168.1.100

# Test SSH on custom port
./quick-ssh-test.sh 192.168.1.100 2222
```

### FTP Testing
```bash
# Test FTP with default wordlists
./quick-ftp-test.sh 192.168.1.100

# Test FTP on custom port
./quick-ftp-test.sh 192.168.1.100 2121
```

### Web Testing
```bash
# Test HTTP Basic Auth
./quick-web-test.sh http://192.168.1.100/admin

# Test HTTPS with custom port
./quick-web-test.sh https://192.168.1.100:8443/manager
```

## 🎯 Manual Examples

### SSH Examples
```bash
# Basic SSH attack
../hydraxgo -t 192.168.1.100 -m ssh -L ssh-usernames.txt -P common-passwords.txt

# SSH with single user
../hydraxgo -t 192.168.1.100 -m ssh -l root -P common-passwords.txt

# SSH with verbose output
../hydraxgo -t 192.168.1.100 -m ssh -L ssh-usernames.txt -P common-passwords.txt -v
```

### FTP Examples
```bash
# Test anonymous FTP
../hydraxgo -t 192.168.1.100 -m ftp -l anonymous -p ""

# FTP brute-force
../hydraxgo -t 192.168.1.100 -m ftp -L ftp-usernames.txt -P common-passwords.txt

# FTP with custom settings
../hydraxgo -t 192.168.1.100 -m ftp -L ftp-usernames.txt -P common-passwords.txt -T 5 -w 20s
```

### HTTP Examples
```bash
# HTTP Basic Auth attack
../hydraxgo -t http://192.168.1.100/admin -m http_basic -L web-usernames.txt -P common-passwords.txt

# HTTPS attack
../hydraxgo -t https://192.168.1.100/login -m http_basic -L web-usernames.txt -P common-passwords.txt

# HTTP with single credentials
../hydraxgo -t http://192.168.1.100/admin -m http_basic -l admin -p password123
```

## 🔧 Customizing Wordlists

### Adding Your Own Usernames
```bash
# Add to existing list
echo "myuser" >> common-usernames.txt

# Create custom list
cat > my-usernames.txt << EOF
admin
administrator
myuser
testuser
EOF
```

### Adding Your Own Passwords
```bash
# Add to existing list
echo "mypassword" >> common-passwords.txt

# Create custom list from company name
cat > company-passwords.txt << EOF
CompanyName123
CompanyName2024
CompanyName!
company123
COMPANY123
EOF
```

## 📊 Understanding Results

### Successful Attack Output
```
[2024-01-15 10:30:45] SUCCESS - Target: 192.168.1.100:22, Protocol: ssh, Username: admin, Password: password123
```

### Result Files
- Results are automatically saved with timestamps
- Format: `ssh_results_20240115_103045.txt`
- Contains only successful authentications

## ⚠️ Safety Tips

1. **Always test on your own systems first**
2. **Start with small wordlists** to avoid overwhelming targets
3. **Use low worker counts** (-T 5) for initial testing
4. **Enable verbose mode** (-v) to monitor progress
5. **Check target availability** before starting attacks

## 🧪 Setting Up Test Environment

### Docker Test Containers
```bash
# SSH test server
docker run -d -p 2222:22 --name test-ssh \
  -e USER_NAME=testuser \
  -e USER_PASSWORD=testpass \
  linuxserver/openssh-server

# Test against it
../hydraxgo -t 127.0.0.1 -s 2222 -m ssh -l testuser -p testpass

# FTP test server
docker run -d -p 2121:21 --name test-ftp \
  -e FTP_USER=testuser \
  -e FTP_PASS=testpass \
  stilliard/pure-ftpd

# Test against it
../hydraxgo -t 127.0.0.1 -s 2121 -m ftp -l testuser -p testpass

# Clean up
docker stop test-ssh test-ftp
docker rm test-ssh test-ftp
```

### Virtual Machines
- **Metasploitable 2/3**: Classic vulnerable Linux
- **DVWA**: Web application testing
- **VulnHub VMs**: Various vulnerable systems

## 🔍 Troubleshooting

### Common Issues
```bash
# Binary not found
cd .. && go build -o hydraxgo .

# Permission denied
chmod +x ../hydraxgo

# Connection refused
nmap -p 22 192.168.1.100  # Check if service is running

# Too many failures
../hydraxgo -t target -m ssh -l user -p pass -vv  # Debug mode
```

### Performance Tuning
```bash
# Faster attacks (more workers)
../hydraxgo -t target -m ssh -L users.txt -P passwords.txt -T 20

# Slower, more reliable
../hydraxgo -t target -m ssh -L users.txt -P passwords.txt -T 3 -w 30s

# Quick timeout for fast scanning
../hydraxgo -t target -m ssh -L users.txt -P passwords.txt -w 5s
```

## 📚 Additional Resources

- **SecLists**: https://github.com/danielmiessler/SecLists
- **FuzzDB**: https://github.com/fuzzdb-project/fuzzdb
- **PayloadsAllTheThings**: https://github.com/swisskyrepo/PayloadsAllTheThings

Remember: Always use these examples responsibly and only on systems you own or have explicit permission to test! 🔐