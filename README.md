# Go Health Checker

A simple command-line health checker for websites built with Go.

## Features

- Check if a website/domain is accessible
- Configurable port checking (defaults to port 80)
- Simple CLI interface using urfave/cli

## Installation

```bash
go build -o go-healthchecker
```

## Usage

```bash
# Check a domain on default port 80
./go-healthchecker --domain example.com

# Check a domain on specific port
./go-healthchecker --domain example.com --port 443

# Using short flags
./go-healthchecker -d example.com -p 443
```

## Examples

```bash
# Check Amazon on port 80
./go-healthchecker --domain amazon.com

# Check Amazon on HTTPS port 443
./go-healthchecker --domain amazon.com --port 443

# Check Google
./go-healthchecker --domain google.com
```

## Dependencies

- [urfave/cli/v2](https://github.com/urfave/cli) - CLI framework for Go

## Building

```bash
go mod tidy
go build
```

## License

MIT License