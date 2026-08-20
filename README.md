# Code Formatter

![CI](https://github.com/Qyroxen/Code-Formatter/actions/workflows/ci.yml/badge.svg)
![CodeQL](https://github.com/Qyroxen/Code-Formatter/actions/workflows/codeql.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-yellow.svg)
![Stars](https://img.shields.io/github/stars/Qyroxen/Code-Formatter?style=social)
![Issues](https://img.shields.io/github/issues/Qyroxen/Code-Formatter)
![PRs](https://img.shields.io/github/issues-pr/Qyroxen/Code-Formatter)

> A production-ready CLI tool built with Go

[![Star Badge](https://img.shields.io/github/stars/Qyroxen/Code-Formatter?style=social)](https://github.com/Qyroxen/Code-Formatter/stargazers)

## What is it?

Code Formatter is a production-ready CLI tool built with Go. It provides powerful functionality with a beautiful terminal interface.

## Features

- Fast and efficient (written in Go)
- Beautiful CLI with colored output
- Comprehensive documentation
- GitHub Actions CI/CD
- CodeQL security analysis
- Dependabot for dependency updates
- MIT Licensed
- Fully offline - zero cloud dependency

## Quick Start

```bash
# Install
git clone https://github.com/Qyroxen/Code-Formatter.git
cd Code-Formatter
go build -o codeformatter .

# Run
./codeformatter --help
```

## CLI Usage

```bash
# Basic usage
./codeformatter

# With flags
./codeformatter --verbose --output json

# Get help
./codeformatter --help
```

## Examples

```bash
# Example 1
./codeformatter example1

# Example 2
./codeformatter example2 --flag value
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o codeformatter .

# Lint
golangci-lint run

# Security scan
codeql analyze
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## Security

For security vulnerabilities, please see [SECURITY.md](SECURITY.md).

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <a href="https://github.com/Qyroxen/Code-Formatter/stargazers">
    <img src="https://img.shields.io/github/stars/Qyroxen/Code-Formatter?style=social" alt="Star this repo">
  </a>
  <a href="https://github.com/Qyroxen/Code-Formatter/forks">
    <img src="https://img.shields.io/github/forks/Qyroxen/Code-Formatter?style=social" alt="Fork this repo">
  </a>
  <a href="https://github.com/Qyroxen/Code-Formatter/issues">
    <img src="https://img.shields.io/github/issues/Qyroxen/Code-Formatter" alt="Issues">
  </a>
  <a href="https://github.com/Qyroxen/Code-Formatter/pulls">
    <img src="https://img.shields.io/github/issues-pr/Qyroxen/Code-Formatter" alt="Pull Requests">
  </a>
</p>
