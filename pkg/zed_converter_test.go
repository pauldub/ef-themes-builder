package pkg

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestZedConverter(t *testing.T) {
	// Parse a test theme
	parser := NewParser()
	theme, err := parser.ParseFile("../testdata/ef-themes/ef-autumn-theme.el")
	if err != nil {
		t.Fatalf("Failed to parse theme: %v", err)
	}

	// Convert to Zed format
	converter := NewZedConverter()
	zedTheme, err := converter.Convert(theme)
	if err != nil {
		t.Fatalf("Failed to convert theme: %v", err)
	}

	// Basic structure tests
	if zedTheme == nil {
		t.Fatal("Expected non-nil Zed theme")
	}

	if len(zedTheme.Themes) != 1 {
		t.Errorf("Expected 1 theme, got %d", len(zedTheme.Themes))
	}

	zedStyle := zedTheme.Themes[0]
	if zedStyle.Name != "ef-autumn" {
		t.Errorf("Expected theme name 'ef-autumn', got '%s'", zedStyle.Name)
	}

	if zedStyle.Appearance != "dark" {
		t.Errorf("Expected appearance 'dark', got '%s'", zedStyle.Appearance)
	}

	// Test some key colors
	style := zedStyle.Style
	if style.Background == "" {
		t.Error("Expected background color to be set")
	}

	if style.Text == "" {
		t.Error("Expected text color to be set")
	}

	if !strings.HasPrefix(style.Background, "#") {
		t.Errorf("Expected background to be hex color, got '%s'", style.Background)
	}

	// Test syntax colors
	if style.Syntax.Comment.Color == "" {
		t.Error("Expected comment color to be set")
	}

	if style.Syntax.String.Color == "" {
		t.Error("Expected string color to be set")
	}

	if style.Syntax.Keyword.Color == "" {
		t.Error("Expected keyword color to be set")
	}

	t.Logf("Successfully converted theme with background: %s, text: %s", 
		style.Background, style.Text)
}

func TestZedConverterJSON(t *testing.T) {
	// Parse a test theme
	parser := NewParser()
	theme, err := parser.ParseFile("../testdata/ef-themes/ef-autumn-theme.el")
	if err != nil {
		t.Fatalf("Failed to parse theme: %v", err)
	}

	// Convert to JSON
	converter := NewZedConverter()
	jsonStr, err := converter.ConvertToJSON(theme)
	if err != nil {
		t.Fatalf("Failed to convert to JSON: %v", err)
	}

	// Verify it's valid JSON
	var result interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatalf("Generated invalid JSON: %v", err)
	}

	// Check for key content
	if !strings.Contains(jsonStr, "ef-autumn") {
		t.Error("Expected JSON to contain theme name")
	}

	if !strings.Contains(jsonStr, "#0f0e06") {
		t.Error("Expected JSON to contain background color")
	}

	t.Logf("Generated JSON length: %d characters", len(jsonStr))
}