# knot

**Modern CLI for managing ports and processes.**

`knot` is a developer-friendly, interactive TUI replacement for `lsof -i` and similar tools. It helps you quickly identify what is running on which port and allows you to "untie" (kill) processes with ease.

## Features

- 🔍 **Interactive List**: Browse active network connections and listening ports.
- 🎨 **Beautiful UI**: Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) for a modern terminal experience.
- ✂️ **Untie**: Kill processes directly from the UI.
- 🚀 **Fast**: Written in Go for high performance.

## Installation

### Using Mise (Recommended)

This project uses [mise](https://mise.jdx.dev/) for dependency management.

```bash
mise trusted # Trust this directory's config
mise install # Install dependencies (Go, etc.)
```

### Build from Source

```bash
go install github.com/yourusername/knot@latest
```

## Usage

### Running Locally

You can use `make` or `mise` to run the project:

```bash
make run      # Build and run
make build    # Build binary only
make test     # Run tests
make fmt      # Format code
make vet      # Vet code
```

Or using `mise`:

```bash
mise run build
mise run run
mise run watch # Live reload with air
```

To run directly from source:

```bash
go run ./cmd/knot
```

- Use **Up/Down** arrows to navigate.
- Press **Enter** to inspect details or kill a process.
- Press **/** to filter.
- Press **q** or **Esc** to quit.

## License

MIT
