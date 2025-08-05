# EF Themes Builder

Convert [Protesilaos Stavrou's ef-themes](https://github.com/protesilaos/ef-themes) from Emacs Lisp to other editor formats.

## ✨ Features

- **S-expression Parser**: Native Lisp parsing for robust theme extraction
- **Zed Support**: Complete conversion to Zed JSON format
- **CLI Tool**: Easy command-line interface
- **Extensible**: Architecture ready for Vim/NeoVim support

## 🚀 Quick Start

### One-Command Installation
```bash
# Download, convert, and install all EF Themes for Zed
./scripts/dev-install.sh

# That's it! All 34 themes are now available in Zed
```

### Manual Commands
```bash
# Download all ef-themes from GitHub (auto-discovers themes)
go run cmd/main.go download

# Convert all themes as unified family
go run cmd/main.go convert-all

# Convert a single theme (legacy)
go run cmd/main.go convert testdata/ef-themes/ef-autumn-theme.el
```

### Development Testing
```bash
# Install complete EF Themes family
./scripts/dev-install.sh

# Then in Zed: Cmd+Shift+P → "theme selector" → search "ef-"
# Choose from 34 theme variants!
```

## 📦 Publishing as Zed Extension

### Option 1: Direct Installation (Recommended)
```bash
# Install unified EF Themes family (34 themes in one file)
./scripts/dev-install.sh

# Themes are immediately available in Zed theme selector
```

### Option 2: Build Complete Extension
```bash
# Generate unified theme family + WebAssembly extension
./scripts/build-extension.sh

# Package for distribution
tar -czf ef-themes-zed-extension.tar.gz zed-extension/
```

### Option 3: Official Zed Registry
1. Fork [zed-industries/extensions](https://github.com/zed-industries/extensions)
2. Add your extension as a Git submodule
3. Update `extensions.toml`
4. Open a pull request

## 🏗️ Architecture

```
ef-themes-builder/
├── cmd/main.go              # CLI entry point
├── internal/cli/            # Cobra commands
├── pkg/
│   ├── sexp.go             # S-expression parser
│   ├── parser.go           # ef-themes parser  
│   ├── zed_converter.go    # Zed JSON conversion
│   └── types.go            # Type definitions
├── zed-extension/          # Zed extension structure
│   ├── extension.toml      # Extension manifest
│   ├── themes/             # Generated theme JSON files
│   └── src/lib.rs          # Rust WebAssembly code
└── scripts/                # Development helpers
```

## 🧪 Testing Themes

### Live Development
```bash
# Convert and auto-install
go run cmd/main.go convert testdata/ef-themes/ef-autumn-theme.el
cp themes/ef-autumn.json ~/.config/zed/themes/

# Switch theme in Zed
# Cmd+Shift+P → "theme selector" → select theme
```

### Settings.json Configuration
```json
{
  "theme": "ef-autumn",
  "ui_font_size": 16,
  "buffer_font_size": 14
}
```

## 🎨 Supported Themes

The tool converts any ef-theme file. Popular themes include:
- `ef-autumn` (dark, warm colors)
- `ef-bio` (dark, green-focused)  
- `ef-light` (light mode)
- `ef-dark` (classic dark)
- All 16+ ef-themes variants

## 🛠️ Development

### Prerequisites
- Go 1.21+
- Rust (for WebAssembly extension)

### Testing
```bash
# Run all tests  
go test ./pkg -v

# Test specific converter
go test ./pkg -v -run TestZedConverter
```

### Adding New Formats
1. Create new converter in `pkg/` (e.g., `vim_converter.go`)
2. Implement conversion logic
3. Add CLI support in `internal/cli/convert.go`
4. Add tests

## 📄 License

MIT License - feel free to use and modify.

## 👨‍💻 Author

**Paul d'Hubert** - Created the ef-themes-builder conversion tool

## 🙏 Credits

- [Protesilaos Stavrou](https://github.com/protesilaos) for the beautiful original ef-themes
- [Zed](https://zed.dev) for the excellent editor and extension system