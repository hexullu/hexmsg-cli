# hexmsg

AI-powered commit message generator for developers.

`hexmsg` is a CLI tool that helps developers create meaningful and clear commit messages by analyzing code changes and suggesting optimal commit messages using AI.

## Features

- 🤖 **AI-Powered**: Uses Google Gemini 2.5 Flash to generate intelligent commit messages
- 🔍 **Smart Analysis**: Analyzes git diffs to understand code changes
- ⚡ **Fast**: Get commit message suggestions in seconds
- 🔒 **Secure**: Your API key is stored locally and securely
- 🚀 **Easy to Use**: Simple commands for everyday workflow

## Prerequisites

**⚠️ Important:** Before using hexmsg, you must set up your Google AI API key.

hexmsg uses **Google Gemini 2.5 Flash** model to generate commit messages. You'll need a Google AI API key to use this tool.

1. Get your API key from [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Set it up using: `hexmsg config set-key <your-api-key>`

## Installation

### From Release

1. **Download** the latest release for your platform from [GitHub Releases](https://github.com/hexullu/hexmsg-cli/releases/latest):
   - **Linux (amd64)**: `hexmsg-*-linux-amd64.zip`
   - **macOS (amd64)**: `hexmsg-*-darwin-amd64.zip` (Intel)
   - **macOS (arm64)**: `hexmsg-*-darwin-arm64.zip` (Apple Silicon)
   - **Windows (amd64)**: `hexmsg-*-windows-amd64.zip`

2. **Extract** the ZIP file and **install** the binary to make it available globally:

#### Linux

```bash
# Extract the ZIP file
unzip hexmsg-*-linux-amd64.zip

# Make executable
chmod +x hexmsg

# Install to system PATH (requires sudo)
sudo mv hexmsg /usr/local/bin/

# Verify installation
hexmsg --version
```

**Alternative (user-only installation):**
```bash
# Extract the ZIP file
unzip hexmsg-*-linux-amd64.zip

# Create ~/bin if it doesn't exist
mkdir -p ~/bin

# Move binary
mv hexmsg ~/bin/

# Add to PATH (add this line to ~/.bashrc or ~/.zshrc)
export PATH="$HOME/bin:$PATH"

# Reload shell
source ~/.bashrc  # or source ~/.zshrc
```

#### macOS

```bash
# Extract the ZIP file (use darwin-arm64.zip for Apple Silicon)
unzip hexmsg-*-darwin-amd64.zip  # or hexmsg-*-darwin-arm64.zip

# Make executable
chmod +x hexmsg

# Install to system PATH (requires sudo)
sudo mv hexmsg /usr/local/bin/

# Verify installation
hexmsg --version
```

**Alternative (user-only installation):**
```bash
# Extract the ZIP file (use darwin-arm64.zip for Apple Silicon)
unzip hexmsg-*-darwin-amd64.zip  # or hexmsg-*-darwin-arm64.zip

# Create ~/bin if it doesn't exist
mkdir -p ~/bin

# Move binary
mv hexmsg ~/bin/

# Add to PATH (add this line to ~/.zshrc or ~/.bash_profile)
export PATH="$HOME/bin:$PATH"

# Reload shell
source ~/.zshrc  # or source ~/.bash_profile
```

#### Windows

**Option 1: Install to System PATH (Recommended)**

1. Extract the ZIP file (`hexmsg-*-windows-amd64.zip`)
2. Copy `hexmsg.exe` to a permanent location (e.g., `C:\Program Files\hexmsg\`)
3. Add to PATH:
   - Press `Win + R`, type `sysdm.cpl`, press Enter
   - Go to "Advanced" tab → "Environment Variables"
   - Under "System variables", find "Path" and click "Edit"
   - Click "New" and add: `C:\Program Files\hexmsg`
   - Click "OK" on all dialogs
3. Open a new Command Prompt or PowerShell
4. Verify: `hexmsg --version`

**Option 2: Install to User PATH**

1. Extract the ZIP file (`hexmsg-*-windows-amd64.zip`)
2. Copy `hexmsg.exe` to `C:\Users\YourUsername\bin\` (create folder if needed)
3. Add to User PATH:
   - Press `Win + R`, type `sysdm.cpl`, press Enter
   - Go to "Advanced" tab → "Environment Variables"
   - Under "User variables", find "Path" (or create it) and click "Edit"
   - Click "New" and add: `C:\Users\YourUsername\bin`
   - Click "OK" on all dialogs
3. Open a new Command Prompt or PowerShell
4. Verify: `hexmsg --version`

### From Source

```bash
git clone https://github.com/hexullu/hexmsg-cli.git
cd hexmsg-cli
make build
```

## Quick Start

**⚠️ First-time setup (required):**

1. **Get your Google AI API key** from [Google AI Studio](https://aistudio.google.com/app/api-keys)

2. **Set your API key**:
   ```bash
   hexmsg config set-key YOUR_API_KEY
   ```

3. **Verify setup**:
   ```bash
   hexmsg config get-key
   ```

**Now you're ready to use hexmsg:**

4. **Suggest a commit message**:
   ```bash
   hexmsg suggest
   ```
   
   This will analyze your staged changes and suggest a commit message using Google Gemini 2.5 Flash. You'll be asked to confirm (y/n) before applying it.

## Commands

### `hexmsg suggest`
Analyze changes and suggest a commit message.

**Options:**
- `--all` / `-a`: Include both staged and unstaged changes
- `--no-interactive` / `-n`: Don't ask for confirmation, just show the suggestion

**Examples:**
```bash
# Analyze staged changes (default)
hexmsg suggest

# Analyze all changes (staged + unstaged)
hexmsg suggest --all

# Just show suggestion without asking to apply
hexmsg suggest --no-interactive
```

### `hexmsg info`
Display information about hexmsg including version and configuration status.

### `hexmsg status`
Display current status including git repository status and API key configuration.

### `hexmsg config set-key <api-key>`
Set your Google AI API key.

### `hexmsg config get-key`
Check if API key is configured.

### `hexmsg config clear`
Clear stored configuration.

### `hexmsg --version` / `hexmsg -v`
Show version information.

## Configuration

Configuration is stored in:
- **Linux/macOS**: `~/.config/hexmsg/config.yaml`
- **Windows**: `%APPDATA%\hexmsg\config.yaml`

## Development

### Prerequisites

- Go 1.21 or later

### Build

```bash
# Build for current platform
make build

# Build for all platforms
make build-all
```

### Run

```bash
make run
```

## License

This project is licensed under the Hexullu License. See [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please read the [LICENSE](LICENSE) file to understand the terms and conditions for contributing to this project.

Contributions should be made through pull requests to the official repository at https://github.com/hexullu/hexmsg-cli.

