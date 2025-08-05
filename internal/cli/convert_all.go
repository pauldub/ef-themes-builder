package cli

import (
	"ef-themes-builder/pkg"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var convertAllCmd = &cobra.Command{
	Use:   "convert-all [themes-directory]",
	Short: "Convert all ef-themes to target format as a unified theme family",
	Long: `Convert all ef-theme files from a directory into a unified theme family.
For Zed, this creates a single JSON file with all themes as variants.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runConvertAll(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func runConvertAll(cmd *cobra.Command, args []string) error {
	themesDir := "./testdata/ef-themes"
	if len(args) > 0 {
		themesDir = args[0]
	}
	
	targetFormat, _ := cmd.Flags().GetString("format")
	outputDir, _ := cmd.Flags().GetString("output")
	
	// Find all theme files
	themeFiles, err := findThemeFiles(themesDir)
	if err != nil {
		return fmt.Errorf("failed to find theme files: %w", err)
	}
	
	if len(themeFiles) == 0 {
		return fmt.Errorf("no theme files found in %s", themesDir)
	}
	
	fmt.Printf("🎨 Found %d ef-themes to convert\n", len(themeFiles))
	
	// Parse all themes
	parser := pkg.NewParser()
	var themes []*pkg.Theme
	
	for i, themeFile := range themeFiles {
		fmt.Printf("  [%d/%d] Parsing %s", i+1, len(themeFiles), filepath.Base(themeFile))
		
		theme, err := parser.ParseFile(themeFile)
		if err != nil {
			fmt.Printf(" ❌ failed: %v\n", err)
			continue
		}
		
		themes = append(themes, theme)
		fmt.Printf(" ✅ (%s, %d colors)\n", theme.Mode, len(theme.Palette))
	}
	
	if len(themes) == 0 {
		return fmt.Errorf("no themes were successfully parsed")
	}
	
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Convert based on target format
	switch targetFormat {
	case "zed":
		return convertAllToZed(themes, outputDir)
	case "vim":
		return fmt.Errorf("vim format not yet implemented")
	case "neovim":
		return fmt.Errorf("neovim format not yet implemented")
	default:
		return fmt.Errorf("unsupported format: %s", targetFormat)
	}
}

func findThemeFiles(dir string) ([]string, error) {
	var themeFiles []string
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() && 
		   strings.HasSuffix(info.Name(), "-theme.el") &&
		   strings.HasPrefix(info.Name(), "ef-") {
			themeFiles = append(themeFiles, path)
		}
		
		return nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// Sort for consistent output
	sort.Strings(themeFiles)
	return themeFiles, nil
}

func convertAllToZed(themes []*pkg.Theme, outputDir string) error {
	converter := pkg.NewZedConverter()
	
	// Create unified theme family
	unifiedTheme, err := converter.ConvertFamily(themes)
	if err != nil {
		return fmt.Errorf("failed to convert theme family: %w", err)
	}
	
	// Convert to JSON
	jsonStr, err := converter.ConvertFamilyToJSON(unifiedTheme)
	if err != nil {
		return fmt.Errorf("failed to convert family to JSON: %w", err)
	}
	
	// Write unified theme file
	filename := "ef-themes.json"
	outputPath := filepath.Join(outputDir, filename)
	
	if err := os.WriteFile(outputPath, []byte(jsonStr), 0644); err != nil {
		return fmt.Errorf("failed to write theme family file: %w", err)
	}
	
	// Count light and dark themes
	lightCount := 0
	darkCount := 0
	for _, theme := range themes {
		if theme.Mode == "light" {
			lightCount++
		} else {
			darkCount++
		}
	}
	
	fmt.Printf("✅ Created unified EF Themes family: %s\n", outputPath)
	fmt.Printf("   📊 %d themes total (%d dark, %d light)\n", len(themes), darkCount, lightCount)
	fmt.Printf("   📁 File size: %.1f KB\n", float64(len(jsonStr))/1024)
	
	return nil
}

func init() {
	convertAllCmd.Flags().StringP("format", "f", "zed", "Target format (zed, vim, neovim)")
	convertAllCmd.Flags().StringP("output", "o", "./themes", "Output directory")
}