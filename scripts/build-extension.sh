#!/bin/bash
set -e

echo "🔨 Building EF Themes Zed Extension..."

# Clean and create directories
rm -rf zed-extension/themes/*.json
mkdir -p zed-extension/themes

# Download themes if not present
if [ ! -d "testdata/ef-themes" ] || [ -z "$(ls -A testdata/ef-themes 2>/dev/null)" ]; then
    echo "📥 Downloading ef-themes..."
    go run cmd/main.go download
fi

# Convert all themes as unified family
echo "📦 Converting all themes as unified family..."
go run cmd/main.go convert-all -o zed-extension/themes/

# Verify the family file was created
if [ ! -f "zed-extension/themes/ef-themes.json" ]; then
    echo "❌ Failed to generate ef-themes.json"
    exit 1
fi

# Get theme count from the JSON file
THEME_COUNT=$(grep -o '"name":\s*"ef-[^"]*"' zed-extension/themes/ef-themes.json | wc -l)
FILE_SIZE=$(du -h zed-extension/themes/ef-themes.json | cut -f1)

echo "✅ Generated unified EF Themes family:"
echo "   📊 $THEME_COUNT theme variants"
echo "   📁 File size: $FILE_SIZE"

# For theme-only extensions, we don't need WebAssembly
echo "✅ Theme-only extension - no WebAssembly compilation needed"
cd zed-extension

# Clean up Rust files since we don't need them for themes
rm -rf src/ Cargo.toml target/ 2>/dev/null || true

cd ..

echo "🎉 Extension ready at: zed-extension/"
echo ""
echo "📦 Extension contents:"
echo "   • extension.toml (manifest)"
echo "   • themes/ef-themes.json (unified theme family with $THEME_COUNT variants)"
echo ""
echo "📋 Next steps:"
echo "1. Test locally: ./scripts/dev-install.sh"
echo "2. Package: tar -czf ef-themes-zed-extension.tar.gz zed-extension/"
echo "3. Publish: Fork zed-industries/extensions and add as submodule"