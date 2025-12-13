package cmd

import (
	"fmt"

	"github.com/hexullu/hexmsg/internal/config"
	"github.com/spf13/cobra"
)

// infoCmd represents the info command
var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display information about hexmsg",
	Long: `Display information about hexmsg including version, 
configuration status, and other relevant details.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("hexmsg - AI-powered commit message generator")
		fmt.Println("============================================")
		fmt.Printf("Version: %s\n", version)
		fmt.Println()
		
		// Check config status
		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Printf("Config: Error loading config - %v\n", err)
			return nil
		}
		
		configPath, err := config.GetConfigPath()
		if err != nil {
			fmt.Printf("Config: Error getting config path - %v\n", err)
		} else {
			fmt.Printf("Config path: %s\n", configPath)
		}
		
		// Check if API key is set
		if cfg.API.Key != "" {
			maskedKey := maskKey(cfg.API.Key)
			fmt.Printf("API Key: Configured (%s)\n", maskedKey)
			fmt.Printf("Provider: %s\n", cfg.API.Provider)
		} else {
			fmt.Println("API Key: Not configured")
			fmt.Println("Provider: google (default)")
		}
		
		fmt.Println()
		fmt.Println("For more information, visit: https://github.com/hexullu/hexmsg-cli")
		
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

