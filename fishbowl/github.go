package fishbowl

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// PRState is what a pull request fish looks like.
type PRState int

const (
	PROpen PRState = iota
	PRDraft
	PRFailing
	PRPending
	PRApproved
	PRChangesRequested
)

var prLooks = map[PRState]struct {
	species string
	color   Color
}{
	PROpen:             {"fish", blue},
	PRDraft:            {"baby", grey},
	PRFailing:          {"pufferfish", red},
	PRPending:          {"fish", gold},
	PRApproved:         {"angelfish", green},
	PRChangesRequested: {"tropical", orange},
}

type PR struct {
	Number int
	State  PRState
}

// RepoInfo is what the tank shows about a repository.
type RepoInfo struct {
	Name         string
	Stars, Forks int
	PRs          []PR
}

// FetchRepoInfo asks the gh CLI about a repository. repo is "owner/name", or
// "auto" for the repository of the current directory.
func FetchRepoInfo(repo string) (*RepoInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	viewArgs := []string{"repo", "view", "--json", "nameWithOwner,stargazerCount,forkCount"}
	listArgs := []string{"pr", "list", "--state", "open", "--limit", "30",
		"--json", "number,isDraft,reviewDecision,statusCheckRollup"}
	if repo != "auto" {
		viewArgs = append(viewArgs[:2:2], append([]string{repo}, viewArgs[2:]...)...)
		listArgs = append(listArgs, "--repo", repo)
	}

	out, err := exec.CommandContext(ctx, "gh", viewArgs...).Output()
	if err != nil {
		return nil, fmt.Errorf("gh repo view: %w", err)
	}
	info, err := parseRepo(out)
	if err != nil {
		return nil, err
	}

	// The sign is still worth showing if the pull request list fails.
	if out, err := exec.CommandContext(ctx, "gh", listArgs...).Output(); err == nil {
		info.PRs, _ = parsePRs(out)
	}
	return info, nil
}

func parseRepo(data []byte) (*RepoInfo, error) {
	var v struct {
		NameWithOwner  string `json:"nameWithOwner"`
		StargazerCount int    `json:"stargazerCount"`
		ForkCount      int    `json:"forkCount"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("parsing repository: %w", err)
	}
	return &RepoInfo{Name: v.NameWithOwner, Stars: v.StargazerCount, Forks: v.ForkCount}, nil
}

func parsePRs(data []byte) ([]PR, error) {
	var raw []struct {
		Number         int    `json:"number"`
		IsDraft        bool   `json:"isDraft"`
		ReviewDecision string `json:"reviewDecision"`
		Checks         []struct {
			Status     string `json:"status"`     // check runs
			Conclusion string `json:"conclusion"` // check runs
			State      string `json:"state"`      // commit statuses
		} `json:"statusCheckRollup"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing pull requests: %w", err)
	}

	prs := make([]PR, 0, len(raw))
	for _, r := range raw {
		failing, pending := false, false
		for _, c := range r.Checks {
			switch {
			case c.Conclusion == "FAILURE", c.Conclusion == "TIMED_OUT", c.Conclusion == "CANCELLED",
				c.Conclusion == "ACTION_REQUIRED", c.Conclusion == "STARTUP_FAILURE",
				c.State == "FAILURE", c.State == "ERROR":
				failing = true
			case c.Status != "" && c.Status != "COMPLETED", c.State == "PENDING", c.State == "EXPECTED":
				pending = true
			}
		}
		state := PROpen
		switch {
		case r.IsDraft:
			state = PRDraft
		case failing:
			state = PRFailing
		case pending:
			state = PRPending
		case r.ReviewDecision == "APPROVED":
			state = PRApproved
		case r.ReviewDecision == "CHANGES_REQUESTED":
			state = PRChangesRequested
		}
		prs = append(prs, PR{Number: r.Number, State: state})
	}
	return prs, nil
}

// formatCount abbreviates a count: 999, 1.2k, 47k, 1.2M.
func formatCount(n int) string {
	abbreviate := func(v float64, unit string) string {
		if v < 10 {
			if s := fmt.Sprintf("%.1f", v); s[len(s)-1] != '0' {
				return s + unit
			}
		}
		return fmt.Sprintf("%d%s", int(v), unit)
	}
	switch {
	case n >= 1_000_000:
		return abbreviate(float64(n)/1_000_000, "M")
	case n >= 1000:
		return abbreviate(float64(n)/1000, "k")
	default:
		return fmt.Sprintf("%d", n)
	}
}
