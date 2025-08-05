package pkg

import (
	"testing"
)

func TestParseFile(t *testing.T) {
	parser := NewParser()
	
	theme, err := parser.ParseFile("../testdata/ef-themes/ef-autumn-theme.el")
	if err != nil {
		t.Fatalf("Failed to parse file: %v", err)
	}

	// Test basic theme properties
	if theme.Name != "ef-autumn" {
		t.Errorf("Expected theme name 'ef-autumn', got '%s'", theme.Name)
	}

	if theme.Mode != "dark" {
		t.Errorf("Expected theme mode 'dark', got '%s'", theme.Mode)
	}

	// Test that we parsed some colors
	if len(theme.Palette) == 0 {
		t.Error("Expected to parse some colors, got empty palette")
	}

	// Test specific colors we know should be there
	expectedColors := map[string]string{
		"bg-main": "#0f0e06",
		"fg-main": "#cfbcba",
		"red":     "#ef656a",
		"green":   "#2fa526",
		"blue":    "#379cf6",
	}

	for name, expectedValue := range expectedColors {
		if actualValue, exists := theme.Palette[name]; !exists {
			t.Errorf("Expected color '%s' to exist in palette", name)
		} else if actualValue != expectedValue {
			t.Errorf("Expected color '%s' to be '%s', got '%s'", name, expectedValue, actualValue)
		}
	}

	t.Logf("Parsed theme '%s' with %d colors", theme.Name, len(theme.Palette))
}