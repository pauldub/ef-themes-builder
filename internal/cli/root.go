package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ef-themes-builder",
	Short: "Convert ef-themes from Emacs to other editor formats",
	Long: `ef-themes-builder is a CLI tool that converts ef-themes color schemes
from Emacs Lisp format to other editor formats like Zed, Vim, and NeoVim.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(convertCmd)
	rootCmd.AddCommand(downloadCmd)
	rootCmd.AddCommand(convertAllCmd)
}