# HydraxGo Quick Usage Guide

## 🚀 Quick Commands

### SSH Attacks
```bash
# Basic SSH with wordlists
./hydraxgo -t 192.168.1.100 -s 22 -m ssh -L users.txt -P passwords.txt

# SSH with single user, multiple passwords
./hydraxgo -t 192.168.1.100 -m ssh -l root -P passwords.txt

# SSH with single credentials (quick test)
./hydraxgo -t 192.168.1.100 -m ssh -l admin -p password123
```

### FTP Attacks
```bash
# Basic FTP with wordlists
./hydraxgo -t 192.168.1.100 -s 21 -m ftp -L users.txt -P passwords.txt

# FTP anonymous login test
./hydraxgo -t 192.168.1.100 -m ftp -l anonymous -p ""

# FTP with custom port
./hydraxgo -t 192.168.1.100 -s 2121 -m ftp -L users.txt -P passwords.txt
```

### HTTP Basic Auth Attacks
```bash
# Basic HTTP attack
./hydraxgo -t http://192.168.1.100/admin -m http_basic -L users.txt -P passwords.txt

# HTTPS attack
./hydraxgo -t https://192.168.1.100/login -m http_basic -L users.txt -P passwords.txt

# HTTP with custom path
./hydraxgo -t http://192.168.1.100:8080/manager -m http_basic -l admin -P passwords.txt
```

## ⚡ Performance Tuning

```bash
# High-speed attack (more workers)
./hydraxgo -t target -m ssh -L users.txt -P passwords.txt -T 20

# Fast timeout for quick scans
./hydraxgo -t target -m ssh -L users.txt -P passwords.txt -w 5s

# Slower, more reliable (for unstable connections)
./hydraxgo -t target -m ssh -L users.txt -P passwords.txt -T 5 -w 30s -R 5
```

## 🔍 Debugging

```bash
# Verbose output
./hydraxgo -t target -m ssh -l user -p pass -v

# Very verbose (debug mode)
./hydraxgo -t target -m ssh -l user -p pass -vv

# Custom output file
./hydraxgo -t target -m ssh -L users.txt -P passwords.txt -o my_results.txt
```

## 📝 Common Wordlists

### Create Quick Test Lists
```bash
# Quick username list
echo -e "admin\nroot\nuser\nguest\ntest" > users.txt

# Quick password list  
echo -e "password\n123456\nadmin\nroot\ntest" > passwords.txt
```

### One-liner Attacks
```bash
# SSH with inline credentials
echo "admin" | ./hydraxgo -t 192.168.1.100 -m ssh -L /dev/stdin -p password123

# Test common admin credentials
./hydraxgo -t 192.168.1.100 -m ssh -l admin -p admin
```

## 🎯 Target Formats

```bash
# SSH/FTP: host:port or just host (uses default port)
./hydraxgo -t 192.168.1.100:22 -m ssh -l user -p pass
./hydraxgo -t 192.168.1.100 -m ssh -l user -p pass  # Uses port 22

# HTTP: Full URL required
./hydraxgo -t http://192.168.1.100/admin -m http_basic -l user -p pass
./hydraxgo -t https://example.com:8443/login -m http_basic -l user -p pass
```

## ⚠️ Important Notes

- **Always get permission** before testing any system
- **Start with low worker count** (-T 5) to avoid overwhelming targets
- **Use verbose mode** (-v or -vv) when troubleshooting
- **Check results.txt** for successful authentications
- **Test on your own lab** environment first

## 🔧 Quick Setup for Testing

```bash
# Build for your platform
go build -o hydraxgo .

# Or use the build script for multiple platforms
./build.sh

# Make executable (Linux/macOS)
chmod +x hydraxgo

# Quick test (replace with your test target)
./hydraxgo -t 127.0.0.1 -m ssh -l testuser -p testpass -vv
```