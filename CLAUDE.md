# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

EF Themes Builder is a Go CLI tool that converts [Protesilaos Stavrou's ef-themes](https://github.com/protesilaos/ef-themes) from Emacs Lisp format to other editor formats, primarily targeting Zed editor. The tool includes a custom S-expression parser for robust Lisp parsing and can generate unified theme families containing all 34 theme variants.

## Development Commands

### Building and Running
```bash
# Run CLI directly with Go
go run cmd/main.go <command>

# Build binary
go build -o ef-themes-builder cmd/main.go

# Run tests
go test ./pkg -v

# Test specific functionality
go test ./pkg -v -run TestZedConverter
```

### Core CLI Commands
```bash
# Download all ef-themes from GitHub (auto-discovers theme files)
go run cmd/main.go download

# Convert all themes as unified family (default to ./themes/ef-themes.json)
go run cmd/main.go convert-all

# Convert single theme (legacy command)
go run cmd/main.go convert testdata/ef-themes/ef-autumn-theme.el

# Convert with custom output directory
go run cmd/main.go convert-all -o zed-extension/themes/
```

### Development Scripts
```bash
# Install unified theme family for Zed development testing
./scripts/dev-install.sh

# Build complete Zed extension package
./scripts/build-extension.sh
```

## Architecture

### Core Components
- **CLI Layer** (`internal/cli/`): Cobra-based command interface with three main commands: `convert`, `convert-all`, `download`
- **Parser** (`pkg/parser.go`): Custom S-expression parser specifically designed for ef-themes Lisp format
- **Types** (`pkg/types.go`): Complete type definitions for themes and Zed JSON format with 100+ color properties
- **Converter** (`pkg/zed_converter.go`): Sophisticated theme conversion logic with family-based output

### Key Architecture Patterns
- **Unified Theme Families**: Converts all themes into a single JSON file with multiple theme variants rather than individual files
- **S-expression Parsing**: Custom Lisp parser handles ef-themes format without external dependencies
- **Color Mapping**: Comprehensive mapping from ef-themes color names to Zed's extensive color system (borders, surfaces, syntax highlighting, terminal colors)
- **Mode Detection**: Automatically detects light/dark theme variants based on ef-themes naming and content

### Data Flow
1. **Download**: Auto-discovers and downloads all ef-theme files from GitHub
2. **Parse**: Custom S-expression parser extracts color palettes from Lisp format
3. **Transform**: Maps ef-themes colors to Zed's comprehensive color system
4. **Output**: Generates unified JSON family file with all theme variants

### File Structure
```
ef-themes-builder/
├── cmd/main.go              # CLI entry point
├── internal/cli/            # Cobra command implementations
│   ├── root.go             # Root command setup
│   ├── convert.go          # Single theme conversion
│   ├── convert_all.go      # Family conversion with auto-discovery
│   └── download.go         # GitHub theme downloading
├── pkg/                     # Core functionality
│   ├── sexp.go             # S-expression parser
│   ├── parser.go           # ef-themes parser
│   ├── types.go            # Type definitions
│   └── zed_converter.go    # Zed JSON conversion
├── zed-extension/          # Zed extension structure
│   ├── extension.toml      # Extension manifest
│   └── themes/             # Generated theme JSON files
├── scripts/                # Development helpers
└── testdata/ef-themes/     # Downloaded theme files
```

## Testing and Development

### Theme Testing Workflow
```bash
# Install for immediate testing in Zed
./scripts/dev-install.sh

# Then in Zed: Cmd+Shift+P → "theme selector" → search "ef-"
# Choose from 34 theme variants
```

### Manual Theme Installation
```bash
# Convert specific theme for testing
go run cmd/main.go convert testdata/ef-themes/ef-autumn-theme.el
cp themes/ef-autumn.json ~/.config/zed/themes/
```

### Extension Development
- Themes are packaged as unified families rather than individual files
- Extension manifest is in `zed-extension/extension.toml`
- Build script generates complete extension structure without WebAssembly (theme-only extension)

## Key Technical Details

### Color System Complexity
The Zed converter handles 100+ distinct color properties including UI elements (borders, surfaces, panels), editor elements (gutters, line numbers, highlights), terminal colors (ANSI + bright variants), syntax highlighting, and collaborative editing colors.

### Parser Robustness
Custom S-expression parser specifically designed for ef-themes format, handling nested structures and color definitions without external Lisp dependencies.

### Family-Based Architecture
Unlike traditional theme converters that output individual files, this tool creates unified theme families where all variants are contained in a single JSON file, improving theme management and reducing file proliferation.