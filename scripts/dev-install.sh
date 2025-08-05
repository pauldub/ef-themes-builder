#!/bin/bash
set -e

ZED_THEMES_DIR="$HOME/.config/zed/themes"

echo "🎨 Installing EF Themes family for Zed development..."

# Create Zed themes directory if it doesn't exist
mkdir -p "$ZED_THEMES_DIR"

# Check if themes directory exists, if not download first
if [ ! -d "testdata/ef-themes" ] || [ -z "$(ls -A testdata/ef-themes 2>/dev/null)" ]; then
    echo "📥 Downloading ef-themes first..."
    go run cmd/main.go download
fi

# Convert all themes as a unified family
echo "🔄 Converting all ef-themes to unified family..."
go run cmd/main.go convert-all

# Copy unified theme family to Zed
cp "themes/ef-themes.json" "$ZED_THEMES_DIR/"

echo "✅ EF Themes family installed successfully!"
echo ""
echo "📋 Available themes in Zed:"
echo "   • Cmd+Shift+P → 'theme selector' → search 'ef-'"
echo "   • 34 themes total (17 dark, 17 light variants)"
echo ""
echo "🎯 Popular themes to try:"
echo "   • ef-autumn (dark, warm colors)"
echo "   • ef-bio (dark, green-focused)"
echo "   • ef-light (classic light theme)"
echo "   • ef-dark (classic dark theme)"
echo ""
echo "⚙️  Or set in ~/.config/zed/settings.json:"
echo "   {\"theme\": \"ef-autumn\"}"