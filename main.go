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

  f, space   drop fish food
  s          call a shark
  arrows     take control of a fish (i to let go)
  q, Esc     exit; outside swim mode, so does any other key`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fps, _ := cmd.Flags().GetInt("fps")
			fishCount, _ := cmd.Flags().GetInt("fish")
			noBubbles, _ := cmd.Flags().GetBool("no-bubbles")
			noSeaweed, _ := cmd.Flags().GetBool("no-seaweed")
			noColor, _ := cmd.Flags().GetBool("no-color")
			theme, _ := cmd.Flags().GetString("theme")
			repo, _ := cmd.Flags().GetString("repo")
			seed, _ := cmd.Flags().GetInt64("seed")

			return fishbowl.Run(fishbowl.Config{
				FPS:       fps,
				FishCount: fishCount,
				NoBubbles: noBubbles,
				NoSeaweed: noSeaweed,
				NoColor:   noColor,
				Theme:     theme,
				Repo:      repo,
				Seed:      seed,
			})
		},
	}

	rootCmd.Flags().Int("fps", 30, "frames drawn per second (1-60); swim speed is unaffected")
	rootCmd.Flags().Int("fish", 0, "number of solo fish (0 = auto based on terminal size)")
	rootCmd.Flags().Bool("no-bubbles", false, "disable bubbles")
	rootCmd.Flags().Bool("no-seaweed", false, "disable seaweed and bottom decorations")
	rootCmd.Flags().Bool("no-color", false, "draw characters only (also set by NO_COLOR)")
	rootCmd.Flags().String("theme", "auto", "seasonal theme: auto|halloween|winter|spring|summer")
	rootCmd.Flags().StringP("repo", "R", "", "GitHub repo (owner/name or 'auto') whose stats and open pull requests join the tank")
	rootCmd.Flags().Int64("seed", 0, "random seed, to replay the same tank (0 = random)")

	if err := rootCmd.Execute(); err != nil {
		userMessages.Printf("error: %v", err)
		fmt.Println()
		os.Exit(1)
	}
}
