package pkg

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestZedConverterFamily(t *testing.T) {
	// Parse multiple test themes
	parser := NewParser()
	
	themeFiles := []string{
		"../testdata/ef-themes/ef-autumn-theme.el",
		"../testdata/ef-themes/ef-bio-theme.el",
	}
	
	var themes []*Theme
	for _, file := range themeFiles {
		theme, err := parser.ParseFile(file)
		if err != nil {
			t.Fatalf("Failed to parse theme %s: %v", file, err)
		}
		themes = append(themes, theme)
	}
	
	// Convert to unified family
	converter := NewZedConverter()
	zedFamily, err := converter.ConvertFamily(themes)
	if err != nil {
		t.Fatalf("Failed to convert theme family: %v", err)
	}
	
	// Test family structure
	if zedFamily.Name != "EF Themes" {
		t.Errorf("Expected family name 'EF Themes', got '%s'", zedFamily.Name)
	}
	
	if !strings.Contains(zedFamily.Author, "Paul d'Hubert") {
		t.Errorf("Expected author to include 'Paul d'Hubert', got '%s'", zedFamily.Author)
	}
	
	if len(zedFamily.Themes) != len(themes) {
		t.Errorf("Expected %d themes in family, got %d", len(themes), len(zedFamily.Themes))
	}
	
	// Test individual themes in family
	for i, zedTheme := range zedFamily.Themes {
		originalTheme := themes[i]
		
		if zedTheme.Name != originalTheme.Name {
			t.Errorf("Theme %d: expected name '%s', got '%s'", i, originalTheme.Name, zedTheme.Name)
		}
		
		if zedTheme.Appearance != originalTheme.Mode {
			t.Errorf("Theme %d: expected appearance '%s', got '%s'", i, originalTheme.Mode, zedTheme.Appearance)
		}
		
		// Test that colors are properly set
		if zedTheme.Style.Background == "" {
			t.Errorf("Theme %d: background color not set", i)
		}
		
		if zedTheme.Style.Text == "" {
			t.Errorf("Theme %d: text color not set", i)
		}
	}
	
	t.Logf("Successfully converted %d themes to unified family", len(themes))
}

func TestZedConverterFamilyJSON(t *testing.T) {
	// Create test themes
	themes := []*Theme{
		{
			Name: "test-dark",
			Mode: "dark",
			Description: "Test dark theme",
			Palette: map[string]string{
				"bg-main": "#000000",
				"fg-main": "#ffffff",
				"red":     "#ff0000",
				"green":   "#00ff00",
				"blue":    "#0000ff",
			},
		},
		{
			Name: "test-light",
			Mode: "light", 
			Description: "Test light theme",
			Palette: map[string]string{
				"bg-main": "#ffffff",
				"fg-main": "#000000",
				"red":     "#cc0000",
				"green":   "#00cc00",
				"blue":    "#0000cc",
			},
		},
	}
	
	// Convert to JSON
	converter := NewZedConverter()
	zedFamily, err := converter.ConvertFamily(themes)
	if err != nil {
		t.Fatalf("Failed to convert family: %v", err)
	}
	
	jsonStr, err := converter.ConvertFamilyToJSON(zedFamily)
	if err != nil {
		t.Fatalf("Failed to convert family to JSON: %v", err)
	}
	
	// Verify it's valid JSON
	var result interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatalf("Generated invalid JSON: %v", err)
	}
	
	// Check for key content
	if !strings.Contains(jsonStr, "EF Themes") {
		t.Error("Expected JSON to contain family name")
	}
	
	if !strings.Contains(jsonStr, "test-dark") {
		t.Error("Expected JSON to contain dark theme")
	}
	
	if !strings.Contains(jsonStr, "test-light") {
		t.Error("Expected JSON to contain light theme")
	}
	
	if !strings.Contains(jsonStr, "#000000") {
		t.Error("Expected JSON to contain dark theme colors")
	}
	
	if !strings.Contains(jsonStr, "#ffffff") {
		t.Error("Expected JSON to contain light theme colors")
	}
	
	t.Logf("Generated family JSON length: %d characters", len(jsonStr))
}