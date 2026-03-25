package main

import (
	"fmt"
	"log"
	"os"

	"github.com/maxbeizer/gh-fishbowl/fishbowl"
	"github.com/spf13/cobra"
)

func main() {
	userMessages := log.New(os.Stderr, "", 0)

	rootCmd := &cobra.Command{
		Use:   "gh-fishbowl",
		Short: "A peaceful ASCII fishbowl screensaver for your terminal 🐟",
		Long: `gh-fishbowl fills your terminal with a peaceful underwater scene:
swimming fish, rising bubbles, swaying seaweed, and a sandy bottom.

Press any key or Ctrl+C to exit. Press 'i' to swim!`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fps, _ := cmd.Flags().GetInt("fps")
			fishCount, _ := cmd.Flags().GetInt("fish")
			noBubbles, _ := cmd.Flags().GetBool("no-bubbles")
			noSeaweed, _ := cmd.Flags().GetBool("no-seaweed")
			theme, _ := cmd.Flags().GetString("theme")
			repo, _ := cmd.Flags().GetString("repo")

			return fishbowl.Run(fishbowl.Config{
				FPS:       fps,
				FishCount: fishCount,
				NoBubbles: noBubbles,
				NoSeaweed: noSeaweed,
				Theme:     theme,
				Repo:      repo,
			})
		},
	}

	rootCmd.Flags().Int("fps", 10, "animation frames per second")
	rootCmd.Flags().Int("fish", 0, "number of fish (0 = auto based on terminal size)")
	rootCmd.Flags().Bool("no-bubbles", false, "disable bubbles")
	rootCmd.Flags().Bool("no-seaweed", false, "disable seaweed and bottom decorations")
	rootCmd.Flags().String("theme", "auto", "seasonal theme: auto|halloween|winter|spring|summer")
	rootCmd.Flags().StringP("repo", "R", "", "GitHub repo (owner/name or 'auto') to show stats as decorations")

	if err := rootCmd.Execute(); err != nil {
		userMessages.Printf("error: %v", err)
		fmt.Println()
		os.Exit(1)
	}
}
