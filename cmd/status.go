package cmd

import (
	"fmt"

	"github.com/hexullu/hexmsg/internal/config"
	"github.com/hexullu/hexmsg/internal/git"
	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display current status of hexmsg and git repository",
	Long: `Display the current status including:
- Git repository status
- API key configuration status
- Staged/unstaged changes`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("hexmsg Status")
		fmt.Println("=============")
		fmt.Println()
		
		// Check if we're in a git repository
		if !git.IsGitRepo() {
			fmt.Println("❌ Not in a git repository")
			fmt.Println()
		} else {
			fmt.Println("✅ In a git repository")
			
			// Get git status
			status, err := git.GetStatus()
			if err != nil {
				fmt.Printf("   Error getting git status: %v\n", err)
			} else if status == "" {
				fmt.Println("   No changes detected")
			} else {
				fmt.Println("   Changes detected:")
				fmt.Printf("   %s\n", status)
			}
			fmt.Println()
		}
		
		// Check API key configuration
		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Printf("❌ Config: Error loading config - %v\n", err)
			return nil
		}
		
		if cfg.API.Key != "" {
			maskedKey := maskKey(cfg.API.Key)
			fmt.Printf("✅ API Key: Configured (%s)\n", maskedKey)
			fmt.Printf("   Provider: %s\n", cfg.API.Provider)
		} else {
			fmt.Println("❌ API Key: Not configured")
			fmt.Println("   Run 'hexmsg config set-key <your-api-key>' to configure")
		}
		
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

