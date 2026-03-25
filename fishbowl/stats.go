package fishbowl

import (
	"encoding/json"
	"os/exec"
	"strings"
)

// RepoStats holds GitHub repo metrics for decorative display.
type RepoStats struct {
	Stars int
	Forks int
}

// FetchRepoStats calls `gh api` to get star and fork counts.
// Returns nil if the repo flag wasn't provided or the API call fails.
func FetchRepoStats(repo string) *RepoStats {
	if repo == "" {
		return nil
	}

	// Try to auto-detect repo from git remote if "auto"
	if repo == "auto" {
		out, err := exec.Command("gh", "repo", "view", "--json", "stargazerCount,forkCount").Output()
		if err != nil {
			return nil
		}
		return parseRepoJSON(out)
	}

	out, err := exec.Command("gh", "api", "repos/"+repo, "--jq", `{stargazerCount: .stargazers_count, forkCount: .forks_count}`).Output()
	if err != nil {
		return nil
	}
	return parseRepoJSON(out)
}

func parseRepoJSON(data []byte) *RepoStats {
	var result struct {
		StargazerCount int `json:"stargazerCount"`
		ForkCount      int `json:"forkCount"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil
	}
	return &RepoStats{Stars: result.StargazerCount, Forks: result.ForkCount}
}

// StatsDecorations generates bottom decorations based on repo stats.
func StatsDecorations(stats *RepoStats, screenW int) []Decoration {
	if stats == nil {
		return nil
	}

	var decos []Decoration

	// Stars → starfish ☆ (cap at 10 for visual sanity)
	starCount := stats.Stars
	if starCount > 10 {
		starCount = 10
	}
	for i := 0; i < starCount; i++ {
		x := (screenW * (i + 1)) / (starCount + 1)
		decos = append(decos, Decoration{X: x, Char: "☆"})
	}

	// Forks → tridents Ψ (cap at 5)
	forkCount := stats.Forks
	if forkCount > 5 {
		forkCount = 5
	}
	for i := 0; i < forkCount; i++ {
		x := (screenW * (i + 1)) / (forkCount + 1)
		// Offset slightly so they don't overlap starfish
		x += 2
		if x > screenW-2 {
			x = screenW - 2
		}
		decos = append(decos, Decoration{X: x, Char: "Ψ"})
	}

	// Show a counter in the scene
	if stats.Stars > 0 || stats.Forks > 0 {
		label := ""
		parts := []string{}
		if stats.Stars > 0 {
			parts = append(parts, formatCount(stats.Stars)+"☆")
		}
		if stats.Forks > 0 {
			parts = append(parts, formatCount(stats.Forks)+"Ψ")
		}
		label = strings.Join(parts, " ")
		// Place as individual char decorations starting from center-ish
		startX := (screenW - len(label)) / 2
		for i, ch := range label {
			if ch != ' ' {
				decos = append(decos, Decoration{X: startX + i, Char: string(ch)})
			}
		}
	}

	return decos
}

func formatCount(n int) string {
	if n >= 1000 {
		return strings.TrimRight(strings.TrimRight(
			strings.Replace(
				func() string { return string(rune('0'+n/1000)) + "." + string(rune('0'+(n%1000)/100)) + "k" }(),
				".0k", "k", 1),
			"0"), ".") + ""
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if s == "" {
		return "0"
	}
	return s
}
