package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var downloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download all ef-themes from the official repository",
	Long: `Download all ef-theme files from protesilaos/ef-themes repository.
This automatically discovers and fetches the latest versions of all themes.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDownload(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

// GitHubFile represents a file in the GitHub API response
type GitHubFile struct {
	Name        string `json:"name"`
	DownloadURL string `json:"download_url"`
	Type        string `json:"type"`
}

func runDownload(cmd *cobra.Command, args []string) error {
	outputDir, _ := cmd.Flags().GetString("output")
	
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	fmt.Printf("🔍 Discovering ef-themes from GitHub repository...\n")
	
	// Discover theme files from GitHub API
	themeFiles, err := discoverThemeFiles()
	if err != nil {
		return fmt.Errorf("failed to discover themes: %w", err)
	}
	
	fmt.Printf("📥 Found %d theme files, downloading to %s...\n", len(themeFiles), outputDir)
	
	successCount := 0
	
	for i, file := range themeFiles {
		fmt.Printf("  [%d/%d] %s", i+1, len(themeFiles), file.Name)
		
		// Download theme file
		outputPath := filepath.Join(outputDir, file.Name)
		
		if err := downloadFile(file.DownloadURL, outputPath); err != nil {
			fmt.Printf(" ❌ failed: %v\n", err)
			continue
		}
		
		fmt.Printf(" ✅\n")
		successCount++
	}
	
	fmt.Printf("\n🎉 Downloaded %d/%d themes successfully\n", successCount, len(themeFiles))
	
	if successCount < len(themeFiles) {
		fmt.Printf("⚠️  Some themes failed to download. You can retry or download manually.\n")
	}
	
	return nil
}

func discoverThemeFiles() ([]GitHubFile, error) {
	// GitHub API URL for the ef-themes repository contents
	apiURL := "https://api.github.com/repos/protesilaos/ef-themes/contents"
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repository contents: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}
	
	var files []GitHubFile
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub API response: %w", err)
	}
	
	// Filter for theme files (files ending with -theme.el)
	var themeFiles []GitHubFile
	for _, file := range files {
		if file.Type == "file" && 
		   strings.HasSuffix(file.Name, "-theme.el") &&
		   strings.HasPrefix(file.Name, "ef-") {
			themeFiles = append(themeFiles, file)
		}
	}
	
	return themeFiles, nil
}

func downloadFile(url, filepath string) error {
	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()
	
	// Get the data
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	// Check server response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}
	
	// Copy data to file
	_, err = io.Copy(out, resp.Body)
	return err
}

func init() {
	downloadCmd.Flags().StringP("output", "o", "./testdata/ef-themes", "Output directory for downloaded themes")
}