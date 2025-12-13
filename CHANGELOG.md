# Changelog

All notable changes to hexmsg will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-12-13

### Added

- Initial release of hexmsg, an AI-powered commit message generator
- Core functionality to analyze git diffs and generate commit messages using Google Gemini 2.5 Flash
- Interactive mode that prompts users to accept or reject suggested commit messages
- Support for analyzing staged changes (default) or all changes (staged + unstaged)
- Command-line interface with the following commands:
  - `hexmsg suggest` - Analyze changes and suggest a commit message
    - `--all` / `-a` flag to include both staged and unstaged changes
    - `--no-interactive` / `-n` flag to skip confirmation prompt
  - `hexmsg info` - Display information about hexmsg and configuration status
  - `hexmsg status` - Show git repository and API key configuration status
  - `hexmsg config set-key` - Set your Google AI API key
  - `hexmsg config get-key` - Check if API key is configured
  - `hexmsg config clear` - Clear stored configuration
  - `hexmsg --version` / `-v` - Display version information
  - `hexmsg --help` / `-h` - Display help information
  - `hexmsg completion` - Generate shell completion scripts (bash, zsh, fish)
- Configuration management that securely stores API keys locally
- Cross-platform support for Linux, macOS (Intel and Apple Silicon), and Windows
- Automatic commit message application after user confirmation
- Prompt engineering optimized for generating clear, conventional commit messages
- Build system with Makefile for easy cross-platform compilation

### Technical Details

- Built with Go 1.21+
- Uses Google Gemini 2.5 Flash API for AI-powered commit message generation
- Configuration stored in platform-specific directories:
  - Linux/macOS: `~/.config/hexmsg/config.yaml`
  - Windows: `%APPDATA%\hexmsg\config.yaml`
- Secure API key storage with file permissions (0600)

### Documentation

- Comprehensive README with installation instructions for all platforms
- Detailed usage examples and command reference
- Prerequisites and setup instructions for Google AI API key

[1.0.0]: https://github.com/hexullu/hexmsg-cli/releases/tag/v1.0.0

