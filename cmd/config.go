package cmd

import (
	"fmt"
	"os"

	"github.com/hexullu/hexmsg/internal/config"
	"github.com/spf13/cobra"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration settings",
	Long:  `Manage hexmsg configuration settings, including API keys.`,
}

// configSetKeyCmd represents the set-key command
var configSetKeyCmd = &cobra.Command{
	Use:   "set-key [api-key]",
	Short: "Set your Google AI API key",
	Long: `Set your Google AI API key for use with hexmsg.
The key will be stored securely in your local configuration directory.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey := args[0]
		
		// Load existing config
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		
		// Set API key
		cfg.API.Key = apiKey
		cfg.API.Provider = "google"
		
		// Save config
		if err := config.SaveConfig(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		
		fmt.Printf("✅ API key configured successfully (%s)\n", maskKey(apiKey))
		configPath, _ := config.GetConfigPath()
		fmt.Printf("   Saved to: %s\n", configPath)
		
		return nil
	},
}

// configGetKeyCmd represents the get-key command
var configGetKeyCmd = &cobra.Command{
	Use:   "get-key",
	Short: "Check if API key is configured",
	Long:  `Check if an API key is currently configured.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		
		if cfg.API.Key != "" {
			maskedKey := maskKey(cfg.API.Key)
			fmt.Printf("✅ API key is configured (%s)\n", maskedKey)
			fmt.Printf("   Provider: %s\n", cfg.API.Provider)
			configPath, _ := config.GetConfigPath()
			fmt.Printf("   Config file: %s\n", configPath)
		} else {
			fmt.Println("❌ API key is not configured")
			fmt.Println("   Run 'hexmsg config set-key <your-api-key>' to configure")
		}
		
		return nil
	},
}

// configClearCmd represents the clear command
var configClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear stored configuration",
	Long:  `Clear all stored configuration, including API keys.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, err := config.GetConfigPath()
		if err != nil {
			return fmt.Errorf("failed to get config path: %w", err)
		}
		
		// Check if config file exists
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			fmt.Println("ℹ️  No configuration found to clear")
			return nil
		}
		
		// Remove config file
		if err := os.Remove(configPath); err != nil {
			return fmt.Errorf("failed to remove config file: %w", err)
		}
		
		fmt.Println("✅ Configuration cleared successfully")
		fmt.Printf("   Removed: %s\n", configPath)
		
		return nil
	},
}

func maskKey(key string) string {
	if len(key) < 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetKeyCmd)
	configCmd.AddCommand(configGetKeyCmd)
	configCmd.AddCommand(configClearCmd)
}

