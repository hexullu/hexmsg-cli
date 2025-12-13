package cmd

import (
	"github.com/spf13/cobra"
)

var (
	version = "1.0.0"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "hexmsg",
	Short: "AI-powered commit message generator",
	Long: `hexmsg is a CLI tool that helps developers create meaningful and clear 
commit messages by analyzing code changes and suggesting optimal commit messages 
using AI.`,
	Version: version,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags can be added here
	rootCmd.SetVersionTemplate("{{.Version}}\n")
}

