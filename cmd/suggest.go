package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hexullu/hexmsg/internal/ai"
	"github.com/hexullu/hexmsg/internal/config"
	"github.com/hexullu/hexmsg/internal/git"
	"github.com/hexullu/hexmsg/internal/prompt"
	"github.com/spf13/cobra"
)

var (
	allChanges      bool
	noInteractive   bool
)

// suggestCmd represents the suggest command
var suggestCmd = &cobra.Command{
	Use:   "suggest",
	Short: "Analyze changes and suggest a commit message",
	Long: `Analyze the latest changes in your git repository and suggest 
an optimal commit message using AI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check if we're in a git repository
		if !git.IsGitRepo() {
			return fmt.Errorf("not in a git repository")
		}

		// Load config and check API key
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if cfg.API.Key == "" {
			return fmt.Errorf("API key not configured. Run 'hexmsg config set-key <your-api-key>' to configure")
		}

		// Get git diff
		var diff string
		if allChanges {
			// Get both staged and unstaged changes
			staged, err := git.GetStagedDiff()
			if err != nil {
				return fmt.Errorf("failed to get staged diff: %w", err)
			}
			unstaged, err := git.GetUnstagedDiff()
			if err != nil {
				return fmt.Errorf("failed to get unstaged diff: %w", err)
			}
			if staged == "" && unstaged == "" {
				return fmt.Errorf("no changes detected")
			}
			diff = staged
			if unstaged != "" {
				if diff != "" {
					diff += "\n\n--- Unstaged changes ---\n"
				}
				diff += unstaged
			}
		} else {
			// Get only staged changes (default)
			diff, err = git.GetStagedDiff()
			if err != nil {
				return fmt.Errorf("failed to get staged diff: %w", err)
			}
			if diff == "" {
				return fmt.Errorf("no staged changes detected. Use --all to include unstaged changes")
			}
		}

		// Build prompt
		fullPrompt := prompt.BuildPrompt(diff)

		// Initialize AI provider
		provider := ai.NewGoogleAIProvider(cfg.API.Key)

		// Generate commit message
		fmt.Println("🤖 Analyzing changes and generating commit message...")
		commitMessage, err := provider.GenerateCommitMessage(fullPrompt)
		if err != nil {
			return fmt.Errorf("failed to generate commit message: %w", err)
		}

		// Clean up commit message (remove any extra whitespace)
		commitMessage = strings.TrimSpace(commitMessage)

		// Display suggested commit message
		fmt.Println("\n📝 Suggested commit message:")
		fmt.Println("────────────────────────────────────────")
		fmt.Println(commitMessage)
		fmt.Println("────────────────────────────────────────")

		// Interactive mode (ask y/n)
		if !noInteractive {
			fmt.Print("\nApply this commit message? (y/n): ")
			reader := bufio.NewReader(os.Stdin)
			response, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			response = strings.TrimSpace(strings.ToLower(response))
			if response == "y" || response == "yes" {
				// Apply commit message
				return applyCommitMessage(commitMessage)
			} else {
				fmt.Println("Commit message not applied.")
				return nil
			}
		}

		return nil
	},
}

func applyCommitMessage(message string) error {
	// Check if there are staged changes
	staged, err := git.GetStagedDiff()
	if err != nil {
		return fmt.Errorf("failed to check staged changes: %w", err)
	}
	if staged == "" {
		return fmt.Errorf("no staged changes to commit")
	}

	// Use git commit -F to read message from stdin
	// This handles multi-line messages properly
	cmd := exec.Command("git", "commit", "-F", "-")
	cmd.Stdin = strings.NewReader(message)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	fmt.Println("✅ Commit message applied successfully!")
	return nil
}

func init() {
	rootCmd.AddCommand(suggestCmd)
	suggestCmd.Flags().BoolVarP(&allChanges, "all", "a", false, "Include both staged and unstaged changes")
	suggestCmd.Flags().BoolVarP(&noInteractive, "no-interactive", "n", false, "Don't ask for confirmation, just show the suggestion")
}

