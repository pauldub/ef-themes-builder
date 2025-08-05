package cli

import (
	"ef-themes-builder/pkg"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var convertCmd = &cobra.Command{
	Use:   "convert [theme-file]",
	Short: "Convert an ef-theme to target format",
	Long: `Convert an ef-theme file from Emacs Lisp format to the specified
target editor format (zed, vim, neovim).`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runConvert(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func runConvert(cmd *cobra.Command, args []string) error {
	themeFile := args[0]
	targetFormat, _ := cmd.Flags().GetString("format")
	outputDir, _ := cmd.Flags().GetString("output")
	
	// Parse the theme file
	parser := pkg.NewParser()
	theme, err := parser.ParseFile(themeFile)
	if err != nil {
		return fmt.Errorf("failed to parse theme file: %w", err)
	}
	
	fmt.Printf("Parsed theme: %s (%s mode) with %d colors\n", 
		theme.Name, theme.Mode, len(theme.Palette))
	
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Convert based on target format
	switch targetFormat {
	case "zed":
		return convertToZed(theme, outputDir)
	case "vim":
		return fmt.Errorf("vim format not yet implemented")
	case "neovim":
		return fmt.Errorf("neovim format not yet implemented")
	default:
		return fmt.Errorf("unsupported format: %s", targetFormat)
	}
}

func convertToZed(theme *pkg.Theme, outputDir string) error {
	converter := pkg.NewZedConverter()
	
	// Convert to JSON
	jsonStr, err := converter.ConvertToJSON(theme)
	if err != nil {
		return fmt.Errorf("failed to convert theme: %w", err)
	}
	
	// Write to file
	filename := fmt.Sprintf("%s.json", theme.Name)
	outputPath := filepath.Join(outputDir, filename)
	
	if err := os.WriteFile(outputPath, []byte(jsonStr), 0644); err != nil {
		return fmt.Errorf("failed to write theme file: %w", err)
	}
	
	fmt.Printf("✓ Converted to Zed format: %s\n", outputPath)
	return nil
}

func init() {
	convertCmd.Flags().StringP("format", "f", "zed", "Target format (zed, vim, neovim)")
	convertCmd.Flags().StringP("output", "o", "./themes", "Output directory")
}