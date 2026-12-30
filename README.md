# 🦉 devfetch

Blazingly fast, customizable project & developer dashboard in your terminal written in Go.

## Features

- 🦉 **Developer Chronotype**: Analyzes your Git commit history to detect if you're a *Night Owl*, *Early Bird*, *Day Coder*, or *Evening Chiller* with an activity sparkline.
- 🎨 **Built-in TrueColor Themes**: Ships with `catppuccin`, `tokyo-night`, `gruvbox`, `dracula`, and `nord`.
- 🖼️ **Dynamic ASCII Art**: Automatically switches ASCII mascot based on your project's dominant language (or uses your custom art from config).
- ⚙️ **JSON Configuration**: Auto-generates `~/.config/devfetch/config.json` on first run.

## Installation

### Using Go

```bash
go install github.com/h1nchek/devfetch@latest
```

Make sure your Go binary directory is included in `PATH`.

### From Source

```bash
git clone https://github.com/h1nchek/devfetch.git
cd devfetch
go build -o devfetch .
sudo install -m 755 devfetch /usr/local/bin/devfetch
```

## Usage

Run inside any project directory:

```bash
devfetch
```

Useful flags:

- `devfetch` — analyze the current directory
- `devfetch /path/to/dir` — analyze a specific directory
- `devfetch -c, --config` — print path to `config.json`
- `devfetch --reset-config` — regenerate default configuration
- `devfetch -v, --version` — show version info
- `devfetch -h, --help` — show help message

## Requirements

- Go 1.22.2 or newer for building from source
- A terminal with **TrueColor** support (Kitty, Alacritty, WezTerm, Ghostty, Windows Terminal, etc.)
- Any **[Nerd Font](https://nerdfonts.com)** installed and enabled in your terminal (e.g. *JetBrainsMono Nerd Font*, *FiraCode Nerd Font*)

---

⭐ If you like **devfetch**, consider giving it a star on GitHub!
